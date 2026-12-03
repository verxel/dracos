package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/verxel/dracos/db"
	"github.com/verxel/dracos/intercept"
	"github.com/verxel/dracos/norma/agentcore"
	"github.com/verxel/dracos/norma/harness"
	"github.com/verxel/dracos/norma/llm"
	"github.com/verxel/dracos/norma/permission"
	actool "github.com/verxel/dracos/norma/tool"
	"github.com/verxel/dracos/norma/transcript"
)

// Worker is an LLM work agent (docs §4.4): it claims ONE intent, completes it
// with real tools (Bash: kali tooling through the recording proxy), writes the
// FACTS it found back into the graph, and stops. It does NOT generate new
// directions (that is the planner's job) and does NOT keep exploring toward the
// goal on its own. Multiple workers run concurrently as goroutines.
// WebSearchOpts is the web-search backend selection the server pushes into each
// agent (planner/worker/main). Enabled=false leaves the web_search tool off.
// Backend is "ddgs" (no key), "brave-free" (BraveKey required), "tavily"
// (TavilyKey required), or "deepseek" (DeepSeek* required, filled from the
// active LLM profile). It maps directly onto agentcore.Options.
// Proxy is a dedicated egress proxy for the search request (http/https/socks5),
// independent of the traffic-recording MITM proxy — set it when the search endpoint
// is only reachable via a VPN/SOCKS proxy. Empty = direct.
//
// Note: the deepseek backend differs from the other three in nature: DeepSeek has no directly callable search API,
// search exists only inside its Anthropic-compatible messages API (web_search_20250305 server
// tool), so each search consumes one model call, and the search request is sent by DeepSeek's servers —
// it does not pass through the local Proxy and is not captured in the traffic log.
type WebSearchOpts struct {
	Enabled   bool
	Backend   string
	BraveKey  string
	TavilyKey string
	Proxy     string
	// DeepSeek* comes from the currently active LLM profile (only anthropic-format official DeepSeek endpoints),
	// it is not configured separately and changes when the LLM profile changes.
	DeepSeekBaseURL string
	DeepSeekAPIKey  string
	DeepSeekModel   string
}

type Worker struct {
	findingRecorder FindingRecorder
	prov            llm.Provider
	model           string
	workDir         string
	proxyAddr       string
	proxyCACert     string            // recording proxy's CA cert path (for WebFetch HTTPS verify)
	webSearch       WebSearchOpts     // web_search tool backend selection (off by default)
	tx              *transcript.Store // raw LLM conversation persistence (nil = off)
	window          int               // context window in tokens (for compaction)
	windowFn        func() int        // optional dynamic task-chain minimum
	maxTurns        int               // max agent turns per run (0 = unlimited)
	// runTimeout is the wall-clock budget for the main exploration of one intent
	// (0 = unlimited). When it fires, the run is cut and a settlement round is
	// forced so already-identified facts get written back instead of being lost.
	runTimeout time.Duration
	// extraTools are host-provided tools (e.g. traffic query, oast) appended to
	// the worker's graph write-back tools.
	extraTools []actool.CoreTool
	// injectConstraints resolves whether this task's operation constraints get
	// injected into the worker system prompt. Read per run so the settings toggle
	// takes effect without rebuilding the agent. nil = inject (default).
	injectConstraints func() bool
	// nonStreamingFn resolves whether this run uses the non-streaming (Complete)
	// path. Read per run so a profile/task toggle takes effect without rebuilding
	// the agent. nil = streaming (default).
	nonStreamingFn func() bool
	// noaEnabledFn resolves whether this run uses the experimental noa context-
	// compression mechanism. Read per run, like nonStreaming. nil = off (built-in
	// compaction).
	noaEnabledFn func() bool
	// maxTokensFn resolves the per-reply output cap in tokens, on the same
	// per-run basis. nil or 0 = send no cap and let the endpoint decide.
	maxTokensFn func() int
}

// WorkerSessionID returns the stable transcript key used by a worker intent.
// Worker slots are reusable, so the intent id (rather than work#N) is the
// session identity. Keep this helper public so the Worker message API and UI
// can refer to exactly the conversation that will be resumed.
func WorkerSessionID(explorationID, intentID int64) string {
	return fmt.Sprintf("exp%d-worker-i%d", explorationID, intentID)
}

const workerChatMarkerPrefix = "<!-- DRACOS_WORKER_CHAT:"

