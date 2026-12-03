package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/verxel/dracos/db"
	"github.com/verxel/dracos/notify"
)

// Global settings keys (stored in the settings key-value table; no new table needed).
const (
	// settingNotifyEnabled is the master switch for notifications. On by default: it is for one-click
	// emergency stop during maintenance, not the feature's enablement condition — the real condition is "whether a channel is configured".
	settingNotifyEnabled = "notify_enabled"
	// settingNotifyPublicBaseURL is the external access address used to generate back-links to finding details
	// (e.g. https://dracos.example.com). If left empty, messages carry no back-link button.
	// The project has no reusable external address configuration, so a new setting is added here.
	settingNotifyPublicBaseURL = "notify_public_base_url"
	// settingNotifyDigestMinutes is the period of digest mode, in minutes.
	settingNotifyDigestMinutes = "notify_digest_interval_min"
	// settingNotifySummaryMaxRunes is how many characters the summary of a single
	// push is cut to, and settingNotifyAssetsMaxShown how many asset names a
	// message lists. 0 means no truncation; unset means the notify package
	// defaults (120 / 3).
	settingNotifySummaryMaxRunes = "notify_summary_max_runes"
	settingNotifyAssetsMaxShown  = "notify_assets_max_shown"
)

const (
	// notifyTick is the delivery engine's polling interval. 3 seconds is the upper limit of this engine's real-time behavior,
	// and also the main source of delay between "a finding being stored" and "the message reaching IM".
	notifyTick = 3 * time.Second
	// notifyLease is the lease duration when claiming a delivery. It must be significantly longer than the worst-case
	// time of a single delivery (the notify package's HTTP client timeout is 15 seconds), otherwise the same row may be
	// delivered by two dispatchers at the same time.
	notifyLease = 3 * time.Minute
	// notifyFanOutPerTick limits the number of events fanned out per round, so that enabling a channel for the first time
	// does not expand the entire historical backlog into delivery tasks all at once.
	notifyFanOutPerTick = 200
	// notifyDefaultDigestMinutes is the default value of the digest period.
	notifyDefaultDigestMinutes = 30
	// notifySummaryMaxRunesCap / notifyAssetsMaxShownCap are the upper bounds the
	// settings API accepts for the two render limits.
	notifySummaryMaxRunesCap = 4000
	notifyAssetsMaxShownCap  = 50
	// notifyUnlimitedBurstPerTick is the per-round delivery cap for a channel with no rate limit.
	// It exists to prevent "a channel configured as unlimited + a scan producing thousands of findings" from
	// turning a single loop iteration into a long-running block.
	notifyUnlimitedBurstPerTick = 50
	// notifyMaxSendsPerChannelPerTick is the maximum number of deliveries per round for a single channel.
	//
	// This cap is derived from the **lease duration**: claiming stamps a row with a lease (notifyLease = 3 minutes);
	// if a round serially delivers so many items that the worst-case time exceeds the lease, the later ones expire before they finish sending.
	// Harmless in one process (Run is a single goroutine running serially, so ticks do not re-enter), but with **two
	// processes sharing the same database**, the peer will reclaim expired rows and resend them, increment attempts twice, and mark them failed
	// while the original process is still delivering.
	//
	// Value: a 3-minute lease / a 30-second per-send timeout = 6 would **exactly use up the lease**, with zero margin,
	// so it cannot be used; 5 leaves a 30-second margin on the worst-case 150 seconds. This relationship is pinned by
	// TestNotifyTickBudgetFitsWithinLease — changing notifyLease,
	// notifySendTimeout, or this value will fail that assertion.
	notifyMaxSendsPerChannelPerTick = 5
	// notifySendTimeout is the timeout for a single delivery. It also determines the previous constant's value;
	// the product of the two must not exceed notifyLease; see TestNotifyTickBudgetFitsWithinLease.
	notifySendTimeout = 30 * time.Second
)

