package agent

import (
	"strings"
	"sync"

	"github.com/verxel/dracos/norma/harness"
)

// Wrap-up prompt (wrap-up / settlement prompt): when an agent is terminated because of 【step budget exhausted (MaxTurns)】 or
// 【timeout (run_seconds/MaxDuration)】, the SDK's settlement phase injects this prompt,
// telling the agent to first persist content it has identified but not yet written back, then output a one-sentence summary, avoiding an unfinished ending.
//
// Each agent's wrap-up prompt can be overridden in the admin UI as needed (stored in agents.wrapup_prompt); if left empty, the
// built-in default here is used. Only the 【prompt body】 is editable; which tools are disabled and how many turns the wrap-up itself gets are fixed code policy.

// wrapupHooksMu guards the four wrap-up hooks in this file: server wiring can run
// while agents build their settlement config on other goroutines.
var wrapupHooksMu sync.RWMutex

// wrapupOverride, if set, returns the stored wrap-up prompt for an agent key and
// whether a non-empty one exists. Wired by the server to the agents table (like
// PromptOverride for system prompts). nil / empty → the built-in default is used.
var wrapupOverride func(agentKey string) (string, bool)

// SetWrapupOverride installs (or, with nil, removes) the WrapupOverride hook.
func SetWrapupOverride(f func(agentKey string) (string, bool)) {
	wrapupHooksMu.Lock()
	wrapupOverride = f
	wrapupHooksMu.Unlock()
}

// WrapupOverride returns the current hook, or nil when none is set.
func WrapupOverride() func(agentKey string) (string, bool) {
	wrapupHooksMu.RLock()
	defer wrapupHooksMu.RUnlock()
	return wrapupOverride
}

// wrapupMaxTurnsOverride, if set, returns the admin-configured turn budget for the
// wrap-up phase of an agent and whether a positive one exists. Wired to the agents
// table. nil / ≤0 → the built-in per-agent default (wrapupTurnDefaults) is used.
var wrapupMaxTurnsOverride func(agentKey string) (int, bool)

// SetWrapupMaxTurnsOverride installs (or, with nil, removes) the WrapupMaxTurnsOverride hook.
func SetWrapupMaxTurnsOverride(f func(agentKey string) (int, bool)) {
	wrapupHooksMu.Lock()
	wrapupMaxTurnsOverride = f
	wrapupHooksMu.Unlock()
}

// WrapupMaxTurnsOverride returns the current hook, or nil when none is set.
func WrapupMaxTurnsOverride() func(agentKey string) (int, bool) {
	wrapupHooksMu.RLock()
	defer wrapupHooksMu.RUnlock()
	return wrapupMaxTurnsOverride
}

// Built-in default wrap-up prompts, indexed by agent key. The worker reuses the historically hard-coded settleWrapUpPrompt
// (defined in worker.go); planner/mainagent each have their own version; unmatched ones (custom agents) use the generic fallback.
var wrapupDefaults = map[string]string{
	"worker":    settleWrapUpPrompt,
	"planner":   plannerWrapUpDefault,
	"mainagent": mainAgentWrapUpDefault,
}

// wrapupTurnDefaults: built-in default turn budget for each agent's wrap-up phase 【itself】 (can be overridden by the admin UI with a value > 0).
// All are given 10 turns to ensure the wrap-up phase has enough steps to persist results. Unmatched ones use genericWrapupTurns.
var wrapupTurnDefaults = map[string]int{
	"worker":    10,
	"planner":   10,
	"mainagent": 10,
}

const genericWrapupTurns = 10

const plannerWrapUpDefault = "Your steps for this round of planning are about to run out——note that only 【this round】 is ending; the system will wake you up again as the situation evolves to continue planning. This is not the end of the task, and you do not need to wrap up the entire plan here. Put the conclusions you have already worked out this round into practice and don't let this round go to waste, but also 【do not force intents just to wrap up】 (0 intents this round is still a perfectly normal result): (1) If you have determined an exploration direction that 【should be dispatched now】, submit it in a single batch with add_intent (don't hold back what you've figured out); (2) For goals already achieved as proven by a finding/fact, call prove_goal to mark them met (don't miss any); (3) If you identify a serial exploitation chain that needs to be handled in steps, note it with TodoWrite so the next wake-up can continue dispatching it. When done, simply end this round; no summary text is needed."

