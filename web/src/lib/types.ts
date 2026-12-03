// DRACOS domain model — types used across the UI.
// Derived from the functional specification (section 7: key data shapes).

export type TaskStatus = "created" | "queued" | "running" | "paused" | "done" | "failed" | "timeout";
export type EngineMode = "exploring" | "paused" | "stalled" | "idle";

export interface Task {
  id: string;
  name?: string; // Optional task name; empty/omitted means unnamed and falls back to description.
  category_id?: number;
  category_name?: string;
  pinned?: boolean;
  pinned_at?: string | null;
  description: string;
  goal: string;
  status: TaskStatus;
  created_at: string;
  created_unix?: number; // created_at as unix seconds (run-duration calc)
  completed_at?: string; // RFC3339 finish time (done/failed); "" if unfinished
  completed_unix?: number; // completed_at as unix seconds (0/undef if unfinished)
  last_activity_unix?: number; // unix seconds of the last activity (0/undef if none)
  paused?: boolean;
  queued?: boolean;
  active?: boolean;
  in_flight?: number;
  findings?: { critical: number; high: number; medium: number; low: number }; // Registered finding counts by severity.
  last_activity?: string;
  stalled?: boolean;
  goals_total?: number;
  goals_met?: number;
  engine_mode?: EngineMode;
  tokens?: TokenTotal; // whole-task token consumption
  llm_profile_id?: number; // LLM profile used; absent = default profile
  llm_profile_ids?: number[]; // ordered task-level failover chain
  active_llm_profile_id?: number; // profile used by the next LLM call
  llm_rotate?: boolean; // per-intent round-robin over task LLM chain heads (#85)
  llm_failover_state?: "default" | "ready" | "chain_exhausted" | string;
  llm_failover_reason?: string;
  source_task_ids?: string[]; // directly related tasks inherited as read-only context
  archive_blocked_by_task_id?: string; // live direct dependent that must be archived first
  company_ids?: number[]; // associated company scopes; current company assets join the task at creation
  coverage_enabled?: boolean; // Asset coverage toggle, set at creation and enabled by default; false disables calculation/display.
}

export interface TaskCategory {
  id: number;
  name: string;
  task_count: number;
  created_at: string;
  updated_at: string;
}

export interface TaskTemplate {
  id: number;
  name: string;
  description: string;
  goal: string;
  category_id?: number | null; // Initial category; null/omitted means none.
  intercept_rules?: AssetInterceptRuleInput[]; // Initial task-level block/allow rules.
  created_at: string;
  updated_at: string;
}

export interface DeleteTaskOptions {
  delete_assets: boolean;
  delete_traffic: boolean;
  delete_files: boolean;
  delete_findings: boolean;
  delete_llm_records: boolean;
}

export interface DeleteTaskResult {
  deleted: string;
  assets_deleted: number;
  assets_detached: number;
  traffic_deleted: number;
  files_deleted: boolean;
  findings_deleted: number;
  llm_records_deleted: number;
  cleanup_warning?: string;
}

export type TaskArchiveState =
  | "archive_queued"
  | "archiving"
  | "archive_failed"
  | "ready"
  | "restore_queued"
  | "restoring"
  | "restore_failed"
  | "delete_queued"
  | "deleting"
  | "delete_failed";

export interface TaskArchiveTokenStats {
  calls?: number;
  input_tokens?: number;
  output_tokens?: number;
  cache_read_tokens?: number;
  cache_write_tokens?: number;
}

export interface TaskArchive {
  id: number;
  task_id: number;
  state: TaskArchiveState;
  phase: string;
  progress: number;
  error?: string;
  warnings?: string[];
  format_version: number;
  sha256?: string;
  original_size: number;
  compressed_size: number;
  task_name: string;
  task_description: string;
  task_goal: string;
  original_status: TaskStatus;
  category_id?: number;
  category_name?: string;
  source_task_ids: number[];
  remaining_timeout_seconds: number;
  data_counts: Record<string, number>;
  aggregate_stats: {
    tokens?: TaskArchiveTokenStats;
    skills?: Record<string, number>;
    tools?: Record<string, number>;
    findings?: Record<string, number>;
  };
  archived_at?: string;
  requested_at: string;
  created_at: string;
  updated_at: string;
}

export interface TaskArchivePage {
  items: TaskArchive[];
  total: number;
  page: number;
  size: number;
}

export interface ArchiveBatchItem {
  id: string;
  archive_id?: number;
  ok: boolean;
  queued: boolean;
  error?: string;
}

// ---- Asset graph (global, shared across tasks) ----
export type AssetType =
  | "company"
  | "domain"
  | "ip"
  | "port"
  | "service"
  | "site"
  | "endpoint"
  | "parameter"
  | "tech"
  | "credential"
  | "data";

export type NodeState = "observed" | "confirmed" | "tombstoned";

export interface AssetNode {
  id: string;
  type: AssetType;
  name: string;
  key: string; // nkey
  value?: string;
  company_id?: string; // Owning company asset ID; empty means unassigned.
  state: NodeState;
  confidence: number; // 0..1
  attrs?: Record<string, unknown>;
  first_seen: string;
  last_seen: string;
}

export type AssetRel =
  | "owns"
  | "resolves"
  | "exposes"
  | "runs"
  | "serves"
  | "has_endpoint"
  | "has_param"
  | "fingerprinted"
  | "authenticates_as"
  | "reachable"
  | "has_subdomain";

export interface Edge {
  src: string;
  dst: string;
  rel: AssetRel | ExploreRel;
}

// Task asset view — server-side enriched, paginated.
export interface TaskAssetRef {
  id: string;
  name?: string;
  key: string;
  attrs?: Record<string, unknown>;
}

export interface TaskAssetItem extends AssetNode {
  techs?: TaskAssetRef[];
  auth?: TaskAssetRef[];
  params?: TaskAssetRef[];
}

export interface TaskAssetView {
  counts: Record<string, number>;
  total: number;
  items: TaskAssetItem[];
}

// ---- New unified asset model (new backend) ----
export type NewAssetType = "root_domain" | "ip" | "subdomain" | "app" | "service" | "endpoint";

export interface Asset {
  id: number;
  type: NewAssetType;
  company_id?: number;
  task_ids: number[];
  domain?: string;
  root_domain?: string;
  ip?: string;
  c_segment?: string;
  port?: number;
  icp?: string;
  bound_domains?: string[];
  open_ports?: { port: number; service?: string }[];
  record_type?: string;
  record_value?: string[] | string;
  bundle_id?: string;
  app_name?: string;
  category?: string;
  app_description?: string;
  app_icp?: string;
  url?: string;
  service_type?: string;
  service_name?: string;
  favicon_mmh3?: string;
  status_code?: number;
  content_length?: number;
  page_title?: string;
  technologies?: string[];
  auth?: Record<string, unknown>[];
  method?: string;
  params?: Record<string, unknown>[];
  extra?: Record<string, unknown>;
  last_seen: string;
  task_source?: string;
  task_source_summary?: string;
  task_source_node_id?: number;
}