// notifyBackoff is the backoff sequence for failed retries, indexed by the number of attempts already made.
// 3 chances (including the first) correspond to db.MaxNotifyAttempts; the two must be changed together.
var notifyBackoff = []time.Duration{
	time.Second,
	5 * time.Second,
	30 * time.Second,
}

// Notifier is the delivery engine for vulnerability notifications.
//
// It runs alongside Scheduler as an independent goroutine (see server.New). It deliberately does not reuse
// Scheduler's tick: the real-time requirement of notifications (3 seconds) differs from the trigger's business cadence,
// and failures of the two do not affect each other — a stuck notifier must not affect agent triggering.
type Notifier struct {
	s  *Server
	pg *db.DB

	// mu guards buckets. There are few channels and little contention, so a single mutex is enough;
	// a finer-grained structure is not worth introducing.
	mu      sync.Mutex
	buckets map[int64]*notifyBucket
}

// notifyBucket is a token bucket for a single channel.
//
// A token bucket is used instead of a "count and reset every minute" sliding window, because the latter has bad boundary effects:
// sending 20 at the end of the window and 20 more the next instant looks like 40 in one second to the platform and gets rate-limited;
// a token bucket refills at a constant rate, naturally avoiding such bursts.
type notifyBucket struct {
	tokens   float64
	lastFill time.Time
}

// notifyBackgroundDisabledEnv stops the background delivery loop from
// starting (test switch; integration tests drive the steps directly).
const notifyBackgroundDisabledEnv = "DRACOS_NOTIFY_BACKGROUND_DISABLED"

func newNotifier(s *Server) *Notifier {
	return &Notifier{s: s, pg: s.m.pg, buckets: map[int64]*notifyBucket{}}
}

// Run loops until ctx ends. Started once by server.New.
func (n *Notifier) Run(ctx context.Context) {
	if n.pg == nil {
		return
	}
	t := time.NewTicker(notifyTick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			n.step(ctx)
		}
	}
}

// step runs one round: first fan out new events, then deliver due tasks.
//
// A failure in any step is only logged, never breaks the loop — a failure in the notification system must never
// escalate into a process-level problem. Every tick is independent, and the next round retries naturally.
func (n *Notifier) step(ctx context.Context) {
	if !n.enabled() {
		return
	}
	if _, _, err := n.pg.FanOutPendingEvents(ctx, notifyFanOutPerTick); err != nil {
		log.Printf("[notify] dispatch events failed: %v", err)
		return
	}
	channels, err := n.pg.ListNotificationChannels(ctx)
	if err != nil {
		log.Printf("[notify] load channels failed: %v", err)
		return
	}
	baseURL := n.publicBaseURL()
	for _, ch := range channels {
		if !ch.IsEnabled() {
			continue
		}
		// The token bucket measures **number of messages** (equivalent to number of HTTP requests), not number of findings.
		// In realtime mode the two are the same (one finding, one message); in digest mode a whole batch of findings is combined
		// into one message, so only one token is consumed.
		//
		// In both modes we consult the token bucket first and then claim by the allowance — the order cannot be reversed,
		// otherwise a delivery blocked by rate limiting will already have consumed a retry attempt.
		now := time.Now()
		if ch.Mode == db.NotifyModeDigest {
			tokens, claimLimit := digestTickPlan()
			if n.takeTokens(ch.ID, ch.RatePerMin, tokens, now) <= 0 {
				continue
			}
			n.stepDigest(ctx, ch, claimLimit, baseURL)
			continue
		}
		allow := n.takeTokens(ch.ID, ch.RatePerMin, notifyMaxSendsPerChannelPerTick, now)
		if allow <= 0 {
			continue
		}
		n.stepRealtime(ctx, ch, allow, baseURL)
	}
}

