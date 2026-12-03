package notify

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Filter defines the contract for the notification_channels.filter JSONB column,
// which stores a channel instance's filter settings. All fields are optional; the
// default is to allow everything. See ParseFilter for how malformed values fall back.
type Filter struct {
	// MinSeverity is the minimum severity (low/medium/high/critical); empty means no threshold.
	MinSeverity string `json:"min_severity"`
	// Empty TaskIDs or AssetIDs means no restriction. Otherwise, the event must match
	// at least one listed ID.
	TaskIDs  []int64 `json:"task_ids"`
	AssetIDs []int64 `json:"asset_ids"`
	// An empty VulnClassInclude accepts all classes. Otherwise, vulnclass must contain
	// at least one listed keyword. A match in VulnClassExclude always rejects the event,
	// taking precedence over inclusion. Matching uses case-insensitive substrings
	// instead of regular expressions, so a malformed pattern cannot silently disable
	// the channel.
	VulnClassInclude []string `json:"vulnclass_include"`
	VulnClassExclude []string `json:"vulnclass_exclude"`
	// OnStatusChange controls whether this channel receives vulnerability status
	// changes. It matters only in realtime mode.
	OnStatusChange bool `json:"on_status_change"`
}

// ParseFilter parses a channel filter configuration.
//
// **It never returns an error.** This is intentional: malformed filter settings
// fall back to the zero-value Filter (no filtering, so everything matches). For a
// vulnerability notification system, **an extra notification is much better than
// silently missing a critical one**. Treating a parse failure as a reason to send
// nothing would leave the user with a channel that appears configured but delivers
// no notifications, the worst failure mode.
func ParseFilter(raw []byte) Filter {
	var f Filter
	if len(raw) == 0 {
		return f
	}
	// On a parse failure, f stays at its zero value, which means no filtering.
	_ = json.Unmarshal(raw, &f)
	return f
}

// ValidMinSeverity reports whether s is a valid severity threshold. An empty string
// means that no threshold is set.
func ValidMinSeverity(s string) bool {
	if s == "" {
		return true
	}
	_, ok := severityRank[s]
	return ok
}

// Validate checks fields with **restricted values** in a filter configuration. Call
// it when saving a channel.
//
// This must be caught on write: Match treats an unknown threshold as `rank >= 0`,
// which is always true. A typo such as "hgih" in min_severity would make the filter
// **silently stop filtering** and accept everything. While this follows the package's
// preference for extra notifications over missed ones, users may believe that they
// configured severity filtering while all findings are sent, with no indication of
// the mistake. Reject this kind of silent degradation at the entry point.
//
// Validate is used only on the **write** path. Reads continue to use ParseFilter's
// permissive behavior so existing invalid values do not make a channel unreadable.
func (f Filter) Validate() error {
	if !ValidMinSeverity(f.MinSeverity) {
		return fmt.Errorf("invalid min_severity %q, available: low / medium / high / critical, or leave empty for no limit", f.MinSeverity)
	}
	return nil
}

// Match determines whether an event should be delivered to a channel with this filter.
//
// **It never returns an error**, for the same reason as ParseFilter: any internal
// anomaly is treated as a match. Checks run in this order: event type, severity
// threshold, task/asset scope, then vulnerability-class keywords.
func Match(f Filter, s Snapshot) bool {
	// Status-change events are sent only to channels that explicitly enable them.
	// This is off by default because most users expect notifications for new findings,
	// not an activity log of every status transition.
	if s.Kind == EventFindingStatusChanged && !f.OnStatusChange {
		return false
	}
	if !AtLeast(s.Severity, f.MinSeverity) {
		return false
	}
	if len(f.TaskIDs) > 0 && !slices.Contains(f.TaskIDs, s.TaskID) {
		return false
	}
	if len(f.AssetIDs) > 0 && !intersectsInt(f.AssetIDs, s.AssetIDs) {
		return false
	}
	// Exclusion takes precedence: any excluded keyword rejects the event, even if an
	// inclusion keyword also matches.
	if len(f.VulnClassExclude) > 0 && containsAnyFold(s.VulnClass, f.VulnClassExclude) {
		return false
	}
	if len(f.VulnClassInclude) > 0 && !containsAnyFold(s.VulnClass, f.VulnClassInclude) {
		return false
	}
	return true
}

func intersectsInt(a, b []int64) bool {
	// Both sets contain only a few dozen user-selected values, so a linear scan is
	// sufficient; building a map would cost more than it saves.
	for _, v := range b {
		if slices.Contains(a, v) {
			return true
		}
	}
	return false
}

// containsAnyFold reports whether s contains any keyword, ignoring case.
func containsAnyFold(s string, keywords []string) bool {
	lower := strings.ToLower(s)
	for _, kw := range keywords {
		kw = strings.ToLower(strings.TrimSpace(kw))
		if kw != "" && strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}