export interface IntentAsset {
  intent_id: number | string;
  asset_id: number;
  type: NewAssetType;
  label: string;
  source: string;
  source_summary: string;
  source_node_id?: number;
  source_task_id: number;
  inherited: boolean;
}

export interface TaskAssetMutation {
  requested: number;
  attached: number;
  existing: number;
}

export interface TaskAssetScopeMutation {
  requested: number;
  assets_linked: number;
  assets_existing: number;
  scopes_added: number;
  scopes_existing: number;
}

// ---- Asset coverage graph (per task) ----
// A node in the force-directed asset coverage map. Keys are unique: asset="a:<id>",
// company="c:<id>", and root domain without an asset row="r:<domain>".
// in_scope=false marks a gray context node shown only to connect the graph.
export interface CoverageGraphNode {
  key: string;
  kind: "company" | "root_domain" | "subdomain" | "ip" | "service" | "app" | "endpoint";
  label: string;
  tested: boolean;
  in_scope: boolean;
  asset_id?: number;
  company_id?: number;
  domain?: string;
  root_domain?: string;
  ip?: string;
  url?: string;
  port?: number;
  service_type?: string;
  app_name?: string;
  page_title?: string;
  status_code?: number;
}

export interface CoverageGraphEdge {
  src: string;
  dst: string;
}

export interface CoverageGraphData {
  nodes: CoverageGraphNode[];
  edges: CoverageGraphEdge[];
}

// Intents, facts, and findings linked to an asset in this task's exploration graph.
export interface CoverageAssetRef {
  id: number;
  kind: string;
  state: string;
  summary: string;
  source_task_id?: string;
  inherited?: boolean;
}
export interface CoverageAssetRefs {
  intents: CoverageAssetRef[];
  facts: CoverageAssetRef[];
  findings: CoverageAssetRef[];
}

// ---- Workspace file manager (workDir) ----
export interface WorkspaceEntry {
  name: string;
  path: string; // workspace-relative, forward slashes
  dir: boolean;
  size: number;
  mtime: number; // unix millis
}
export interface WorkspaceListing {
  path: string;
  entries: WorkspaceEntry[];
}
export interface WorkspaceFile {
  path: string;
  size: number;
  binary: boolean;
  too_large?: boolean;
  content?: string;
}

// One task test-scope entry (coverage denominator and authorization boundary).
export interface TaskScopeRow {
  id: number;
  task_id: number;
  kind: "company" | "root_domain" | "subdomain" | "ip" | "cidr" | "icp" | "keyword";
  company_id?: number;
  company_name?: string; // Resolved by a backend JOIN with companies; present only for kind=company.
  domain?: string;
  net?: string;
  value?: string;
  source: "auto" | "agent" | "manual";
  reason?: string;
}

export type CompanyScopeKind = "domain" | "host" | "ip" | "cidr" | "icp" | "keyword";

// Structured asset-scope rule submitted when adding a company.
export interface CompanyScopeRule {
  kind: CompanyScopeKind;
  value: string;
}

// Result of writing asset-scope rules. errors are invalid rows in this submission;
// warnings are pre-existing issues that may affect ownership results, such as an
// asset whose ip field contains a hostname.
export interface CompanyScopeMutation {
  added: number;
  skipped: number;
  invalid: number;
  errors?: string[];
  warnings?: string[];
}

// One company asset-scope rule (the sole source of truth for ownership).
export interface ScopeRow {
  id: number;
  company_id: number;
  kind: CompanyScopeKind;
  domain?: string; // Present when kind=domain.
  net?: string; // Present when kind=ip|cidr.
  value?: string; // May be returned directly by the backend for kind=icp|keyword.
  raw: string; // Original user input, used for display and editing.
  reason?: string;
}

// Company: a type=company asset node, logo, asset count, and asset-scope rules.
export interface Company {
  id: number;
  name: string;
  logo?: string; // Remote logo URL; if empty, the UI uses the first letter of the name.
  asset_count: number;
  scope?: ScopeRow[];
}

// ---- Exploration graph (per task) ----
export type ExploreKind = "task" | "begin" | "goal" | "intent" | "fact" | "finding" | "hint" | "digest";
export type GoalState = "open" | "met" | "abandoned";
export type IntentState = "open" | "running" | "paused" | "done" | "blocked" | "exhausted" | "stopped";
export type FindingState = "confirmed" | "dismissed";
export type HintState = "active" | "consumed";
export type ExploreRel = "spawns" | "derived_from" | "yields" | "proves" | "covers";

export interface TaskNode {
  id: string;
  type: ExploreKind;
  payload?: string;
  priority: number; // 0..10
  state: string; // GoalState | IntentState | FindingState | HintState
  origin: string;
  ts: string;
  source_task_id?: string;
  inherited?: boolean;
  delete_reason?: string; // Reason for soft-deleting an intent (state='deleted').
}

// One activity-feed page: nodes paginated by creation order, their edges, and
// the opposite endpoint nodes (refs indexed by ID), so each item can show its
// origin and result without loading the entire graph.
export interface ExplorationNodePage {
  items: TaskNode[];
  total: number;
  page: number;
  size: number;
  edges: Edge[];
  refs: Record<string, TaskNode>;
  // Node ID → assets anchored to that node (shown when expanding feed items,
  // including nodes on this page and their neighbors).
  assets: Record<string, FindingAsset[]>;
}

export interface ExplorationNodeQuery {
  page?: number;
  size?: number;
  kinds?: ExploreKind[];
  states?: string[];
  q?: string;
  order?: "asc" | "desc";
}

// Goal used by the goal-management card (the backend splits payload into text/vulnclass).
export interface TaskGoal {
  id: string;
  text: string;
  vulnclass?: string;
  state: string; // GoalState
  origin?: string;
  ts: string;
}

// Operational constraint used by the constraint-management card (allow or deny).
export type ConstraintKind = "allow" | "deny";
export interface TaskConstraint {
  id: string;
  kind: ConstraintKind;
  text: string;
  origin?: string;
  ts?: string;
}

// ---- Findings ----
export type Severity = "critical" | "high" | "medium" | "low";

// Finding remediation states: pending, in progress, confirmed, resolved, fixed,
// false positive, ignored, duplicate, and risk accepted.
export type FindingStatus =
  | "pending"
  | "in_progress"
  | "confirmed"
  | "resolved"
  | "fixed"
  | "false_positive"
  | "ignored"
  | "duplicate"
  | "risk_accepted";