// digestTickPlan returns this round's token consumption and the upper bound on batch size for a digest channel.
//
// The two return values are **two different quantities**, which is exactly why this is a separate function:
//
//   - tokens is the number of messages. A batch of findings becomes one message and one HTTP request, so it is always 1.
//     rate_per_min therefore still applies to digest (at most that many digest messages per minute).
//   - claimLimit is the maximum number of findings a batch may hold. It is bounded only by memory, unrelated to the request budget.
//
// Previously, to make rate_per_min apply to digest, the per-round request budget
// (notifyMaxSendsPerChannelPerTick, derived from the lease) was passed straight down as the batch size.
// The consequence: a channel with rate_per_min=20 refills only 1 token per 3-second tick, so each digest
// message carried just 1 finding — digest degraded into "realtime push with digest wording", and readers got a
// stream of "1 new finding in the last 30 minutes" while db.MaxDigestBatchSize was unreachable.
//
// This symptom is hard to catch in end-to-end tests (existing cases manually pass a large enough limit to
// stepDigest, bypassing the allowance calculation in step), so the decision is centralized here and pinned directly by
// TestDigestTickPlanDecouplesBatchSizeFromSendBudget.
func digestTickPlan() (tokens, claimLimit int) {
	return 1, db.MaxDigestBatchSize
}

// stepRealtime claims and delivers realtime tasks for a channel, one finding per message.
func (n *Notifier) stepRealtime(ctx context.Context, ch *db.NotificationChannel, allow int, baseURL string) {
	deliveries, err := n.pg.ClaimRealtimeDeliveries(ctx, ch.ID, allow, notifyLease)
	if err != nil {
		log.Printf("[notify] claim realtime deliveries failed channel=%d: %v", ch.ID, err)
		return
	}
	if len(deliveries) == 0 {
		return
	}
	channel, cfg, ok := n.adapt(ch)
	if !ok {
		_ = n.pg.FailDeliveries(ctx, deliveryIDs(deliveries), fmt.Sprintf("channel type %q not registered", ch.Kind))
		return
	}
	limits := notifyLimits(n.pg)
	for _, dl := range deliveries {
		msg, err := n.renderSingle(ctx, dl, baseURL, limits)
		if err != nil {
			// A render failure is a local data problem; retrying will not help.
			_ = n.pg.FailDeliveries(ctx, []int64{dl.ID}, err.Error())
			continue
		}
		n.send(ctx, channel, cfg, msg, []*db.NotificationDelivery{dl})
	}
}

// stepDigest aggregates a channel's pending deliveries into one message when the batch is due.
func (n *Notifier) stepDigest(ctx context.Context, ch *db.NotificationChannel, allow int, baseURL string) {
	window := n.digestInterval()
	due, err := n.pg.DigestBatchDue(ctx, ch.ID, window)
	if err != nil {
		log.Printf("[notify] determine digest batch failed channel=%d: %v", ch.ID, err)
		return
	}
	if !due {
		return
	}
	deliveries, err := n.pg.ClaimDigestBatch(ctx, ch.ID, allow, notifyLease)
	if err != nil {
		log.Printf("[notify] claim digest batch failed channel=%d: %v", ch.ID, err)
		return
	}
	if len(deliveries) == 0 {
		return
	}
	channel, cfg, ok := n.adapt(ch)
	if !ok {
		_ = n.pg.FailDeliveries(ctx, deliveryIDs(deliveries), fmt.Sprintf("channel type %q not registered", ch.Kind))
		return
	}
	msg, included, err := n.renderBatch(ctx, deliveries, baseURL, int(window.Minutes()), notifyLimits(n.pg))
	if err != nil {
		_ = n.pg.FailDeliveries(ctx, deliveryIDs(deliveries), err.Error())
		return
	}
	// Deliveries whose snapshots are broken and could not make it into the message must be explicitly failed. Otherwise they stay
	// outside included, in neither the message nor the failure list — on a successful send their status is missed by the later
	// bulk marking and they remain "sending" forever, reclaimed repeatedly until the lease expires.
	if skipped := excludeDeliveries(deliveries, included); len(skipped) > 0 {
		reason := "Event snapshot unparseable, this finding cannot be rendered into message"
		if fErr := n.pg.FailDeliveries(ctx, deliveryIDs(skipped), reason); fErr != nil {
			log.Printf("[notify] mark bad snapshot deliveries failed channel=%s ids=%v: %v", ch.Kind, deliveryIDs(skipped), fErr)
		}
		log.Printf("[notify] skipped %d unparseable snapshot deliveries channel=%d", len(skipped), ch.ID)
	}
	// Only those included in the message are handed to send: included[i] corresponds strictly to msg.Items[i],
	// and send relies on that mapping to apply "the channel reported it accepted the first K items" to the right delivery rows.
	n.send(ctx, channel, cfg, msg, included)
}

