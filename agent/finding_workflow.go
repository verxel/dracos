package agent

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/verxel/dracos/db"
	actool "github.com/verxel/dracos/norma/tool"
)

const findingIDGuidance = "\n\n**Finding ID convention**: finding_id is the ID of the standalone vulnerability record; finding_node_id is the exploration node ID. The id in list_findings / list_task_findings / node_detail / get_task_node_detail remains the exploration node ID; read the standalone ID from the finding_id returned alongside it. get_finding_traffic / bind_finding_traffic use the standalone finding_id. The finding_id parameter of the legacy update_finding_report still takes finding_node_id. Do not use the number on the first line of report_finding for evidence tools, and do not guess other numbers after an ID error."

// The server supplies the persisted setting. A missing setting/host is off.
// Consulted at assembly and again on writes so an already-running session
// cannot keep binding after the user switches the feature off.
// Guarded by a lock for the same reason as the tool hooks.
var (
	findingTrafficBindingMu   sync.RWMutex
	findingTrafficBindingHook func() bool
)

// SetFindingTrafficBindingEnabled installs (or, with nil, removes) the hook.
func SetFindingTrafficBindingEnabled(f func() bool) {
	findingTrafficBindingMu.Lock()
	findingTrafficBindingHook = f
	findingTrafficBindingMu.Unlock()
}

// FindingTrafficBindingEnabled returns the current hook, or nil when none is set.
func FindingTrafficBindingEnabled() func() bool {
	findingTrafficBindingMu.RLock()
	defer findingTrafficBindingMu.RUnlock()
	return findingTrafficBindingHook
}

func findingTrafficBindingEnabled() bool {
	f := FindingTrafficBindingEnabled()
	return f != nil && f()
}

// Applied after ToolResolve: user descriptions and prompts remain intact, while
// all actual reporters (including Planner and custom chat agents) see the same
// API contract. Disabled/unbound tools are never reintroduced here.
func findingWorkflowTools(agentKey string, tools []actool.CoreTool) ([]actool.CoreTool, string) {
	if !findingTrafficBindingEnabled() {
		out := make([]actool.CoreTool, 0, len(tools))
		for _, tool := range tools {
			if tool.Name() == "bind_finding_traffic" {
				continue
			}
			if agentKey == "reporter" && (tool.Name() == "traffic_search" || tool.Name() == "traffic_get" || tool.Name() == "traffic_blob") {
				continue
			}
			switch tool.Name() {
			case "report_finding", "add_hint", "add_task_hint":
				// Work on a copy: toggling back on must restore the original schema.
				raw, _ := json.Marshal(tool.InputSchema())
				var schema map[string]any
				if json.Unmarshal(raw, &schema) == nil {
					stripTrafficParameters(schema)
					tool = DecorateTool(tool, tool.Description(), schema)
				}
			}
			out = append(out, tool)
		}
		return out, ""
	}
	out := append([]actool.CoreTool(nil), tools...)
	has := map[string]bool{}
	for i, tool := range out {
		has[tool.Name()] = true
		note := ""
		switch tool.Name() {
		case "report_finding":
			note = "\nBy default, the reporting agent verifies and binds traffic before writing the report. The reporter keeps verification commands, key output, existing real traffic IDs and their purposes in evidence so the reporting agent can cross-check against execution records; no extra packet lookup is needed for binding. Explicit immediate binding remains supported: traffic_refs or evidence_hint_id can submit verified references; the latter reads structured references from the specified hint in this task; if either is invalid, the whole report fails. TCP or no-packet cases do not need these optional parameters. Returns finding_id and finding_node_id for the standalone record and the exploration node, respectively."
		case "add_hint", "add_task_hint":
			note = "\nWhen handing off a confirmed vulnerability, keep the verified traffic's ID, purpose, note, and order in the corresponding hint's traffic_refs (a single item goes at the top level; for a batch, put it on the matching hints element), and state in text which specific vulnerability it proves. The caller must not hand off text only and drop existing traffic references. Unverified candidates must not be passed as evidence."
		case "get_finding_traffic", "bind_finding_traffic", "list_findings", "list_task_findings", "node_detail", "get_task_node_detail", "update_finding_report":
			note = findingIDGuidance
		}
		if note != "" {
			out[i] = DecorateTool(tool, tool.Description()+note, tool.InputSchema())
		}
	}
	guidance := ""
	if has["report_finding"] || has["add_task_hint"] || has["add_hint"] {
		guidance = "\n\n**Traffic evidence handoff (optional)**: automatic binding is performed by the reporting agent by default, after the vulnerability is recorded and before the report is written. The reporter should keep verification commands, key output, existing real traffic IDs and their purposes in evidence, and include intent_id in the task so the reporting agent can trace it; no extra packet lookup is needed for binding. When Auto / Planner reports on behalf of a worker, do not discard references the worker already has. add_hint / add_task_hint can hand off via traffic_refs; explicit immediate binding still supports report_finding's traffic_refs / evidence_hint_id. For TCP or no-packet cases, register normally; do not guess IDs and do not re-probe just to obtain packets."
		if has["add_task_hint"] && !has["add_hint"] {
			guidance += "\nWhen the platform chat has no task context, do not call report_finding directly; hand off to the corresponding existing task via add_task_hint, let the task agent register it, and verify the result with list_task_findings."
		}
		if has["prove_goal"] || has["goal_met"] {
			guidance += "\nBefore judging a goal complete, first finish reporting/handing off the evidence already gathered. Do not end the task or cancel the worker just because a text-based finding was registered while evidence handoff is still pending; no-packet cases do not require waiting or forced packet capture."
		}
	}
	if has["update_finding_report"] && has["bind_finding_traffic"] && has["get_finding_traffic"] {
		guidance += "\n\n**Automatic traffic association before reporting (enabled)**: you are responsible for verifying and binding traffic for the finding triggered this run before writing the report. First obtain the explicit finding_id and finding_node_id from the JSON returned by report_finding or from get_task_node_detail / list_task_findings. Read the finding details, the execution record of the corresponding intent, and the existing evidence list, preferring the real IDs handed off by the reporter. If this verification was HTTP and traffic tools are available, use traffic_search to filter candidates, then traffic_get to verify one by one that the request/response actually supports the finding; domains and timestamps are only for filtering and do not prove ownership. Associate confirmed evidence in reproduction order with bind_finding_traffic(finding_id, traffic_refs), choosing baseline / proof / verification / supporting and explaining the purpose. Only work on this finding; do not create duplicate findings or re-probe the target. After binding succeeds, call get_finding_traffic again to get the latest version, read the needed body, then pass the version actually read as evidence_version to update_finding_report (whose finding_id parameter still uses finding_node_id). Existing bindings need not be appended again. For TCP, not-captured, unavailable tools, or no exact match, skip automatic binding, write the report normally from text/command evidence and explain why, and must not guess just to complete the traffic set. Do not claim success if binding fails; preserve existing evidence and explain in the report why it was not bound."
	}
	if has["update_finding_report"] {
		guidance += findingVerificationGuidance
	}
	if guidance != "" || has["get_finding_traffic"] || has["update_finding_report"] {
		guidance += findingIDGuidance
	}
	return out, guidance
}