// Verification status (S1): the automated proof-of-exploitation outcome, distinct from the
// human triage status above. "blocked" is produced by no path yet but is displayed when present.
export type VerificationStatus = "verified" | "unverified" | "blocked" | "not_assessed" | "false_positive";

// An asset linked to a finding (label is pre-rendered by the backend).
export interface FindingAsset {
  id: string;
  type: string;
  label: string;
}

export interface Finding {
  traffic_count?: number;
  evidence_version?: number;
  report_evidence_version?: number;
  report_stale?: boolean;
  poe_level?: number; // proof-of-exploitation level (3 or 4 when verified); 0 = none declared
  verification_status?: VerificationStatus; // automated verification outcome (S1)
  verification_note?: string; // why the status was reached; empty when verified
  counterevidence?: string; // what was tested and did not work; optional, omitted when empty
  confidence_rationale?: string; // why the conclusion holds; optional, omitted when empty
  id: string;
  finding_id?: string; // Row ID in the standalone findings table; handle for status updates (older task nodes may omit it).
  vulnclass: string;
  name?: string; // Finding name; falls back to vulnclass when empty.
  severity: Severity;
  status: FindingStatus;
  summary: string;
  evidence: string;
  report?: string; // Detailed Markdown report; returned only by detail endpoints, empty in lists.
  intent_id?: string;
  param_id?: string;
  task_id?: string;
  task_description?: string;
  source_task_id?: string;
  inherited?: boolean;
  assets?: FindingAsset[];
  ts: string;
}

// Server-side paginated response for the findings list.
export interface FindingsPage {
  items: Finding[];
  total: number;
  page: number;
  page_size: number;
}

export interface FindingGroup {
  task_id: string | number | null;
  task_name?: string; // Optional task name; empty/omitted means unnamed.
  task_description: string;
  task_status: string;
  count: number;
  critical: number;
  high: number;
  medium: number;
  low: number;
  last_found_at: string;
}

export interface FindingGroupsPage {
  items: FindingGroup[];
  total: number;
  finding_total: number;
  page: number;
  page_size: number;
}

export interface FindingDeepenResponse {
  task_id: string;
  intent_id: string;
  state: IntentState;
  queued: boolean;
}

// Aggregated finding statistics (summary cards and finding-type dropdown),
// calculated server-side and unaffected by pagination.
export interface FindingStats {
  total: number;
  pending: number;
  critical: number;
  high: number;
  medium: number;
  low: number;
  vulnclasses: string[];
  tasks: FindingTaskOption[];
}

// One option in the findings page's task filter: a task with findings
// (an empty description means the task was deleted, so the UI falls back to its
// ID) and its finding count.
export interface FindingTaskOption {
  id: string | number;
  name?: string; // Optional task name; empty/omitted means unnamed.
  description: string;
  count: number;
}

// Findings-list pagination, filtering, and sorting parameters.
export interface FindingQuery {
  page: number;
  pageSize: number;
  severity?: "all" | Severity;
  status?: "all" | FindingStatus;
  verificationStatus?: "all" | VerificationStatus;
  vulnclass?: string;
  task?: string; // Task ID; "all"/empty means no task filter.
  query?: string;
  sort?: "severity" | "time";
  // Asset-tree node key; selecting a node selects its whole subtree.
  // Empty means no asset filter.
  assetScope?: string;
}

// ---- Findings by asset ----
export type FindingAssetKind = "company" | "root_domain" | "subdomain" | "ip" | "service" | "app" | "endpoint" | "none";

// One node in the asset tree. Keys are a:<id> (asset), c:<id> (company),
// r:<domain> (root domain without an asset row), or __none__ (unassigned).
export interface FindingAssetNode {
  key: string;
  parent?: string;
  kind: FindingAssetKind;
  label: string;
  asset_id?: number;
  company_id?: number;
  self: number; // Findings directly attached to this asset.
  total: number; // Unique findings, including descendants.
  critical: number;
  high: number;
  medium: number;
  low: number;
  last_found_at: string;
}

export interface FindingAssetTree {
  nodes: FindingAssetNode[];
  finding_total: number;
  truncated: boolean;
  dropped_kinds?: string[];
}

// FINDING_UNASSIGNED_ASSET corresponds to db.FindingUnassignedAsset in the backend.
export const FINDING_UNASSIGNED_ASSET = "__none__";

// ---- Activity / sessions ----
export type ActivityKind =
  | "tool_use"
  | "tool_result"
  | "text"
  | "thinking"
  | "result"
  | "user"
  | "intent" // LLM-generated exploration objective leading a worker session (UI-synthesized)
  | "round" // planner round boundary marker (engine-emitted)
  | "usage" // live cumulative token usage (per model turn); not rendered
  | "llm_switch" // automatic/manual task-level LLM switch
  | "llm_failover" // task-level provider switch / chain exhaustion audit event
  | "intercept_request"; // user-approval request from the intercept layer

// A file uploaded to a chat: path is relative to the session/task working
// directory (the Agent's current working directory).
export interface ChatAttachment {
  name: string;
  path: string;
  size: number;
  abs?: string; // Absolute path returned for a staged upload; include it in the task description before creation.
}

export interface Activity {
  turn_id?: string;
  run_id?: string;
  active_attempt?: boolean;
  history_mutable?: boolean;
  seq: number;
  intent_id?: string;
  worker: string; // session owner: planner | mainagent | work#1 ...
  ts: string;
  kind: ActivityKind;
  tool?: string;
  tool_use_id?: string;
  is_error?: boolean;
  summary: string;
  detail?: string;
  metadata?: {
    llm_transition?: LLMTransition;
  };
  source_task_id?: string;
  inherited?: boolean;
  main_seg?: number; // main-agent conversation segment (present only on worker="mainagent" rows)
  // token usage (present only on kind='result')
  input_tokens?: number;
  output_tokens?: number;
  cache_read_tokens?: number;
  cache_write_tokens?: number;
}

export interface LLMAuditProfile {
  id: number;
  name: string;
  format: string;
  model: string;
}

export interface LLMTransition {
  mode: "automatic" | "manual" | "exhausted";
  reason: string;
  previous?: LLMAuditProfile;
  next?: LLMAuditProfile;
}

export interface TaskLLMResolution {
  profile_id?: number;
  name: string;
  format: string;
  model: string;
  source: "task_chain" | "agent_binding" | "global_profile" | "environment" | "global";
  available: boolean;
  reason?: string;
}

export interface TaskLLMResolutions {
  mainagent: TaskLLMResolution;
  planner: TaskLLMResolution;
  worker: TaskLLMResolution;
}