// send delivers and transitions status based on the result.
//
// All deliveries in one batch (possibly dozens in digest mode) share a single send result: either delivered, or the whole batch retries.
// No per-item retry — a digest message is one message, and resending only part of it would break the batch semantics.
//
// The sole exception is **segmentation caused by the channel's length limit**: if the channel reports it actually accepted only
// the first K items, then item K+1 onward must be left for the next batch instead of being marked delivered along with the rest.
// Otherwise the truncated findings are neither in the message nor in the failure list and disappear entirely.
func (n *Notifier) send(ctx context.Context, channel notify.Channel, cfg map[string]any, msg notify.Message, deliveries []*db.NotificationDelivery) {
	// A per-send timeout avoids one stuck channel holding up all remaining channels in this round.
	sendCtx, cancel := context.WithTimeout(ctx, notifySendTimeout)
	defer cancel()
	delivered, err := channel.Send(sendCtx, cfg, msg)
	if err == nil && delivered > 0 {
		if delivered > len(deliveries) {
			// A channel cannot report more delivered items than there are deliveries; if it does, the render layer miscalculated,
			// so treat all as delivered and log the issue — better than corrupting the records.
			log.Printf("[notify] channel reported delivered count %d exceeds total deliveries %d channel=%s, treating as all delivered",
				delivered, len(deliveries), channel.Kind())
			delivered = len(deliveries)
		}
		sent, rest := deliveries[:delivered], deliveries[delivered:]
		if err := n.pg.MarkDeliveriesSent(ctx, deliveryIDs(sent)); err != nil {
			log.Printf("[notify] mark deliveries sent failed channel=%s ids=%v: %v", channel.Kind(), deliveryIDs(sent), err)
		}
		if len(rest) > 0 {
			// This message has hit the channel's length limit: requeue the rest immediately for the next tick to continue.
			// Use DeferDeliveries rather than RescheduleDeliveries — this is not a failure,
			// and must not consume the retry budget (claiming optimistically added +1, which is decremented there).
			if err := n.pg.DeferDeliveries(ctx, deliveryIDs(rest),
				fmt.Sprintf("Message reached channel length limit, delivered first %d items, remaining deferred to next batch", delivered)); err != nil {
				log.Printf("[notify] segment deferred delivery enqueue failed channel=%s ids=%v: %v", channel.Kind(), deliveryIDs(rest), err)
			}
		}
		return
	}
	if err == nil {
		// The channel reported neither an error nor a delivered count. Treat it as a failure (go through backoff),
		// so this delivery is not reclaimed forever without ever being marked.
		err = fmt.Errorf("channel did not report delivered count (delivered=%d)", delivered)
	}

	// Failure handling is decided **per delivery**, not by looking at the batch's maximum attempt count.
	//
	// It used to be `if maxAttempts(deliveries) >= MaxNotifyAttempts`, which killed the whole batch, but attempts differ
	// within a batch: an old delivery already retried twice (attempts=2) would drag brand-new deliveries in the same batch
	// (attempts=1) into failed — new findings permanently lost without a single retry,
	// the exact opposite of the intent to "not let old rows drag new rows down".
	permanent := notify.IsPermanent(err)
	var failIDs, exhaustedIDs []int64
	byDelay := map[time.Duration][]int64{}
	for _, dl := range deliveries {
		switch {
		case permanent:
			failIDs = append(failIDs, dl.ID)
		case dl.Attempts >= db.MaxNotifyAttempts:
			exhaustedIDs = append(exhaustedIDs, dl.ID)
		default:
			delay := notifyBackoff[min(dl.Attempts, len(notifyBackoff)-1)]
			byDelay[delay] = append(byDelay[delay], dl.ID)
		}
	}

	if len(failIDs) > 0 {
		if fErr := n.pg.FailDeliveries(ctx, failIDs, err.Error()); fErr != nil {
			log.Printf("[notify] mark failed status error channel=%s ids=%v: %v", channel.Kind(), failIDs, fErr)
		}
	}
	if len(exhaustedIDs) > 0 {
		reason := fmt.Sprintf("failed after %d retries: %s", db.MaxNotifyAttempts, err)
		if fErr := n.pg.FailDeliveries(ctx, exhaustedIDs, reason); fErr != nil {
			log.Printf("[notify] mark failed status error channel=%s ids=%v: %v", channel.Kind(), exhaustedIDs, fErr)
		}
	}
	// Reschedule grouped by delay: there are only 3 backoff levels, so there are naturally few groups; no need to issue one
	// UPDATE per delivery (which would produce 500 round trips for a 500-item batch).
	for delay, group := range byDelay {
		if rErr := n.pg.RescheduleDeliveries(ctx, group, delay, err.Error()); rErr != nil {
			log.Printf("[notify] reschedule deliveries failed channel=%s ids=%v: %v", channel.Kind(), group, rErr)
		}
	}
	if len(failIDs)+len(exhaustedIDs) > 0 {
		log.Printf("[notify] delivery failed channel=%d kind=%s permanent=%d exhausted=%d retryable=%d: %s",
			deliveries[0].ChannelID, channel.Kind(), len(failIDs), len(exhaustedIDs), len(byDelay), err)
	}
}

