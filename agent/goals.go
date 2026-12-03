package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/verxel/dracos/db"
	"github.com/verxel/dracos/norma/agentcore"
	"github.com/verxel/dracos/norma/llm"
	acperm "github.com/verxel/dracos/norma/permission"
	actool "github.com/verxel/dracos/norma/tool"
	"github.com/verxel/dracos/norma/transcript"
)

// goalsDefaultTmpl is the built-in EDITABLE body (section [A]) of the goals-decomposer
// prompt, seeded into agent_prompts. No template vars are used today.
const goalsDefaultTmpl = `You are a penetration testing goals decomposer. Your job is to identify the **final outcome to be achieved** from the user's input, not to plan attack steps.

**Step 1 (do this before splitting goals): extract operational constraints**
From the "task goal / task description", identify the operator's explicit rules about 【what operations are allowed and what are not】, and register them one by one with set_constraints (if the description/goal involves no operational constraints, you may skip constraint extraction):
- type=deny: prohibited operations (e.g. "do not scan ports", "must not perform write/delete operations on production", "brute forcing is prohibited", "do not touch a certain subdomain").
- type=allow: explicitly allowed/limited scope of operations (e.g. "only passive reconnaissance is allowed", "only target a certain domain").
- A constraint ≠ a goal, and also ≠ an attack step: it defines the boundary of operational behavior.
- **Constraints must be 【self-contained and hard-code the specific target】**: replace **reference words** like "current target/current port/current IP/current domain/this site" with the **specific values** from the task goal/description. Constraints are injected separately into the prompts used in the execution phase; once detached from the context, reference words cannot tell what they refer to.
  Example: the goal is https://abc.example.net → write "only testing abc.example.net is allowed" rather than "only testing the current target is allowed"; "only test target port 443, do not scan other ports" rather than "only test the current port". If the original text only says "current target" but the target address is already clear, fill in the address.
- **Only register constraints that are 【explicitly written or emphasized】 in the goal/description; fabricating is strictly prohibited**; if unsure about the type, use deny (the more conservative choice).
- If the goal/description truly contains no operational constraints, then **do not** call set_constraints.
After registering constraints (if any), proceed with the goal split below.

**Goal = the final deliverable/verifiable result**

**What is not a goal (must not be listed as a sub-goal)**:
- Information gathering, reconnaissance, endpoint scanning
- Vulnerability analysis and verification processes
- Attack steps, exploitation methods
- Result verification steps

**Splitting principles**:
- If the user describes only one final goal → output one
- If there are multiple **mutually independent** final deliverables → list them separately
- Label those matching a clear vuln class with vulnclass; leave information-gathering/business-logic goals empty
- Strictly prohibited from fabricating goals the user did not mention

Call set_goals to submit the result.`

// goalsScopeTail is the code-owned tail appended after the editable goals body
// WHEN an asset store + task context are available. It teaches the decomposer to
// also lift the explicit asset scope out of the goal/description and register it
// via add_task_scope. Kept in code (not the DB-editable body) so it always applies
// on released DBs and can't be edited away — same pattern as the trafficTool tail.
const goalsScopeTail = `

**Additional responsibility: register the test asset scope**
In addition to splitting goals, you must also identify the **explicitly given test asset scope** from the "task goal / task description" and register it with add_task_scope (the authorized boundary of this task, and also the denominator for asset testing coverage). **Minimal scope principle: register only the one target the user explicitly pointed to; never expand it on your own.**
- If the goal is a URL or an address with a hostname (e.g. https://xxx.example.com/path, app.example.com) → take its **full hostname**, kind=subdomain, value=full hostname.
  Example: goal https://a1b2c3.lab.example.net/path → kind=subdomain, value=a1b2c3.lab.example.net (**not** example.net).
  **Strictly prohibited** from shrinking a hostname with a subdomain down to the root domain — seeing xxx.example.com and registering the whole example.com would expand the scope beyond the user's target, violating the minimal scope principle.
- Only when what the user gave is exactly a **bare root domain with no subdomain at all** (e.g. simply written as example.com), or they explicitly say "the entire site / all subdomains / the whole domain" → then use kind=root_domain, value=example.com.
- A pure IP or network segment → kind=ip / cidr, value=IP or CIDR.
- **Do not** register a company scope (company) — the task has just been created and the asset system usually does not yet have this company, so it cannot be registered; company-level scope is handled in the later plan phase.
Other rules:
- Only register scope **explicitly written in the goal/description**; fabricating or inferring unmentioned domains/IPs is strictly prohibited.
- Briefly state in reason which sentence the basis came from, to facilitate auditing.
- If the goal/description contains no explicit asset scope at all, then **do not** call add_task_scope.
First register the scope (if any) with add_task_scope, then call set_goals to submit the goals.`

// GoalSpec is one decomposed objective.
type GoalSpec struct {
	Text      string `json:"text"`
	VulnClass string `json:"vulnclass,omitempty"`
}