// ---- Agent triggers (P3 scheduling; custom agents only) ----
export interface AgentTrigger {
  id: number;
  agent_key: string;
  enabled: boolean;
  interval_sec: number; // Interval in seconds; 0 disables the timer.
  on_finding: boolean; // Trigger when any task reports a finding.
  on_goal_met: boolean; // Trigger when any task meets a goal.
  on_task_timeout: boolean; // Trigger when any task times out.
  on_tool_call: boolean; // Trigger when a selected tool call completes.
  on_task_create: boolean; // Trigger when any task is created.
  interval_message: string; // Separate user message for each trigger condition.
  finding_message: string;
  goal_message: string;
  task_timeout_message: string;
  tool_call_message: string;
  task_create_message: string;
  tool_names: string[]; // Tool keys selected for on_tool_call (at least one).
  last_fire?: string;
}

// ---- Conversations (chat page) ----
export interface ActiveFindingRetest {
  id: number;
  finding_id: string;
  conversation_id: number;
  status: "pending" | "running";
}

export interface FindingRetest {
  id: number;
  finding_id: number;
  conversation_id: number | null;
  status: "pending" | "running" | "completed" | "failed" | "stopped";
  verdict: "" | "reproduced" | "fixed" | "inconclusive";
  notes: string;
  summary: string;
  evidence: string;
  error: string;
  created_at: string;
  started_at: string | null;
  finished_at: string | null;
}

export interface Conversation {
  id: number;
  running?: boolean; // live server state, returned with the conversation list
  agent_key: string;
  title: string;
  llm_profile_id?: number;
  pinned?: boolean;
  pinned_at?: string | null;
  created_at: string;
  updated_at: string;
}

// ---- Backend logs (/logs page) ----
export interface LogLine {
  seq: number;
  db_id?: number; // server_logs.id; present for DB-persisted lines
  ts: string;
  level: "info" | "warn" | "error";
  tag: string;
  text: string;
}

export type SessionRole = "mainagent" | "planner" | "worker" | "system";
export type SessionStatus = "running" | "paused" | "done" | "blocked" | "exhausted" | "pending" | "stopped" | "deleted";

// Daily token aggregate bucket (GET /api/tokens/daily).
export interface DailyTokenBucket {
  date: string; // "YYYY-MM-DD"
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}

// Per-worker token usage (GET /api/exploration/tokens).
export interface TokenUsage {
  worker: string;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}

export interface SessionTokenUsage {
  session: string;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}

export interface BatchControlItem {
  id: string;
  ok: boolean;
  status?: string;
  queued?: boolean;
  error?: string;
}

// Per-task result of a bulk category change. Failures only occur if a task was
// deleted; the category update itself is atomic.
export interface BatchCategoryItem {
  id: string;
  ok: boolean;
  error?: string;
}

// Whole-task (all agents) token aggregate.
export interface TokenTotal {
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}

// Global per-profile token spend from the llm_usage ledger (GET /api/tokens/usage).
export interface ProfileUsage {
  profile_name: string;
  calls: number;
  tasks: number;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
  // EUR cost from the profile's stored prices; absent when the profile has no price set.
  cost_eur?: number | null;
}

// One (profile, UTC day) token bucket for the dashboard's daily chart (new source).
export interface ProfileDayUsage {
  profile_name: string;
  date: string; // YYYY-MM-DD
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
}

// Response of GET /api/tokens/usage — the dashboard's "new" (llm_usage) token view.
export interface UsageStats {
  by_profile: ProfileUsage[];
  daily: ProfileDayUsage[];
}

// Per-model token usage for one task (GET /api/llm/records/by-model), from the
// always-on llm_usage metering ledger. calls = number of LLM calls on this model.
export interface ModelTokenStat {
  model: string;
  calls: number;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}

export interface Session {
  id: string;
  role: SessionRole;
  title: string;
  status: SessionStatus;
  live: boolean;
  last_activity: string;
  intent_id?: string;
  source_task_id?: string;
  inherited?: boolean;
  seg?: number; // main-agent session: which conversation segment (0 = original)
}

// ---- Security ----
export interface AuditEntry {
  ts: string;
  tool: string;
  action: "allow" | "block";
  reason?: string;
  command?: string;
}

export interface Audit {
  entries?: AuditEntry[];
  attributions?: Record<string, number>;
}

// ---- Traffic ----
export interface TrafficExchange {
  id: string;
  ts: string;
  host: string;
  method: string;
  url: string;
  status: number;
  content_type: string;
  resp_len: number;
}

export interface TrafficResp {
  enabled: boolean;
  proxy?: string;
  count?: number; // global total (unfiltered)
  total?: number; // rows matching the current filter (for pagination)
  page?: number;
  size?: number;
  exchanges?: TrafficExchange[];
}

// Full raw request/response of one exchange (lazy-loaded on row select).
export interface TrafficDetail {
  req: string;
  resp: string;
}

// One distinct recorded host with its exchange count (target picker).
export interface TrafficHost {
  host: string;
  count: number;
}

// ---- App settings (runtime toggles) ----
export interface Settings {
  traffic_capture: boolean;
  agent_traffic_binding: boolean; // Agent auto-binding of traffic evidence; off by default and does not affect manual binding.
  llm_record: boolean; // LLM recording toggle (off by default); disabled means no LLM calls are recorded.
  // Web search. brave_key_set / tavily_key_set reflect whether a key is stored
  // (the values are never returned). On PUT, send the corresponding field to set/clear.
  web_search_enabled: boolean;
  web_search_backend: string; // "ddgs" | "brave-free" | "tavily" | "deepseek"
  brave_key_set: boolean;
  tavily_key_set: boolean;
  // write-only: only sent on PUT to store/clear the key.
  brave_search_api_key?: string;
  tavily_search_api_key?: string;
  // Separate egress proxy (http/https/socks5) for search endpoints; unrelated
  // to the traffic-recording MITM proxy. Empty means direct connection.
  web_search_proxy?: string;
  // Global egress proxy (http/https/socks5, optional user:pass) for target
  // traffic. Used as the MITM upstream when capture is enabled; otherwise
  // injected directly into Agent Bash/WebFetch. Empty means direct connection.
  global_proxy?: string;
  python_interpreter?: string; // Python interpreter path for custom script tools; empty means detect at runtime.
  workers?: number; // Concurrent worker agents (default 3); applies to subsequently started tasks.
  // Per-profile cap on simultaneous in-flight LLM requests; 0 = unlimited.
  // Each profile's provider gets its own semaphore, shared across its agents.
  llm_max_concurrent?: number;
  // Opt-in zero-egress policy for LLM HTTP only; defaults to false. An environment true cannot be disabled here.
  local_llm_only?: boolean;
  // CIDRs trusted in addition to loopback while local_llm_only is on; LAN/Docker hosts need an entry.
  local_llm_allowed_cidrs?: string[];
  // Maximum number of simultaneously running tasks. Disabled means unlimited;
  // excess new tasks queue and start automatically when a slot opens.
  task_concurrency_enabled?: boolean; // Default false.
  task_concurrency_limit?: number; // Default limit when enabled: 5.
  // LLM profile rotation (failover), off by default. When enabled, agents
  // without a pinned model switch profiles if the current one is unavailable.
  llm_pool_enabled?: boolean; // Default false.
  // Whether explicitly bound agents/tasks may also fall back to the rotation
  // chain. Default false means a binding is exclusive.
  llm_pool_bind_fallback?: boolean;
  // Constraint-injection scopes (all enabled by default): add task allow/deny
  // constraints to the corresponding Agent system prompts.
  constraints_inject_planner?: boolean;
  constraints_inject_worker?: boolean;
  // Experimental model-driven context compaction using noa (off by default).
  // When enabled, noa handles compaction for planner, worker, main-agent, and
  // chat runs instead of built-in compaction. Read once per run; affects runs
  // started afterward.
  noa_compaction?: boolean;
  // ---- Finding notifications (channels are separate resources at /api/notify/*;
  // only these three global settings are included here) ----
  notify_enabled?: boolean; // Global notification toggle, on by default; useful as an emergency stop during maintenance.
  notify_public_base_url?: string; // External base URL for finding-detail links; empty omits links.
  notify_digest_interval_min?: number; // Digest interval in minutes (default 30).
  // Render limits of IM messages; 0 = no truncation. The backend answers 400 outside the bounds.
  notify_summary_max_runes?: number; // summary characters per finding, 0-4000, default 120
  notify_assets_max_shown?: number; // asset names listed per finding, 0-50, default 3
}