// excludeDeliveries returns those in all that are not in keep (compared by pointer identity).
// It finds deliveries "that did not make it into the message" — they must be explicitly handled, not left in a gray area.
func excludeDeliveries(all, keep []*db.NotificationDelivery) []*db.NotificationDelivery {
	inKeep := make(map[*db.NotificationDelivery]bool, len(keep))
	for _, dl := range keep {
		inKeep[dl] = true
	}
	var out []*db.NotificationDelivery
	for _, dl := range all {
		if !inKeep[dl] {
			out = append(out, dl)
		}
	}
	return out
}

// adapt gets the channel implementation and parses its config.
// ok=false means the type is not registered; the delivery should be failed outright rather than retried forever.
func (n *Notifier) adapt(ch *db.NotificationChannel) (notify.Channel, map[string]any, bool) {
	channel, ok := notify.Get(ch.Kind)
	if !ok {
		return nil, nil, false
	}
	var cfg map[string]any
	if len(ch.Config) > 0 {
		// If config parsing fails, use an empty map: the channel's own Validate will report "which field is missing",
		// and that error is more useful to the user than a JSON parse error.
		_ = json.Unmarshal(ch.Config, &cfg)
	}
	if cfg == nil {
		cfg = map[string]any{}
	}
	return channel, cfg, true
}

// renderSingle renders a single-finding message.
func (n *Notifier) renderSingle(ctx context.Context, dl *db.NotificationDelivery, baseURL string, limits notify.Limits) (notify.Message, error) {
	snap, err := parseSnapshot(dl)
	if err != nil {
		return notify.Message{}, err
	}
	item, err := n.itemFor(ctx, snap, baseURL)
	if err != nil {
		return notify.Message{}, err
	}
	return notify.Message{Items: []notify.Item{item}, HomeURL: baseURL, Limits: &limits}, nil
}