const mainAgentWrapUpDefault = "Your steps are about to run out, and this interaction is about to end. Do not start any new exploration/operations. Please **use a single sentence in plain text** to summarize for the user the current progress, key conclusions, and suggested next step."

const genericWrapUpDefault = "You are about to be terminated because your budget is exhausted. First write back results you have completed but not yet persisted, then **use a single sentence in plain text** to summarize what you did and what key conclusions you reached (this sentence will be displayed as the result of this run)."

// WrapupDefault returns the built-in default wrap-up prompt for an agent key —
// used by the admin UI as the "restore default" value and empty-field placeholder.
func WrapupDefault(agentKey string) string {
	if d, ok := wrapupDefaults[agentKey]; ok {
		return d
	}
	return genericWrapUpDefault
}

// WrapupTurnsDefault returns the built-in wrap-up turn budget for an agent key —
// used by the admin UI as the "0 = default N" hint.
func WrapupTurnsDefault(agentKey string) int {
	if n, ok := wrapupTurnDefaults[agentKey]; ok {
		return n
	}
	return genericWrapupTurns
}

// resolveWrapup returns the effective wrap-up prompt: the DB override (if set and
// non-empty) over the built-in default.
func resolveWrapup(agentKey string) string {
	if override := WrapupOverride(); override != nil {
		if t, ok := override(agentKey); ok && strings.TrimSpace(t) != "" {
			return t
		}
	}
	return WrapupDefault(agentKey)
}

// resolveWrapupTurns returns the effective wrap-up turn budget: a positive DB
// override over the built-in per-agent default.
func resolveWrapupTurns(agentKey string) int {
	if override := WrapupMaxTurnsOverride(); override != nil {
		if v, ok := override(agentKey); ok && v > 0 {
			return v
		}
	}
	return WrapupTurnsDefault(agentKey)
}

// wrapupSettlement builds the settlement config for an agent's run. Prompt and the
// turn budget are admin-editable per agent; disabled tools are code-owned policy so
// a user can't edit away the "stop probing" guardrail. Resolved fresh each run
// (reads DB live), so edits apply on the next run without a restart.
func wrapupSettlement(agentKey string, disabledTools []string) *harness.Settlement {
	return &harness.Settlement{
		Prompt:        resolveWrapup(agentKey),
		DisabledTools: disabledTools,
		MaxTurns:      resolveWrapupTurns(agentKey),
	}
}

// ---------- Task-level timeout wrap-up prompt (see docs/task-level-timeout-and-wrapup-design.md) ----------
//
// These are 【two separate sets】 from the per-run wrap-up prompt: per-run means "your budget for this run is used up"; task timeout means
// "the whole task has reached its deadline and is about to end". The semantics are often opposite (especially for planner: per-run says "don't stop, keep planning",
// task timeout says "stop planning at the deadline and make the final determination"). Only configured for worker/planner.

// WrapupTaskTimeoutOverride / …TurnsOverride: DB overrides for the task-timeout
// wrap-up prompt and turns (wired to agents.task_timeout_wrapup_prompt /
// _max_turns, worker/planner only).
// Guarded by wrapupHooksMu, like the per-run hooks above.
var (
	wrapupTaskTimeoutOverride      func(agentKey string) (string, bool)
	wrapupTaskTimeoutTurnsOverride func(agentKey string) (int, bool)
)

// SetWrapupTaskTimeoutOverride installs (or, with nil, removes) the hook.
func SetWrapupTaskTimeoutOverride(f func(agentKey string) (string, bool)) {
	wrapupHooksMu.Lock()
	wrapupTaskTimeoutOverride = f
	wrapupHooksMu.Unlock()
}

// WrapupTaskTimeoutOverride returns the current hook, or nil when none is set.
func WrapupTaskTimeoutOverride() func(agentKey string) (string, bool) {
	wrapupHooksMu.RLock()
	defer wrapupHooksMu.RUnlock()
	return wrapupTaskTimeoutOverride
}