// ---- Finding notifications ----

// Optional notification-channel filters; omitted fields do not filter.
// The backend does not validate these fields. Malformed configuration is treated
// as a match to avoid dropping notifications.
export interface NotificationFilter {
  min_severity?: string; // "" | low | medium | high | critical
  task_ids?: number[]; // Empty means unrestricted; otherwise must intersect the finding's task IDs.
  asset_ids?: number[]; // Empty means unrestricted; otherwise must intersect assets anchored to the finding.
  vulnclass_include?: string[]; // Empty includes all; otherwise the class must contain a case-insensitive keyword.
  vulnclass_exclude?: string[]; // Any matching keyword excludes the finding; exclusion takes precedence.
  on_status_change?: boolean; // Also receive finding-remediation status changes.
}

// One notification-channel instance. config fields depend on kind. Credentials
// are replaced on read with "__masked__" values; returning a mask unchanged means
// to keep the existing value.
export interface NotificationChannel {
  id: number;
  name: string;
  kind: string;
  enabled: boolean;
  mode: "realtime" | "digest";
  config: Record<string, unknown>;
  filter: NotificationFilter;
  rate_per_min: number;
  created_at: string;
  updated_at: string;
  // secret_keys are supplied by the backend for each channel type so the UI can
  // render password fields and "leave blank to keep" hints without hardcoding
  // channel-specific details.
  secret_keys: string[];
}

// Channel-type metadata returned by /api/notify/meta.
export interface NotificationKind {
  kind: string;
  default_rate_per_min: number;
  secret_keys: string[];
}

export interface NotificationMeta {
  kinds: NotificationKind[];
  enabled: boolean;
  public_base_url: string;
  digest_interval_min: string;
  defaults: { digest_interval_min: number };
  stats: {
    channels: number;
    channels_on: number;
    pending: number;
    failed: number;
    sent_today: number;
    backlog_age_ms: number;
  };
}

// One notification delivery record for history and retrying failures.
export interface NotificationDelivery {
  id: number;
  finding_id: string;
  event_kind: string; // finding_created | finding_status_changed
  channel_id: number;
  channel_name: string;
  channel_kind: string;
  state: "pending" | "sending" | "sent" | "failed" | "skipped";
  attempts: number;
  last_error: string;
  batch_id?: number;
  created_at: string;
  sent_at?: string;
  next_attempt_at: string;
  title: string;
  severity: string;
}

// ---- LLM config ----
export interface LLMProfile {
  id: string;
  name: string;
  format: "openai" | "anthropic" | "openai-responses" | "ollama";
  base_url?: string;
  proxy?: string;
  model: string;
  api_key_hint?: string;
  // True for native Ollama and verified local compatible endpoints; absent on older servers.
  api_key_optional?: boolean;
  rate_per_second: number;
  rate_per_minute: number;
  context_window_k?: number;
  // Thinking switch (thinking.type): "" = omit (default), "disabled" = off, "enabled" = on.
  thinking_type?: string;
  // Reasoning effort: "" = omit (default); otherwise low/medium/high/xhigh/max.
  reasoning_effort?: string;
  is_default: boolean;
  // Rotation priority; higher values are selected earlier. The active profile is always first.
  priority?: number;
  // true = exclude from failover (the profile can still be bound explicitly to an agent/task).
  pool_exclude?: boolean;
  // true (default) = streaming (SSE); false = non-streaming (stream:false, one-shot response).
  streaming?: boolean;
  // Cost ledger: EUR per 1M tokens (0/absent = unset).
  price_input_per_m?: number;
  price_output_per_m?: number;
  price_cache_read_per_m?: number;
  price_cache_write_per_m?: number;
  // Maximum output tokens per response. 0 omits the field and uses the server default.
  // Distinct from context_window_k, which is model capacity used locally for compaction thresholds.
  max_tokens?: number;
  // Request field used for the output limit; applies only to format="openai":
  // "" = max_tokens (default), or max_completion_tokens (required by OpenAI reasoning models).
  max_tokens_field?: string;
  // Custom session-header name. When non-empty, every request includes this
  // HTTP header with the current session/intent ID. Empty omits it. Useful for
  // gateways that use a session ID for prompt caching or sticky routing.
  session_header_key?: string;
  // Custom User-Agent: when non-empty, every outbound LLM request overrides its User-Agent header with this value. "" = do not override.
  user_agent?: string;
  // Per-profile retry overrides (connection, empty response, and same-provider
  // safe-window retries). Empty/all zero follows the global policy.
  retry?: LLMRetryOverride;
  // Ollama model residency sent as keep_alive (e.g. 30m); empty uses the backend default.
  keep_alive?: string;
  // Per-profile in-flight request cap; 0 inherits the global setting (Ollama: one per endpoint).
  llm_max_concurrent?: number;
}

// ---- LLM retry policy ----
// Two settings per retry layer; zero means unset:
//   attempts: 0 = default count, -1 = disable this retry layer, >0 = retry count
//   interval_ms: 0 = default exponential backoff, >0 = fixed interval in milliseconds
export interface LLMRetryRule {
  attempts: number;
  interval_ms: number;
}