// renderBatch renders a digest message. Snapshots are parsed one by one — a bad one only skips that item,
// it does not take down the whole digest.
//
// The returned included corresponds **strictly one-to-one** with msg.Items (the i-th delivery ↔ the i-th item).
// This mapping is a hard requirement: the caller decides which first K deliveries to mark delivered based on
// "the channel reported it accepted the first K items". If a bad snapshot is skipped here without removing that
// delivery from included, the indices shift — the bad item that should fail is marked delivered, and good ones are
// wrongly marked undelivered. The bad ones are explicitly failed by the caller; see stepDigest.
func (n *Notifier) renderBatch(ctx context.Context, deliveries []*db.NotificationDelivery, baseURL string, windowMinutes int, limits notify.Limits) (notify.Message, []*db.NotificationDelivery, error) {
	items := make([]notify.Item, 0, len(deliveries))
	included := make([]*db.NotificationDelivery, 0, len(deliveries))
	for _, dl := range deliveries {
		snap, err := parseSnapshot(dl)
		if err != nil {
			// A bad snapshot goes neither into the message nor into included — its handling is the caller's responsibility
			// (explicitly fail it, rather than slipping it through as "delivered").
			log.Printf("[notify] skipped unparseable snapshot in digest batch delivery=%d: %v", dl.ID, err)
			continue
		}
		item, err := n.itemFor(ctx, snap, baseURL)
		if err != nil {
			return notify.Message{}, nil, err
		}
		items = append(items, item)
		included = append(included, dl)
	}
	if len(items) == 0 {
		return notify.Message{}, nil, fmt.Errorf("all %d deliveries in digest batch are unparseable", len(deliveries))
	}
	return notify.Message{
		Items:         items,
		Batch:         true,
		WindowMinutes: windowMinutes,
		HomeURL:       baseURL,
		Limits:        &limits,
	}, included, nil
}

// itemFor renders an event snapshot into a push item, also resolving asset names and the detail back-link.
func (n *Notifier) itemFor(ctx context.Context, snap notify.Snapshot, baseURL string) (notify.Item, error) {
	assets, err := n.pg.NotificationAssetNames(ctx, snap.AssetIDs)
	if err != nil {
		// Failure to resolve asset names must not block the push: missing a name is far less serious than missing a notification;
		// the message simply has one fewer asset line.
		log.Printf("[notify] resolve asset names failed finding=%d: %v", snap.FindingID, err)
	}
	item := notify.Item{
		FindingID:  snap.FindingID,
		Name:       snap.Name,
		VulnClass:  snap.VulnClass,
		Severity:   snap.Severity,
		Summary:    snap.Summary,
		Assets:     assets,
		FromStatus: snap.FromStatus,
		ToStatus:   snap.ToStatus,
	}
	if baseURL != "" {
		// The detail page route is defined in web/src/app/(main)/function/findings/detail/page.tsx;
		// it reads the finding id from the query parameter id.
		item.DetailURL = fmt.Sprintf("%s/function/findings/detail?id=%d", baseURL, snap.FindingID)
	}
	return item, nil
}