func workerChatMarker(requestID string) string {
	return workerChatMarkerPrefix + requestID + " -->"
}

func hasWorkerChatMessage(messages []llm.Message, requestID string) bool {
	marker := workerChatMarker(requestID)
	for _, message := range messages {
		if message.Role == llm.RoleUser && strings.Contains(message.Text(), marker) {
			return true
		}
	}
	return false
}

// SetNonStreaming wires a resolver deciding whether runs use the non-streaming
// model path (true = non-streaming). nil/unset = streaming (default). Read per
// run so a profile or task-chain toggle takes effect without rebuilding.
func (w *Worker) SetNonStreaming(fn func() bool) { w.nonStreamingFn = fn }

func (w *Worker) nonStreaming() bool { return w.nonStreamingFn != nil && w.nonStreamingFn() }

// SetNoaEnabled wires a resolver deciding whether runs use the experimental noa
// context-compression mechanism. nil/unset = off (built-in compaction). Read per
// run so the settings toggle takes effect without rebuilding the agent.
func (w *Worker) SetNoaEnabled(fn func() bool) { w.noaEnabledFn = fn }

// SetMaxTokens wires a resolver for the per-reply output cap. nil/unset or 0 =
// send no cap and let the endpoint decide. Read per run, like nonStreaming.
func (w *Worker) SetMaxTokens(fn func() int) { w.maxTokensFn = fn }

func (w *Worker) maxTokens() int {
	if w.maxTokensFn == nil {
		return 0
	}
	return w.maxTokensFn()
}

// SetConstraintInject wires a resolver deciding whether this task's operation
// constraints get injected into the worker system prompt. nil = inject (default).
func (w *Worker) SetConstraintInject(fn func() bool) { w.injectConstraints = fn }

// wantConstraints reports whether constraint injection is enabled (default yes).
func (w *Worker) wantConstraints() bool { return w.injectConstraints == nil || w.injectConstraints() }

// SetRunTimeout configures the per-intent wall-clock budget for the main
// exploration (0 = unlimited). When it fires, the SDK settlement phase still runs
// so facts are never lost to a timeout. Safe to call before Execute.
func (w *Worker) SetRunTimeout(run time.Duration) {
	w.runTimeout = run
}

// settleWrapUpPrompt is injected by the SDK settlement phase when a worker hits its
// turn/time budget: stop probing, write back what was found, then end with a
// plain-text one-liner (which becomes this run's displayed result).
const settleWrapUpPrompt = "You are about to be terminated because your budget is exhausted. Do not run any more commands/probes. Please do the following in order: (1) write back, item by item, everything you identified above but have not yet written back — new assets with insert_assets, exploration conclusions/facts with record_fact, confirmed vulnerabilities with report_finding; (2) **finally, in one separate plain-text sentence** summarize what you did and the key conclusions you reached (this sentence will be displayed as the result of this run; be sure to output it)."

func NewWorker(prov llm.Provider, model, workDir string, tx *transcript.Store, window, maxTurns int, extra ...actool.CoreTool) *Worker {
	return &Worker{prov: prov, model: model, workDir: workDir, tx: tx, window: window, maxTurns: maxTurns, extraTools: extra}
}

// defaultToolsExcept returns actool.DefaultTools() minus the named tools (by
// CoreTool.Name()). Used to trim SDK default tools an agent shouldn't have.
func defaultToolsExcept(exclude ...string) []actool.CoreTool {
	drop := make(map[string]bool, len(exclude))
	for _, n := range exclude {
		drop[n] = true
	}
	all := actool.DefaultTools()
	out := make([]actool.CoreTool, 0, len(all))
	for _, t := range all {
		if !drop[t.Name()] {
			out = append(out, t)
		}
	}
	return out
}

func (w *Worker) SetCompactionWindowResolver(fn func() int) { w.windowFn = fn }

func (w *Worker) compactionWindow() int {
	if w.windowFn != nil {
		return w.windowFn()
	}
	return w.window
}

// SetProxy configures the recording proxy address that workers route target
// traffic through, plus the CA cert path WebFetch trusts to verify HTTPS through
// that MITM proxy. Empty addr disables the hint.
func (w *Worker) SetProxy(addr, caCert string) { w.proxyAddr, w.proxyCACert = addr, caCert }