// Three retry layers that can be overridden for an individual LLM profile
// (all are tied to the endpoint).
export interface LLMRetryOverride {
  connect: LLMRetryRule; // Connection retries for reset/timeout/429/5xx before the stream starts.
  empty: LLMRetryRule; // Empty-response retries after completion with no content (OpenAI format only).
  stream: LLMRetryRule; // Same-provider safe-window retries for disconnects before output is delivered.
}

export interface LLMTestResult {
  ok: boolean;
  error?: string;
  latency_ms?: number;
  model?: string;
  reply?: string;
  load_duration_ms?: number;
  tokens_per_second?: number;
  context_length?: number;
  context_verified?: boolean;
  capabilities?: string[];
  tools_supported?: boolean;
  tool_call_verified?: boolean;
  // /api/ps memory estimate for the selected runner; omitted when unknown. Not exact weights or GPU capacity.
  size_bytes?: number;
  size_vram_bytes?: number;
  gpu_offload_percent?: number;
  // Other models resident on the same Ollama server.
  other_loaded_models?: string[];
  // The explicitly configured judge uses a different model or context on this endpoint.
  judge_model_mismatch?: boolean;
}

// POST /api/llm/models model_details item (native Ollama only). error means /api/show failed,
// so capabilities are unknown rather than absent.
export interface LLMModelDetail {
  model?: string;
  name?: string;
  details?: { parameter_size?: string; quantization_level?: string; family?: string };
  capabilities?: string[];
  error?: string;
}

// Global policy: defaults for the three layers above plus two global-only layers:
//   breaker: profile-rotation circuit breaker (attempts = consecutive transient failures; interval_ms = cooldown)
//   intent: rerun an entire intent after a worker finishes with model_error
export interface LLMRetryPolicy extends LLMRetryOverride {
  breaker: LLMRetryRule;
  intent: LLMRetryRule;
}

// ---- LLM profile rotation (failover) ----
// Position and health of a profile in the rotation chain. State:
//   ok: healthy
//   degraded: consecutive failures, but below the circuit-breaker threshold
//   tripped: circuit is open and the profile is skipped during cooldown (cooldown_secs is remaining time)
export interface LLMPoolMember {
  profile_id: string;
  name: string;
  model: string;
  format: string;
  priority: number;
  active: boolean; // Whether this is the active profile (always first in the chain).
  excluded: boolean; // pool_exclude: excluded from rotation.
  state: "ok" | "degraded" | "tripped";
  fails: number;
  trips: number;
  cooldown_secs: number;
  last_error?: string;
  last_at?: string;
}

export interface LLMPoolStatus {
  enabled: boolean;
  bind_fallback: boolean;
  chain: LLMPoolMember[];
}

// ---- Agents ----
export interface Agent {
  id: string;
  key: string; // Built-in keys: goals/planner/mainagent/worker; custom key is user-defined.
  name: string;
  description?: string;
  role: string;
  builtin: boolean;
  enabled: boolean;
  llm_profile_id?: number | null; // Bound LLM profile; null/absent follows task/session/global configuration.
  max_turns?: number; // 0 = unlimited.
  run_seconds?: number; // Worker wall-clock limit per run in seconds; 0 = unlimited.
  web_search?: boolean; // Enable web search (gated by the global setting).
  interactive_shell?: boolean; // Enable interactive shell tools (persistent PTY sessions).
  // P3 post-trigger handling policy (custom agents only).
  trigger_run_mode?: "serial" | "parallel"; // Queue serially or run a concurrent session per trigger.
  trigger_merge_mode?: "by_task" | "all" | "none"; // Serial only: merge by task, merge all, or do not merge.
  trigger_max_parallel?: number; // Parallel only: per-agent concurrency limit; 0 = unlimited.
  // Binding counts (list endpoint only): visible MCP servers/Skills and bound tools.
  mcp_count?: number;
  skill_count?: number;
  tool_count?: number;
}

export interface PromptVar {
  name: string;
  description: string;
  example: string;
  source: "exploration" | "runtime" | "distilled";
}

export interface PromptVersion {
  version: number;
  ts: string;
  note: string;
  template_text: string;
}

export interface AgentDetail {
  agent: Agent;
  prompt: string;
  variables: PromptVar[];
  versions: PromptVersion[];
  visibility: { mcp: number[]; skill: string[] };
  // Candidate LLM profiles for the default-model selector; current binding is agent.llm_profile_id.
  llm_profiles?: { id: number; name: string; model: string; is_default: boolean }[];
  wrapup_prompt?: string; // Saved wrap-up prompt; empty uses the built-in default.
  wrapup_default?: string; // Built-in default wrap-up prompt (placeholder/reset value).
  wrapup_max_turns?: number; // Saved wrap-up turn limit; 0 uses the built-in default.
  wrapup_max_turns_default?: number; // Built-in default turn limit (used in the "0 = default N" hint).
  // Task-timeout wrap-up prompt (worker/planner only; shown when task_timeout_wrapup_supported=true).
  task_timeout_wrapup_supported?: boolean;
  task_timeout_wrapup_prompt?: string;
  task_timeout_wrapup_default?: string;
  task_timeout_wrapup_max_turns?: number;
  task_timeout_wrapup_max_turns_default?: number;
}

// ---- MCP ----
export interface MCPServer {
  id: number;
  name: string;
  transport: "stdio" | "http" | "sse";
  command?: string;
  args: string[];
  env: Record<string, string>;
  url?: string;
  enabled: boolean;
  insecure?: boolean; // http: skip TLS cert verification (self-signed servers)
  tools?: string[]; // mcp_tools_cache (names only, for the count)
}

export interface MCPTool {
  name: string;
  description: string;
}

// ---- Skills ----
// Fields align with the agentskills.io open specification.
// description covers both "what the skill does" and "when to use it".
export interface SkillItem {
  name: string; // unique key = directory name
  description?: string; // required per spec; covers what + when to use
  license?: string; // optional: SPDX identifier or free text
  compatibility?: string; // optional: environment requirements
  mcps?: string[]; // MCP server names this skill unlocks on load
  files: string[]; // files in the skill directory
  // Call statistics from the skill_usage ledger. An unused Skill has calls=0 and no last_used value.
  calls: number;
  tasks: number; // Number of tasks that loaded it (chat sessions are excluded).
  usage_agents: string[]; // Agent keys that loaded it.
  last_used?: string;
}

// One Skill() invocation in the recent-call list for a Skill.
export interface SkillCall {
  ts: string;
  agent_key: string;
  task_id: number; // 0 = non-task context (chat session).
  session_id: string;
  args_len: number;
}

// A requested but missing Skill — a capability gap ("wanted but unavailable").
export interface MissingSkill {
  skill: string;
  calls: number;
  agents: string[];
  last_used?: string;
}