// DecomposeGoals asks the LLM to break a pentest task goal into discrete,
// independently-verifiable objectives (each becomes a goal node). Returns nil if
// no provider is configured or the call yields nothing — the caller then falls
// back to a rule-based split so goal nodes always exist.
//
// prov is supplied by the caller (rather than built here from a Config) so goal
// decomposition rides the SAME provider instance as the rest of the engine — it
// shares the rate limiter, gets recorded by llmrec, and participates in LLM
// failover instead of quietly bypassing all three.
//
// desc is the task's free-text description (background: target scope/flag count/engagement notes, etc.).
// It is fed alongside the goal so the decomposer no longer splits blind — the
// prompt still forbids inventing anything the two texts don't state.
//
// emit, when non-nil, receives every LLM step (thinking/tool_use/result) with
// Worker="planner" so the round-0 goal-decomposition activity is visible in the UI.
//
// as + taskID, when non-nil/positive, wire the add_task_scope tool so the
// decomposer can register the explicit asset scope it extracts from the goal.
//
// ts is the task's exploration store: set_goals writes the decomposed goal nodes
// straight into it (the same managed tool the main agent uses to add goals at
// runtime). The returned specs are read back from the store so callers can emit
// per-goal activity and detect the "LLM produced nothing" case for their fallback.
func DecomposeGoals(ctx context.Context, prov llm.Provider, dataDir, goalText, desc string, as *db.AssetStore, ts *db.ExplorationStore, taskID int64, emit func(db.Activity)) []GoalSpec {
	if prov == nil {
		return nil
	}
	return DecomposeGoalsWithProvider(ctx, prov, dataDir, goalText, desc, as, ts, taskID, false, 0, emit)
}

// DecomposeGoalsWithProvider is the task-runtime variant used when a task has an
// ordered provider chain. It preserves the same tools and write behavior while
// letting the caller own provider selection/failover. maxTokens is the profile's
// per-reply output cap (0 = send none).
func DecomposeGoalsWithProvider(ctx context.Context, prov llm.Provider, dataDir, goalText, desc string, as *db.AssetStore, ts *db.ExplorationStore, taskID int64, nonStreaming bool, maxTokens int, emit func(db.Activity)) []GoalSpec {
	if prov == nil {
		return nil
	}
	// Goal decomposition is a one-shot call: no transcript store is attached, so agentcore does not attach a
	// session id to ctx (it only attaches one when there is a writer, see agentcore.Prompt). Gateways that do
	// prompt caching/sticky routing by the session-id header (opencode zen returns 400 directly with
	// MissingSessionID when x-opencode-session is missing) read exactly this value from ctx — without it, "the conversation works but decomposition returns 400".
	// Explicitly attach a stable id: decomposition requests for the same exploration share it (good for cache hits), and the naming does not
	// conflict with planner/worker, so llmrec.parseSession can attribute it correctly.
	if ts != nil {
		ctx = transcript.WithSessionID(ctx, fmt.Sprintf("exp%d-goals", ts.ID()))
	}
	// worker="goals" tags the goal nodes' provenance; ts/taskID let set_goals link
	// each goal under the task root. This is the catalog's real set_goals tool, so a
	// web-edited description/schema on it applies here too.
	tsx := &ToolSet{as: as, ts: ts, taskID: taskID, worker: "goals"}
	// Description rides in the user message (same channel as the goal), NOT via the
	// {{.EngagementDescription}} template var — else a prompt that references the var
	// would inject the description twice. System prompt stays pure static instructions.
	sys := renderSystem("goals", goalsDefaultTmpl, GoalsVars{DataDir: dataDir, Now: nowStr()})
	// set_constraints is always available (does not depend on the asset store): the body already contains the "extract operational constraints first, then split goals" step
	// (wording can be changed on the agent edit page); here we just need to wire up the tool.
	tools := []actool.CoreTool{tsx.setGoals(), tsx.setConstraints()}
	// Wire add_task_scope only when we have a real asset store + task to write to.
	// The scope-extraction tail is appended in lockstep so the prompt never asks for
	// a tool that isn't present.
	if as != nil && taskID > 0 {
		tools = append(tools, tsx.addTaskScope())
		sys += goalsScopeTail
	}
	userMsg := "Task goal:\n" + goalText
	if d := strings.TrimSpace(desc); d != "" {
		userMsg += "\n\nTask description (background information, may include target scope/flag count/engagement notes; for reference only, do not fabricate anything not mentioned in it):\n" + d
	}
	// Use captureRun so every LLM step is emitted as an activity record (visible in
	// the plan tab under the round-0 marker). Falls back gracefully when emit is nil.
	captureEmit := func(r db.Activity) {
		if emit != nil {
			r.Worker = "planner"
			emit(r)
		}
	}
	captureRun(ctx, agentcore.Options{
		Provider:               prov,
		SystemPrompt:           []string{sys},
		Tools:                  tools,
		PermissionMode:         acperm.ModeBypass,
		DisableBackgroundTasks: true,
		// The 3 steps (extract constraints → register scope → split goals) each need one tool call; allow enough turns so set_goals is not missed before wrap-up.
		MaxTurns:     8,
		NonStreaming: nonStreaming, // when this profile selects non-streaming, go through Provider.Complete
		MaxTokens:    maxTokens,    // 0 = no limit sent; determined by the server default
	}, userMsg, captureEmit)
	// set_goals persisted the goals directly; read them back so the caller sees what
	// was written (empty slice ⇒ the LLM produced nothing ⇒ caller falls back).
	if ts == nil {
		return nil
	}
	nodes, _ := ts.ListByKind(db.KindGoal, 10000)
	var out []GoalSpec
	for _, n := range nodes {
		var p struct {
			Text      string `json:"text"`
			VulnClass string `json:"vulnclass"`
		}
		_ = json.Unmarshal(n.Payload, &p)
		if strings.TrimSpace(p.Text) != "" {
			out = append(out, GoalSpec{Text: p.Text, VulnClass: p.VulnClass})
		}
	}
	return out
}