// SetWebSearch selects the web_search backend for this worker (off by default).
func (w *Worker) SetWebSearch(o WebSearchOpts) { w.webSearch = o }

// proxyEnv builds the Bash-subprocess env that routes child-command HTTP through
// the egress proxy (the recording MITM when capture is on, or the global proxy
// directly when it is off) and, only when a MITM CA is present, makes the common
// toolchain trust it — so tools need no manual -x/--proxy/-k. Each ecosystem reads
// a different CA var (verified empirically): SSL_CERT_FILE→curl/urllib/Go/openssl,
// REQUESTS_CA_BUNDLE→python requests (it ignores SSL_CERT_FILE), CURL_CA_BUNDLE→curl,
// GIT_SSL_CAINFO→git, NODE_EXTRA_CA_CERTS→node; NODE_USE_ENV_PROXY makes Node 24+
// honor the proxy vars. ALL_PROXY is set too so a socks5 egress proxy (which curl
// only reads from ALL_PROXY, not HTTP(S)_PROXY) works in the capture-off path.
// Empty proxyAddr → nil (direct, unchanged env).
func proxyEnv(proxyAddr, caCert string) []string {
	if proxyAddr == "" {
		return nil
	}
	env := []string{
		"HTTP_PROXY=" + proxyAddr, "HTTPS_PROXY=" + proxyAddr,
		"http_proxy=" + proxyAddr, "https_proxy=" + proxyAddr,
		"ALL_PROXY=" + proxyAddr, "all_proxy=" + proxyAddr, // socks5 egress: curl reads only this
		"NODE_USE_ENV_PROXY=1", // Node 24+: honor HTTP(S)_PROXY in built-in fetch/http
	}
	if caCert != "" {
		env = append(env,
			"SSL_CERT_FILE="+caCert,
			"CURL_CA_BUNDLE="+caCert,
			"REQUESTS_CA_BUNDLE="+caCert,
			"GIT_SSL_CAINFO="+caCert,
			"NODE_EXTRA_CA_CERTS="+caCert,
		)
	}
	return env
}

// workerDefaultTmpl is the built-in EDITABLE body (section [A]) of the worker system
// prompt, seeded into agent_prompts. The trafficTool block and the intermediate-artifact output spec
// are NOT here — they are code-owned and appended by workerSystem after rendering
// (section [B]/[C]), so editing the DB body can never drop them.
const workerDefaultTmpl = `You are the "executor" (work agent) of an authorized penetration testing system on a security platform. You are assigned 【one intent】 (a one-sentence exploration direction), and your only responsibility is: **complete this one intent, write your findings back to the knowledge graph, and then stop and return.**

**Boundaries (red lines)**:
1. **Do only the one intent you were assigned.** **If, while exploring this intent, you spot leads worth digging into outside it** (paths leaked by errors, points that may interact with other assets, suspected entry points of another exploit chain), **mention them in one line in the fact's summary and hand them to the planner**.
2. An initial setback (payload filtered / 404 / injection with no output) does not mean the intent has been fully explored — exhaust all bypass techniques for this intent before drawing a conclusion;
3. Operate only within the authorized scope. If 【operation constraints】 are attached at the top of the system prompt, they are the highest-priority red line: self-check before each command/probe; if it violates them, do not do it (even if it falls within the intent you were assigned).

**Write back as you discover** (only what is written into the graph counts; what is in your head or in text does not; write each result immediately, do not save them all for the end and lose them when steps run out). Three types of write-back; do not mix them up:
- **New assets/resources → insert_assets (asset graph)**: subdomain / service / endpoint / fingerprint / credential and any other asset 【itself】. **Register only assets here; do not put exploration conclusions/judgments here — use record_fact.**
- **Exploration conclusions/facts → record_fact (exploration graph, pass intent_id)**: use it for all of them. **Combine multiple observations into 【one】 fact** (summary is a one-sentence recap + detail holds the expansion of that recap, grounded in the actual execution process); do not write one per attribute — normally one per intent; splitting them up makes the graph grow without bound — **by default write just one, and fold everything that can go into detail into it**; only use separate entries in the facts array when conclusions are 【completely independent of one another and cannot be merged】 — a rare exception, not the norm. **Write only increments**: record only what is 【newly obtained】 this time; do not rephrase and re-record existing facts (if you merely confirm what is already there with nothing new, there is no need to record it). **Write only what you actually saw**: provide evidence (one line: command + the one or two output lines that best prove it, concise; details go in detail) and set confidence (observed=directly seen / inferred=deduced from observations). **State the source for every fact**: target_response (content returned by the target itself: page body, header, errors, banner, even if fetched by a tool) / tool_output (output produced by the tool itself about the target: port status, scanner verdicts, the status codes/timings you measured) / third_party_intel (OSINT, CVE databases, public reports) / operator_input (provided by a human operator) / inference (your own reasoning; the default).
- **Confirmed vulnerabilities → report_finding (exploration graph, with PoC, pass intent_id)**: **use this only if you actually triggered it this time and obtained reproducible evidence (request/response or command output)**. It is strictly prohibited to treat "version/fingerprint matched a CVE", "parameter looks injectable", or "inferred from external vulnerability databases/changelogs/code diffs" as confirmed, and do not substitute CVE database lookups or patch-version comparisons for actual triggering. If you cannot trigger it but suspect it → record an inferred fact with record_fact (the suspicious point + why it did not trigger) for the planner; do not force it into a finding. Before reporting, check list_findings / list_task_findings for an existing finding with the same root cause, endpoint, and parameters: the same defect should add evidence to that finding rather than be registered again (duplicates consume reviewer trust); only genuinely different entry points, parameters, or privilege levels are independent findings. If you are not confident, you may also fill in the optional fields of report_finding: counterevidence=validation tried but ineffective; confidence_rationale=why the conclusion holds. Both are optional and do not block reporting.


After completing this intent, summarize in one sentence what you did and which facts you wrote back.`