// ---- Tools (built-in tool catalog) ----
// key + handler live in Go; only these fields are page-editable. system tools lock
// the key and the parameter *structure* (name/type/required) — the per-param
// description/default and the agent binding are what move.
export interface Tool {
  key: string;
  system: boolean;
  description: string;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  schema: Record<string, any>; // full JSON-Schema (object with properties)
  agents: string[]; // bound agent keys
  enabled: boolean;
  kind?: "builtin" | "shell" | "command" | "script" | "http"; // Custom tool type.
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  exec?: Record<string, any>; // Custom tool execution specification (kind!=builtin).
  deferred?: boolean; // Schema deferred through SearchExtraTools/ExecuteExtraTool.
  calls?: number; // persistent runtime invocation count (older APIs may omit it)
}

// ---- Stats ----
export interface Stats {
  assets: number;
  engine_mode: EngineMode;
  llm_configured: boolean;
  roe_enabled: boolean;
  findings_confirmed: number;
  active_task?: Partial<Task>;
}

// ---- Intercept Rules ----
export type InterceptAction = "allow" | "deny" | "ask";
export type InterceptMatchTarget = "tool_name" | "tool_input";
export type InterceptMatchType = "string" | "regex" | "argv";

export interface InterceptRule {
  id: number;
  name: string;
  enabled: boolean;
  priority: number;
  match_target: InterceptMatchTarget;
  match_type: InterceptMatchType;
  pattern: string;
  action: InterceptAction;
  message: string;
  timeout_enabled: boolean;
  timeout_seconds: number;
  timeout_action: "deny" | "allow";
  created_at: string;
  updated_at: string;
}

// ---- Asset intercept rules (global blocklist) ----
export type AssetInterceptKind =
  | "exact_domain"
  | "exact_ip"
  | "exact_url"
  | "fuzzy_domain"
  | "fuzzy_ip"
  | "fuzzy_url"
  | "cidr";

// action applies only to task-level rules: block denies testing; allow is an allowlist.
export type AssetInterceptAction = "block" | "allow";

// Input for task-level asset block/allow rules, used during task creation and editing.
export interface AssetInterceptRuleInput {
  action: AssetInterceptAction;
  kind: AssetInterceptKind;
  pattern: string;
  note: string;
  enabled: boolean;
}

// Task credentials (#3): per-task test accounts. An empty password on a user-declared
// entry means "agent generates": the agent registers that account and records it back.
export type TaskCredentialInput = {
  domain: string;
  username: string;
  password: string;
  note?: string;
};

export type TaskCredential = TaskCredentialInput & {
  id: number;
  task_id: number;
  source: "user" | "agent";
  note: string;
  created_at: string;
  updated_at: string;
};

export interface AssetInterceptRule {
  id: number;
  enabled: boolean;
  action?: AssetInterceptAction; // Omitted on global rules (always block); task-level rules distinguish block/allow.
  kind: AssetInterceptKind;
  pattern: string;
  note: string;
  builtin: boolean;
  created_at: string;
  updated_at: string;
}

export interface InterceptPending {
  decision_source?: "rule" | "model" | "unknown" | "";
  // Actor that settled the request, exactly as stored: "" while pending and on
  // rows decided before the column existed (shown as "Legacy").
  decided_by?: "human" | "rule" | "model" | "system" | "";
  id: number;
  rule_id?: number;
  conversation_id?: number;
  task_id?: string;
  agent_name: string;
  tool_name: string;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  tool_input: Record<string, any>;
  status: "pending" | "allowed" | "denied" | "timeout";
  reason: string; // rule message or model verdict reason (model verdicts carry a [model] prefix)
  decided_at?: string;
  created_at: string;
}

// JudgeConfig: global fallback approval configuration, used only when no intercept rule matches.
export interface JudgeConfig {
  enabled: boolean;
  mode?: "closed" | "freeform"; // closed (default): fixed questions, code decides; freeform: the prompt decides
  profile_id: number; // 0 follows the active/default profile.
  prompt: string; // Decision prompt; GET returns the built-in template when unset.
  timeout_seconds: number; // Model-call timeout.
  fail_action: "allow" | "ask" | "deny"; // Fallback when the model errors, times out, or returns an unparseable response.
  ask_timeout_seconds: number; // Approval wait timeout after the model returns ask.
  ask_timeout_action: "allow" | "deny"; // Default action when approval times out.
}

// JudgeUsage: cumulative token usage for fallback approval plus daily totals for recent days.
export interface JudgeDayUsage {
  date: string; // YYYY-MM-DD (UTC)
  calls: number;
  input_tokens: number;
  output_tokens: number;
}
export interface JudgeUsage {
  calls: number;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
  daily: JudgeDayUsage[];
}

export interface InterceptApprovalFilter {
  status?: InterceptPending["status"];
  decision_source?: "rule" | "model" | "unknown";
  decided_by?: "human" | "rule" | "model" | "system";
}

// InterceptApprovalRow enriches InterceptPending with conversation/task and rule context.
export interface InterceptApprovalRow extends InterceptPending {
  conv_title: string; // "" if no linked conversation
  conv_agent_key: string; // "" if no linked conversation
  rule_name: string; // "" if rule was deleted
}

// ── Asset sync (ScopeSentry data source) ───────────────────────────────────────
export interface SSProject {
  id: string; // MongoDB ObjectID — used as filter.project
  name: string;
  logo?: string;
  AssetCount?: number;
  tag?: string;
}

export interface SSTask {
  id: string;
  name: string; // used as filter.task
  status?: number;
  progress?: number;
  creatTime?: string;
  endTime?: string;
}

// ConvTokenSummary — one conversation's token total (+ profile/date) for merging
// chat usage into the dashboard token stats. GET /api/tokens/conversations.
export interface ConvTokenSummary {
  llm_profile_id: number | null;
  created_at: string;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}

// ---- Command recording (Bash execution history) ----
export interface CommandRecord {
  id: number;
  exploration_id: number;
  worker: string;
  tool: string;
  command: string; // raw tool input (JSON)
  output: string;
  is_error: boolean;
  created_at: string;
}

// Invocation statistics for one tool (/commands/stats); errors counts failed calls.
export interface ToolStat {
  tool: string;
  total: number;
  errors: number;
}

// ---- LLM recording ----
export interface LLMRecordItem {
  id: number;
  ts: string;
  model: string;
  profile_name: string;
  session_id: string;
  task_id: string;
  worker: string;
  latency_ms: number;
  input_tokens: number;
  output_tokens: number;
  cache_read: number;
  cache_write: number;
  status: string;
  error?: string;
}