// SetWrapupTaskTimeoutTurnsOverride installs (or, with nil, removes) the hook.
func SetWrapupTaskTimeoutTurnsOverride(f func(agentKey string) (int, bool)) {
	wrapupHooksMu.Lock()
	wrapupTaskTimeoutTurnsOverride = f
	wrapupHooksMu.Unlock()
}

// WrapupTaskTimeoutTurnsOverride returns the current hook, or nil when none is set.
func WrapupTaskTimeoutTurnsOverride() func(agentKey string) (int, bool) {
	wrapupHooksMu.RLock()
	defer wrapupHooksMu.RUnlock()
	return wrapupTaskTimeoutTurnsOverride
}

var taskTimeoutWrapupDefaults = map[string]string{
	"worker":  workerTaskTimeoutDefault,
	"planner": plannerTaskTimeoutDefault,
}

const workerTaskTimeoutDefault = "**The entire task has reached its timeout limit and is about to end** (this is not your budget for this run; the whole exploration has reached its deadline). This is the last chance: (1) persist 【all】 content you have identified but not yet written back — new assets with insert_assets, exploration conclusions/facts with record_fact, confirmed vulnerabilities with report_finding; (2) do not start any new commands/probes; (3) **finally, use a single sentence in plain text** to summarize your key conclusions for this intent."

const plannerTaskTimeoutDefault = "**The entire task has reached its timeout limit and is about to end** (this is not just this round; the whole task is terminating). Based on 【all】 current facts and findings, make one final goal determination: for goals already proven achieved by evidence, call prove_goal to mark them met (don't miss any). **Do not generate any new intents** (dispatching intents now would not be executed anyway). Wrap up once the determination is done; no summary text is needed."

// TaskTimeoutWrapupDefault returns the built-in default task-timeout wrap-up prompt for an agent (used as an admin UI placeholder / restore-default value).
func TaskTimeoutWrapupDefault(agentKey string) string {
	return taskTimeoutWrapupDefaults[agentKey] // empty string when unconfigured (mainagent/chat)
}

// resolveTaskTimeoutWrapup: DB override (non-empty) > built-in default. An empty string means this agent has no task-timeout prompt
// (not worker/planner); in that case the caller should fall back to the per-run prompt.
func resolveTaskTimeoutWrapup(agentKey string) string {
	if override := WrapupTaskTimeoutOverride(); override != nil {
		if t, ok := override(agentKey); ok && strings.TrimSpace(t) != "" {
			return t
		}
	}
	return TaskTimeoutWrapupDefault(agentKey)
}

func resolveTaskTimeoutTurns(agentKey string) int {
	if override := WrapupTaskTimeoutTurnsOverride(); override != nil {
		if v, ok := override(agentKey); ok && v > 0 {
			return v
		}
	}
	return resolveWrapupTurns(agentKey) // by default, reuse the per-run turn count
}

// wrapupSettlementForTask builds settlement for a worker/planner run that is aware
// of the task deadline. See §5 of the design doc:
//   - clamped=true  → this run is squeezed by the task deadline: wrap-up due to Timeout = task deadline reached → task-timeout prompt;
//     wrap-up due to MaxTurns = steps exhausted first within the clamped window, task still has a few minutes left → fall back to per-run prompt.
//   - clamped=false → the task is still early: both reasons use the per-run prompt (i.e. degrades to wrapupSettlement).
//
// The PromptByReason handed to harness picks at wrap-up time based on the 【actual】 reason; without it, the build-time choice would mismatch.
func wrapupSettlementForTask(agentKey string, disabledTools []string, clamped bool) *harness.Settlement {
	perRun := resolveWrapup(agentKey)
	st := &harness.Settlement{
		Prompt:        perRun, // fallback (also the value for both reasons when not clamped)
		DisabledTools: disabledTools,
		MaxTurns:      resolveWrapupTurns(agentKey),
	}
	if clamped {
		if tt := resolveTaskTimeoutWrapup(agentKey); tt != "" {
			st.PromptByReason = map[harness.TerminalReason]string{
				harness.ReasonTimeout:  tt,     // task deadline reached
				harness.ReasonMaxTurns: perRun, // steps exhausted first, task still has time left
			}
			st.MaxTurns = resolveTaskTimeoutTurns(agentKey)
		}
	}
	return st
}