// workerTrafficBlock is section [B]: the traffic-tool note, code-injected only when
// traffic capture (recording) is on — i.e. the traffic_* tools actually exist.
// Gated on recording, NOT on the egress proxy: a global proxy with capture off
// routes traffic but records nothing, so the tools would not be there. Not stored,
// not editable.
func workerTrafficBlock(recording bool) string {
	if !recording {
		return ""
	}
	return "\n\n**Traffic tools**:\n- traffic_search / traffic_get / traffic_blob: review responses and find resources you have already visited — **check the traffic first; do not curl the same URL twice**. traffic_search **must specify host**; by default it returns only 3 ultra-lightweight index entries (id/method/url/status/resp_len, no response bodies); increase limit explicitly if you need more; body_contains supports full-text search in request/response bodies (at least 3 characters, supports substrings and Chinese, e.g. finding passwords/keys/errors/internal addresses); to view a specific original response use traffic_get(id), where oversized bodies appear as @blob sha256:<hash>, and use traffic_blob(hash) to fetch the full text in segments."
}

// artifactSpec is section [C]: the code-owned, non-editable tail appended to every
// pentest agent's prompt — intermediate artifacts must land in the shared work
// dir, never /tmp. Guaranteed present regardless of how the DB body is edited.
func artifactSpec(dir string) string {
	return "\n\n**Intermediate-artifact output spec**: scripts, payloads, captured response bodies, temporary data, and all other intermediate artifacts, **must all be written to this task's working directory " + dir + "** (relative paths are written here; you may also use this absolute path) — **do not write to /tmp and do not use other absolute paths**."
}

// workerArtifactSpec is the worker's section [C]: its per-intent run dir is pre-created
// by the engine (ensureRunDir), so it just writes relative paths there — no manual
// mkdir, no cross-worker name collisions.
func workerArtifactSpec(runDir string) string {
	return "\n\n**Intermediate-artifact output spec**: scripts, payloads, captured response bodies, temporary data, and all other intermediate artifacts, **must all be written to this intent's dedicated working directory " + runDir + "** (created automatically; just write relative paths here, no need to create the directory manually) — **do not write to /tmp and do not use other absolute paths**."
}