func stripTrafficParameters(schema map[string]any) {
	props, _ := schema["properties"].(map[string]any)
	delete(props, "traffic_refs")
	delete(props, "evidence_hint_id")
	if required, ok := schema["required"].([]any); ok {
		kept := required[:0]
		for _, key := range required {
			if key != "traffic_refs" && key != "evidence_hint_id" {
				kept = append(kept, key)
			}
		}
		schema["required"] = kept
	}
	if hints, ok := props["hints"].(map[string]any); ok {
		if items, ok := hints["items"].(map[string]any); ok {
			stripTrafficParameters(items)
		}
	}
}

// HintTrafficSchema is shared by the task-local and cross-task hint tools.
func HintTrafficSchema() map[string]any {
	return map[string]any{"type": "array", "description": "Optional: verified traffic references corresponding to a specific finding in this hint, kept in order; after handoff, report_finding can pass evidence_hint_id to carry these references.", "items": obj(map[string]any{"traffic_id": str("Real traffic ID"), "role": str("baseline / proof / verification / supporting"), "note": str("What conclusion this traffic supports")}, "traffic_id")}
}

func (t *ToolSet) findingRefsFromHint(hintID int64, explicit []db.TrafficRef) ([]db.TrafficRef, error) {
	if hintID <= 0 {
		return db.NormalizeTrafficRefs(explicit)
	}
	n, err := t.ts.GetNode(hintID) // local store only: inherited hints cannot supply evidence
	if err != nil {
		return nil, err
	}
	if n == nil || n.Kind != db.KindHint {
		return nil, fmt.Errorf("evidence_hint_id=%d must be a hint node of this task (inherited hints cannot be used directly for binding)", hintID)
	}
	var payload struct {
		Refs []db.TrafficRef `json:"traffic_refs"`
	}
	if err := json.Unmarshal(n.Payload, &payload); err != nil {
		return nil, err
	}
	return db.NormalizeTrafficRefs(append(append([]db.TrafficRef{}, explicit...), payload.Refs...))
}

// findingVerificationGuidance tells the report writer how to declare proof
// (S1). The server downgrades any finding whose declaration does not hold up,
// so the agent must never state a level or quote it cannot read in the bound body.
const findingVerificationGuidance = "\n\n**Verification (S1)**: when you call update_finding_report, also declare poe_level (0-4) and evidence_quotes. poe_level 1 = error, timing or response variation; 2 = structural manipulation (boolean, UNION, parser difference); 3 = actual data extracted; 4 = critical impact (admin credentials, code execution). L3 is the minimum for a verified finding. evidence_quotes must be exact lines copied from a bound proof or verification response body (read it with get_finding_traffic first), never from memory or from the report text; the server checks each quote verbatim after whitespace normalization. If you cannot quote the proof, omit the quotes: the finding then stays unverified, which is acceptable. Do not raise poe_level to get a verified status."