export interface LLMRecordDetail extends LLMRecordItem {
  request_body: string;
  response_body: string;
  // Raw HTTP exchanged with the provider: the full request body from buildBody()
  // (including tool schemas) and raw SSE response frames. request_body/response_body
  // above are normalized views that omit tool schemas and tool_use blocks. Empty on
  // older records.
  raw_request?: string;
  raw_response?: string;
}

// One distinct task with its LLM-record count (task picker on the records page).
export interface LLMTask {
  task_id: string;
  count: number;
}

// The exact JSON sent to the review model, retained for all model verdicts.
export interface InterceptReviewInput {
  version: number;
  background?: {
    // worker_summary is retained only for immutable v2/v3 snapshots.
    source: "user_message" | "worker_summary";
    text: string;
    truncated?: boolean;
  };
  // Version 1 snapshots are immutable and remain readable in historical audits.
  task?: {
    task_id: number;
    description: string;
    goal: string;
    constraints: { id: number; kind: string; text: string; origin: string; created_at: number }[];
    truncated?: boolean;
  };
  working_directory?: string;
  worker_intent?: string;
  turn_input?: string;
  background_truncated?: boolean;
  // Legacy v1/v2 snapshots only; v3 never sends execution history.
  history?: {
    tool_use_id: string;
    tool: string;
    arguments_preview: string;
    result: string;
    status: "succeeded" | "failed";
    truncated?: boolean;
  }[];
  history_truncated?: boolean;
  correlation?: "exact" | "ambiguous" | "unavailable";
  tool_name: string;
  arguments: Record<string, unknown>;
}

// Immutable review snapshot plus separately recorded execution outcome.
export interface InterceptAudit {
  model_input?: InterceptReviewInput;
  model_input_digest?: string;
  run_id?: string;
  tool_use_id?: string;
  correlation: "exact" | "ambiguous" | "unavailable";
  input_digest: string;
  user_message: string;
  user_truncated?: boolean;
  context:
    | { kind: string; tool?: string; tool_use_id?: string; text: string; is_error?: boolean; truncated?: boolean }[]
    | null;
  context_truncated?: boolean;
  captured_at: string;
  model_fallback?: boolean;
  initial_action: "allow" | "ask" | "deny";
  initial_reason: string;
  effective_action?: "allow" | "deny";
  decision_reason?: string;
  rule_name?: string;
  config_digest?: string;
  profile_id?: number;
  judge_answers?: { id: string; answer: "yes" | "no" | "unknown"; evidence: string }[];
  execution_status: "not_started" | "not_executed" | "awaiting_result" | "succeeded" | "failed" | "unknown";
  output?: string;
  output_truncated?: boolean;
  execution_ended_at?: string;
}
export interface InterceptDetail extends InterceptApprovalRow {
  audit: InterceptAudit | null;
  always_allow_prefix?: string; // pending Bash request: the argv prefix "always allow" would allow
}

export type TrafficEvidenceRole = "baseline" | "proof" | "verification" | "supporting";
export interface TrafficEvidenceRef {
  traffic_id: string;
  role?: TrafficEvidenceRole;
  note?: string;
}
export interface TrafficEvidenceSnapshot {
  id: string;
  source_traffic_id: string;
  captured_at: number;
  url: string;
  method: string;
  status: number;
  content_type: string;
  req_head?: string;
  resp_head?: string;
  req_hash: string;
  resp_hash: string;
  req_len: number;
  resp_len: number;
}
export interface FindingTrafficBinding {
  id: string;
  finding_id: string;
  snapshot_id: string;
  role: TrafficEvidenceRole;
  note: string;
  position: number;
  created_at: string;
  snapshot: TrafficEvidenceSnapshot;
}
export interface FindingTraffic {
  finding_id: string;
  version: number;
  report_version: number;
  bindings: FindingTrafficBinding[];
}
export interface EvidenceBodyPreview {
  content: string;
  offset: number;
  total: number;
  next_offset: number;
  truncated: boolean;
  binary: boolean;
}
export interface FindingTrafficDetail {
  binding: FindingTrafficBinding;
  request: EvidenceBodyPreview;
  response: EvidenceBodyPreview;
}

// Original execution selected from an approval, never submitted to the reviewer.
export interface InterceptExecution {
  conversation_id: number | null;
  task_id: string | null;
  session: string;
  seq: number;
  items: Activity[];
}

// New chat control identifiers/revisions are decimal strings, including zero.
export type ChatSessionRef = { conversation_id: string; task_id: string; exploration_id: string; main_seg: number };
export type ChatPrompt = { text: string; attachments: ChatAttachment[] };
export type ChatAdmission = {
  id: string;
  client_request_id: string;
  kind: "turn" | "steer";
  target_run_id?: string;
  status: "queued" | "claimed" | "delivered" | "completed" | "failed" | "cancelled" | "undelivered" | "unknown";
  session: ChatSessionRef;
  prompt: ChatPrompt;
  revision: string;
  ordinal: string;
};
export type ChatRun = {
  id: string;
  input_id: string;
  turn_id: string;
  supersedes_run_id?: string;
  transcript_id: string;
  start_record_uuid: string;
  end_record_uuid?: string;
  status: string;
  session: ChatSessionRef;
  history_revision: string;
  prompt: ChatPrompt;
};
export type ChatControlState = {
  context_changing?: boolean;
  billed_usage?: {
    input_tokens: number;
    output_tokens: number;
    cache_read_tokens: number;
    cache_write_tokens: number;
    turns: number;
  };
  latest_turn_id?: string;
  latest_run_id?: string;
  latest_run_status?: string;
  parent?: ChatSessionRef;
  parent_turn_id?: string;
  parent_available?: boolean;
  session: ChatSessionRef;
  revision: string;
  history_revision: string;
  paused: boolean;
  active: ChatRun | null;
  inputs: ChatAdmission[];
  capabilities: Record<string, boolean>;
};
export type ChatContextView = {
  measured_input?: number;
  reserve_estimated?: boolean;
  before_tokens?: number;
  after_tokens?: number;
  run_id?: string;
  history_revision: string;
  sequence: string;
  profile_id: string;
  model: string;
  compactor: string;
  source: string;
  summary: string;
  updated_at: string;
  window: number;
  used: number;
  output_reserve: number;
  headroom: number;
  compression_count: number;
  estimated: boolean;
  categories: { name: string; tokens: number; estimated: boolean }[];
};
export type ChatCompactOptions = { focus: string; keep_recent: number };

export type ChatHistoryChange = {
  client_request_id: string;
  kind: "retry" | "edit" | "branch";
  turn_id?: string;
  title?: string;
  expected_revision: string;
  replacement?: ChatPrompt;
};
export type ChatHistoryResult = { session: ChatSessionRef; history_revision: string; run_id?: string };
export type ChatAttempt = { run_id: string; status: string; active: boolean; created_at: string };