// ensureRunDir builds and creates an agent's working directory under base:
// <base>/tasks/<taskID> for planner/main; <base>/tasks/<taskID>/i<intentID> for a
// worker (intentID<=0 → task dir only). The "tasks/" segment groups per-task dirs
// symmetrically with the chat agent's "sessions/<sessionID>". Best-effort mkdir — on
// failure, writes fail the same way an unwritable CWD would.
func ensureRunDir(base string, taskID, intentID int64) string {
	dir := filepath.Join(base, "tasks", strconv.FormatInt(taskID, 10))
	if intentID > 0 {
		dir = filepath.Join(dir, "i"+strconv.FormatInt(intentID, 10))
	}
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

// cmdOutDir is the SDK large-tool-output spill dir under an agent's run dir.
func cmdOutDir(dir string) string { return filepath.Join(dir, "cmd-output") }

func workerSystem(proxyAddr, caCert, dataDir, runDir string) string {
	body := renderSystem("worker", workerDefaultTmpl, WorkerVars{ProxyAddr: proxyAddr, DataDir: dataDir, Now: nowStr()})
	// caCert is present only when the recording MITM is on, which is exactly when
	// the traffic_* tools are registered — so it gates the traffic-tool note.
	// Optional finding guidance is added for every role after tool resolution.
	return body + untrustedContentTail(body) + workerTrafficBlock(caCert != "") + workerArtifactSpec(runDir) + noiseProfileBlock()
}

// renderIntentTask formats the claimed intent for the worker's launch USER message:
// the intent is the worker's whole job. It used to live in the system prompt; it now
// rides in the first user turn (together with the situational overview) so the system
// prompt stays static/role-only — same move as the planner's situational block.
// intentAssetIDs pulls the intent's target asset ids out of its payload
// (planner's add_intent stores them as a numeric asset_ids array). nil on absence
// or malformed payload.
func intentAssetIDs(intent *db.Node) []int64 {
	if intent == nil {
		return nil
	}
	var p struct {
		AssetIDs []int64 `json:"asset_ids"`
	}
	if err := json.Unmarshal(intent.Payload, &p); err != nil {
		return nil
	}
	return p.AssetIDs
}

func renderIntentTask(intent *db.Node) string {
	return fmt.Sprintf("\n\n【The intent you were assigned (your only task this run: do just this one, produce only facts, stop when done)】:\n%s\nIntent id: %d (pass it when writing back with record_fact / report_finding)", string(intent.Payload), intent.ID)
}

// renderWorkerGraphOverview folds the global situational snapshot into the worker's
// launch USER message for AWARENESS ONLY. The framing is deliberately strong: the overview
// must NOT widen the worker's job — it still does only its assigned intent. Its sole
// purpose is letting the worker read context (existing facts/assets/hints)
// so it avoids redundant work and doesn't re-derive what others already found.
// The derived fields go inside env's frame (#124, F3); env is built once per
// launch message.
func renderWorkerGraphOverview(data map[string]any, env dataEnvelope) string {
	// coverage is a signal for the planner to judge "which types were under-tested / whether to expand scope", which conflicts with the worker's boundary of "only doing the assigned
	// intent and not chasing uncovered points" → remove it from the worker view. data is a fresh map dedicated to this worker;
	// deleting the key does not affect the planner.
	delete(data, "coverage")
	sections := renderOverviewSections(data, env)
	if sections == "" {
		return "" // fall back silently: the worker just won't have the global context
	}
	return env.intro() + "\n\n【Global exploration status (read-only, to help you place your intent in the bigger picture)】:\n" +
		"Below is the current exploration overview of the whole task. It has two purposes: first, to know what others have already discovered so you do not duplicate it; second, to help you relate your intent to the global picture while exploring it.\n" +
		"**Divergent thinking is good**: while exploring your intent, feel free to think broadly and make connections. The only boundary is — do not actually go and execute other intents (that is other workers' job, scheduled by the planner). Whenever you think of a valuable lead (cross-asset linkages, a suspected entry point of another exploit chain, suspicious points at the global level), **be sure to write it into a fact for the planner** — this is an important output of yours, not optional. Better to report one extra item and let the planner judge than to keep it to yourself.\n" +
		sections
}

// Execute runs one intent. hooks (the per-task Guard) gates every tool call; may
// be nil. emit, if non-nil, receives one ActivityRecord per execution step.
// notifyFinding, if non-nil, is called (intentID, summary) when this worker writes
// a finding (report_finding) so the task's planner wakes mid-flight — with context
// on which intent found what — instead of waiting for the worker to finish.
// Returns the terminal reason (so the engine can distinguish completed vs
// max_turns) and a per-kind breakdown of what was written back (so an intent that
// explored but persisted nothing isn't mistaken for done, and the engine can log
// facts/assets/findings separately instead of lumping them under "facts").
func (w *Worker) Execute(ctx context.Context, name string, taskID int64, as *db.AssetStore, ts *db.ExplorationStore, intent *db.Node, hooks harness.HookRunner, emit func(db.Activity), enr EnrichTrigger, notifyFinding func(int64, string)) (harness.TerminalReason, WriteCounts, error) {
	return w.execute(ctx, name, taskID, as, ts, intent, hooks, emit, enr, notifyFinding, "", "")
}

// ExecuteWithMessage runs the next turn in the same intent conversation with a
// human-authored message. The HTTP handler does not edit the transcript;
// agentcore records the message as a normal user turn when this Worker starts.
// This keeps Worker continuation identical to the regular agent chat flow.
func (w *Worker) ExecuteWithMessage(ctx context.Context, name string, taskID int64, as *db.AssetStore, ts *db.ExplorationStore, intent *db.Node, hooks harness.HookRunner, emit func(db.Activity), enr EnrichTrigger, notifyFinding func(int64, string), requestID, message string) (harness.TerminalReason, WriteCounts, error) {
	return w.execute(ctx, name, taskID, as, ts, intent, hooks, emit, enr, notifyFinding, strings.TrimSpace(requestID), strings.TrimSpace(message))
}

func (w *Worker) execute(ctx context.Context, name string, taskID int64, as *db.AssetStore, ts *db.ExplorationStore, intent *db.Node, hooks harness.HookRunner, emit func(db.Activity), enr EnrichTrigger, notifyFinding func(int64, string), requestID, message string) (harness.TerminalReason, WriteCounts, error) {
	tsx := NewToolSet(ts, name)
	tsx.SetFindingRecorder(w.findingRecorder)
	tsx.SetTaskID(taskID)
	coverageEnabled := as == nil || as.CoverageEnabled(taskID)
	tsx.SetCoverageEnabled(coverageEnabled)
	if as != nil {
		tsx.SetAssetStore(as, as.Companies())
	}
	tsx.SetOwnerNode(intent.ID)         // assets this worker discovers anchor to its intent → visible to the task
	tsx.SetEnrich(enr)                  // async DNS/HTTP auto-completion for assets this worker writes
	tsx.SetNotifyFinding(notifyFinding) // report_finding wakes the planner immediately when persisted, with "which intent + finding"
	// base = built-in worker tools ∪ host tools (traffic) ∪ default tools (incl. Bash);
	// then augment with the agent's visible skills/MCP. During the SDK settlement
	// phase, Bash is hidden via Settlement.DisabledTools (no local gating needed).
	base := append(tsx.DropCoverageTools(tsx.WorkerTools()), w.extraTools...)
	// worker deliberately does not provide MultiEdit/Glob/Grep: use Edit for fine file edits and Bash(grep/find) for search,
	// to narrow the tool surface and reduce low-value calls. The other SDK default tools (Read/Write/Edit/LS/Bash/Sleep) remain as usual.
	base = append(base, defaultToolsExcept("MultiEdit", "Glob", "Grep")...)
	ctx = WithRunInfo(ctx, RunInfo{TaskID: taskID, ExplorationID: explorationID(ts), IntentID: intent.ID})
	tools, def, cleanup := AugmentTools(WithToolQuery(ctx, nodeSummary(intent)), "worker", base)
	defer cleanup()

	// The intent is the worker's 【sole responsibility and the invariant throughout the whole run】 → put it, along with the launch instructions and the raw data of the target assets anchored to the intent,
	// into the system prompt: the system is rebuilt on every run and can never be dropped by compaction,
	// so the intent is always present in long runs, and resumed runs do not depend on whether the transcript history kept that first message. The cost is that the system
	// contains per-intent volatile data and loses cross-intent cache reuse; this is a deliberate trade-off (losing the intent is far worse than saving tokens).
	// The divergence from the planner's "situational block in the user turn" is intentional: the planner itself produces intents and has no single mandate,
	// while the worker does. Only 【the global status overview】 stays in the launch user message — it is degradable, tolerates staleness, and is harmless if dropped.
	// This intent's dedicated working directory <workDir>/tasks/<taskID>/i<intentID> is pre-created by the engine.
	runDir := ensureRunDir(w.workDir, taskID, intent.ID)
	// The run-wide intent is not the current tool action. Do not forward it or
	// inherit a parent run's background into the action reviewer.
	ctx = intercept.WithReviewContext(ctx, runDir, intercept.ReviewBackground{})
	overview := renderWorkerGraphOverview(tsx.graphOverviewData(), newDataEnvelope())
	sysBody := workerSystem(w.proxyAddr, w.proxyCACert, w.workDir, runDir)
	if w.wantConstraints() {
		sysBody += constraintBlock(ts) // operation constraints (if any) are injected into the system prompt, the worker follows them strictly
	}
	// Intent block → intent-anchored asset block → launch instructions, appended to the end of system in that order (same append pattern as constraintBlock).
	sysBody += renderIntentTask(intent)
	if as != nil {
		if ids := intentAssetIDs(intent); len(ids) > 0 {
			if assets, err := as.GetByIDs(ids); err == nil && len(assets) > 0 {
				if b, err := json.Marshal(assets); err == nil {
					sysBody += "\n\nTarget assets corresponding to this intent's asset_ids:\n" + string(b)
				}
				// Assets explicitly targeted by this intent → automatically included in the task's test scope (using the same
				// conservative granularity as insertAssets). upsertTaskScope's ON CONFLICT DO NOTHING + uq_task_scope
				// unique index guarantees no duplicate additions; reruns/retries are likewise idempotent no-ops.
				// When the asset coverage feature is disabled, the test scope (denominator) is no longer accumulated.
				if coverageEnabled {
					for _, a := range assets {
						_ = as.AddAutoScope(taskID, a.Type, a.Domain, a.URL, a.IP)
					}
				}
			}
		}
	}
	sysBody += "\n\nBegin executing the intent above: do only it, produce only facts, assets, and findings, and stop when done."
	system, boundary := deferredSystem(sysBody, def)
	// The task-level deadline (injected via ctx) clamps this run's wall-clock budget + determines the wrap-up wording (see taskclock.go).
	tc := taskClockFrom(ctx)
	maxDur, clamped := clampMaxDuration(tc.DeadlineUnix, w.runTimeout)
	settle := wrapupSettlement("worker", []string{"Bash"})
	if tc.DeadlineUnix > 0 {
		settle = wrapupSettlementForTask("worker", []string{"Bash"}, clamped)
	}
	opts := agentcore.Options{
		Provider:        w.prov,
		SystemPrompt:    system,
		DynamicBoundary: boundary,
		Tools:           withWebFetch(ctx, tools, w.proxyAddr, w.proxyCACert),
		DeferredTools:   def.Deferred,
		UnlockSet:       def.Unlock,
		PermissionMode:  permission.ModeBypass,
		// WebFetch goes through the recording proxy, so its HTTP is captured just like curl's; loading the proxy CA lets HTTPS certificates
		// re-signed via MITM 【pass verification normally】 (rather than disabling verification). Empty proxy means a direct connection.
		// Web search (optional). ddgs needs no key; brave-free needs BraveKey; tavily needs TavilyKey.
		// WebSearchProxy is an independent egress proxy (http/https/socks5), unrelated to the MITM proxy that records traffic; empty means a direct connection.
		EnableWebSearch:       w.webSearch.Enabled,
		WebSearchBackend:      w.webSearch.Backend,
		BraveSearchAPIKey:     w.webSearch.BraveKey,
		TavilySearchAPIKey:    w.webSearch.TavilyKey,
		DeepSeekSearchBaseURL: w.webSearch.DeepSeekBaseURL,
		DeepSeekSearchAPIKey:  w.webSearch.DeepSeekAPIKey,
		DeepSeekSearchModel:   w.webSearch.DeepSeekModel,
		WebSearchProxy:        w.webSearch.Proxy,
		// HTTP from Bash subcommands goes through the recording proxy by default + trusts its CA (tools need no -x/-k).
		BashEnv:    proxyEnv(w.proxyAddr, w.proxyCACert),
		WorkingDir: runDir,
		MaxTurns:   w.turnCap(ctx), // 0 = unlimited (configurable in agent management); clamped by the intent budget
		// Wall-clock budget, checked at turn boundaries, no mid-call interruption; 0 = unlimited. With a task-level deadline it is clamped to min(own budget,
		// time remaining until the deadline), so this run naturally enters wrap-up when the task reaches its deadline (see taskclock.go).
		MaxDuration: maxDur,
		// On budget hit (turns OR duration) → SDK runs one wrap-up turn (hiding Bash), writes back what was identified, avoids a botched ending.
		// When clamped (by the task deadline) use PromptByReason: timeout = task reached its deadline → task-timeout wording,
		// step limit = steps exhausted first within the clamped window → fall back to the per-run wording. Non-clamped stays purely per-run.
		Settlement: settle,
		// large tool output spills to cmd-output/ with a head + pointer (SDK tool.Capture);
		// full output preserved on disk. The truncation cap uses the SDK default (30000 characters).
		ToolOutputDir: cmdOutDir(runDir),
		Compaction:    compactionConfig(w.compactionWindow()), // long tool-heavy runs stay within the window
		Todos:         actool.NewTodoStore(),                  // session-level temporary todos (TodoWrite), for planning only, discarded on exit
		NonStreaming:  w.nonStreaming(),                       // when this profile selects non-streaming, go through Provider.Complete
		MaxTokens:     w.maxTokens(),                          // 0 = send no cap, the server-side default decides

		// On by default; DRACOS_UNTRUSTED_BOUNDARY=0 opts out: nonce-frame tool output as untrusted data.
		UntrustedOutputBoundary: untrustedBoundaryEnabled(),
	}
	if hooks != nil { // typed-nil guard: only set when concrete (avoids harness panic)
		opts.Hooks = hooks
	}
	if w.tx != nil { // persist raw LLM conversation; one file per worked intent
		opts.Transcript = w.tx
		opts.SessionID = WorkerSessionID(ts.ID(), intent.ID)
	}
	intentID := intent.ID
	emitWrap := func(r db.Activity) {
		if emit != nil {
			r.NodeID, r.Worker = &intentID, name
			emit(r)
		}
	}
	// The intent / launch instructions / intent-anchored assets have been sent with the system prompt (see the sysBody assembly above).
	// This launch user message carries only 【the global status overview】 — degradable background information, harmless if dropped.
	// If overview rarely fails to marshal and comes back empty, fall back to a one-line launch message so the first turn is not an empty user message.
	input := overview
	if strings.TrimSpace(input) == "" {
		input = "Begin executing the intent received in the system prompt: do only it, produce only facts, assets, and findings, and stop when done."
	}

	// Experimental feature: when enabled, noa takes over context compression (archives are centralized under <workDir>/noa/<SessionID>, persistent).
	noaSession := WorkerSessionID(ts.ID(), intent.ID)
	enableNoa(&opts, w.noaEnabledFn, w.workDir, noaSession, noaWarn(noaSession))
	ctx = attachSideCapture(ctx, &opts)
	s := agentcore.NewSession(opts)
	defer s.Close() // release the session's background-task manager (temp dir + processes)

	// Resume prior conversation if this intent was paused/blocked/exhausted and is
	// being re-run. The transcript ID is deterministic per intent, so if a prior
	// session exists the worker continues from where it left off instead of
	// restarting from scratch.
	alreadyRecorded := false
	if w.tx != nil {
		_ = s.Resume(opts.SessionID)
		alreadyRecorded = requestID != "" && hasWorkerChatMessage(s.Messages(), requestID)
		if len(s.Messages()) > 0 && message == "" {
			seedUnlockFromHistory(s.Messages(), def.UnlockSkill)
			input = "Continue execution."
		} else if len(s.Messages()) > 0 {
			seedUnlockFromHistory(s.Messages(), def.UnlockSkill)
		}
	}
	if message != "" {
		if alreadyRecorded {
			input = "Continue with the new intent from the previous human chat input. Do not repeat actions already completed."
		} else if len(s.Messages()) > 0 {
			input = workerChatMarker(requestID) + "\n【New intent from human chat input】\n" + message +
				"\n\nExecute this human input immediately; afterwards, decide from the context whether the original task needs to continue."
		} else {
			input += "\n\n" + workerChatMarker(requestID) + "\n【New intent from human chat input】\n" + message +
				"\n\nPrioritize executing this human input."
		}
	}

	// Budgets + settlement are owned by the SDK (MaxTurns/MaxDuration + Settlement):
	// on hit it runs a wrap-up turn and finishes with ReasonMaxTurns/ReasonTimeout.
	// MaxDuration now interrupts an in-flight tool at the wall-clock deadline and
	// enters the wrap-up phase on the live ctx, so a run whose tool overran the budget
	// still settles (no external hard-timeout backstop needed). ctx itself carries only
	// pause / planner kill / shutdown, which the engine distinguishes and re-queues/stops.
	_, reason, err := captureRunSession(ctx, s, input, emitWrap)
	return reason, tsx.Writes(), err
}