// takeTokens takes **at most want** tokens from a channel's token bucket and returns the number actually taken.
//
// One token = one message (one HTTP request). In realtime mode the caller passes as many as it needs;
// in digest mode a whole batch of findings sends just one message, so it passes 1.
//
// The bucket capacity is the channel's per-minute limit, refilled at a constant rate. ratePerMin<=0 means no rate limit;
// return a finite but sufficiently large value so an unbounded backlog cannot stall a loop iteration.
//
// The want cap is necessary: without it you could only drain the whole bucket, while the caller also has its own per-round cap;
// extra tokens would be unusable and vanish before the next refill — accumulated burst capacity would be unreachable,
// and even "no pending deliveries this round" would still consume a token.
func (n *Notifier) takeTokens(channelID int64, ratePerMin, want int, now time.Time) int {
	if want <= 0 {
		return 0
	}
	if ratePerMin <= 0 {
		return min(want, notifyUnlimitedBurstPerTick)
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	b := n.buckets[channelID]
	if b == nil {
		b = &notifyBucket{tokens: float64(ratePerMin), lastFill: now}
		n.buckets[channelID] = b
	}
	// Refill based on actual elapsed time, at ratePerMin/60 per second.
	if elapsed := now.Sub(b.lastFill).Seconds(); elapsed > 0 {
		b.tokens = minF(float64(ratePerMin), b.tokens+elapsed*float64(ratePerMin)/60)
		b.lastFill = now
	}
	// Add a tiny epsilon before flooring: token counts accumulate in floating point, and filling in two steps may give
	// 0.5 + 0.5 = 0.9999999999, which int() truncates to 0 — a mathematically full bucket yields no token.
	// 1e-9 is far smaller than one token and never masks a real shortfall.
	take := min(int(b.tokens+1e-9), want)
	if take <= 0 {
		return 0
	}
	b.tokens -= float64(take)
	return take
}

// enabled reads the master switch.
func (n *Notifier) enabled() bool {
	return n.pg.GetBool(settingNotifyEnabled, true)
}

// publicBaseURL returns the external address used for back-links, with any trailing slash removed.
func (n *Notifier) publicBaseURL() string {
	v, ok, err := n.pg.GetSetting(settingNotifyPublicBaseURL)
	if err != nil || !ok {
		return ""
	}
	return trimTrailingSlash(v)
}

// digestInterval returns the digest period, falling back to the default if invalid or unset.
func (n *Notifier) digestInterval() time.Duration {
	v, ok, err := n.pg.GetSetting(settingNotifyDigestMinutes)
	if err != nil || !ok {
		return time.Duration(notifyDefaultDigestMinutes) * time.Minute
	}
	m := 0
	if _, err := fmt.Sscanf(v, "%d", &m); err != nil || m <= 0 {
		return time.Duration(notifyDefaultDigestMinutes) * time.Minute
	}
	return time.Duration(m) * time.Minute
}

// notifyLimits reads the summary/asset render limits from the settings.
func notifyLimits(pg *db.DB) notify.Limits {
	summary, sOK, _ := pg.GetSetting(settingNotifySummaryMaxRunes)
	assets, aOK, _ := pg.GetSetting(settingNotifyAssetsMaxShown)
	return notify.Limits{
		SummaryRunes: notifyLimitValue(summary, sOK, notify.DefaultMaxSummaryRunes, notifySummaryMaxRunesCap),
		AssetsShown:  notifyLimitValue(assets, aOK, notify.DefaultMaxAssetsShown, notifyAssetsMaxShownCap),
	}
}

// notifyLimitValue resolves one stored render limit: def when the key is unset,
// unparseable, or outside [0, max]. 0 is a valid value (no truncation), which is
// why "unset" is carried by ok and not by the number.
func notifyLimitValue(v string, ok bool, def, max int) int {
	if !ok {
		return def
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < 0 || n > max {
		return def
	}
	return n
}

// parseSnapshot parses the event snapshot for a delivery.
func parseSnapshot(dl *db.NotificationDelivery) (notify.Snapshot, error) {
	var snap notify.Snapshot
	if len(dl.Snapshot) == 0 {
		return snap, fmt.Errorf("event snapshot is empty for delivery %d", dl.ID)
	}
	if err := json.Unmarshal(dl.Snapshot, &snap); err != nil {
		return snap, fmt.Errorf("failed to parse event snapshot for delivery %d: %w", dl.ID, err)
	}
	if snap.Kind == "" {
		// The event kind comes from the event row; the one in the snapshot may have been written by an older version.
		snap.Kind = dl.EventKind
	}
	return snap, nil
}

func deliveryIDs(deliveries []*db.NotificationDelivery) []int64 {
	out := make([]int64, 0, len(deliveries))
	for _, dl := range deliveries {
		out = append(out, dl.ID)
	}
	return out
}

func trimTrailingSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
