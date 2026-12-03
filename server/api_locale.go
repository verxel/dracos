package server

import (
	"net/http"
	"regexp"
	"strings"
)

// apiErrorTranslations maps historical Chinese API error messages to English.
var apiErrorTranslations = map[string]string{
	"LLM profile is currently being modified by a task or session; please try again": "LLM profile is currently being modified by a task or session; please try again",
	"MCP does not exist": "MCP does not exist",
	"Worker has been deleted": "Worker has been deleted",
	"Agent does not exist": "Agent does not exist",
	"agent_key cannot be empty": "agent_key cannot be empty",
	"ask_timeout_action must be allow or deny": "ask_timeout_action must be allow or deny",
	"Asset store is not enabled": "Asset store is not enabled",
	"binding_ids is required": "binding_ids is required",
	"company not found": "Company not found",
	"database unavailable": "Database unavailable",
	"decision must be allowed or denied": "decision must be allowed or denied",
	"dimension must be project or task": "dimension must be project or task",
	"fail_action must be allow, ask, or deny": "fail_action must be allow, ask, or deny",
	"finding not found": "Finding not found",
	"HTTP tool must provide parameter JSON Schema (cannot be empty)": "HTTP tool must provide parameter JSON Schema (cannot be empty)",
	"invalid id": "Invalid ID",
	"Key must start with a lowercase letter and contain only lowercase letters, digits, and underscores": "Key must start with a lowercase letter and contain only lowercase letters, digits, and underscores",
	"kind must be allow or deny": "kind must be allow or deny",
	"kind must be command, script, http, or shell": "kind must be command, script, http, or shell",
	"Invalid llm_profile_id format": "Invalid llm_profile_id format",
	"name required": "Name is required",
	"scope must be task, session, or staging": "scope must be task, session, or staging",
	"Shell-type tool is a bash environment declaration with no executable content": "Shell-type tool is a bash environment declaration with no executable content",
	"targets cannot be empty": "targets cannot be empty",
	"task_ids cannot be empty": "task_ids cannot be empty",
	"Invalid or expired token": "Invalid or expired token",
	"Failed to generate token": "Failed to generate token",
	"version and a valid request body are required": "version and a valid request body are required",
	"A maximum of 100 tasks can be processed at once": "A maximum of 100 tasks can be processed at once",
	"Not a directory": "Not a directory",
	"Cannot delete workspace root directory": "Cannot delete workspace root directory",
	"Main Agent is processing the previous message; please wait": "Main Agent is processing the previous message; please wait",
	"Invalid task ID": "Invalid task ID",
	"Task category does not exist or is invalid": "Task category does not exist or is invalid",
	"Task is archived or being deleted": "Task is archived or being deleted",
	"Task is being deleted; cannot modify goals": "Task is being deleted; cannot modify goals",
	"Task is being deleted; cannot modify constraints": "Task is being deleted; cannot modify constraints",
	"Task is being deleted; cannot delete goals": "Task is being deleted; cannot delete goals",
	"Task is being deleted; cannot delete constraints": "Task is being deleted; cannot delete constraints",
	"Task is being deleted; cannot add goals": "Task is being deleted; cannot add goals",
	"Task is being deleted; cannot add constraints": "Task is being deleted; cannot add constraints",
	"Task is being deleted; cannot send new messages": "Task is being deleted; cannot send new messages",
	"Task is being deleted; cannot control intents": "Task is being deleted; cannot control intents",
	"Task is being deleted; cannot create new sessions": "Task is being deleted; cannot create new sessions",
	"Task is being deleted; cannot rerun intents": "Task is being deleted; cannot rerun intents",
	"Task is being archived or deleted": "Task is being archived or deleted",
	"Company name already exists": "Company name already exists",
	"Associated task ID is invalid or duplicated": "Associated task ID is invalid or duplicated",
	"Associated company does not exist or is invalid": "Associated company does not exist or is invalid",
	"Built-in agent name and description cannot be modified": "Built-in agent name and description cannot be modified",
	"Built-in agent cannot be deleted": "Built-in agent cannot be deleted",
	"SKILL.md not found in the archive": "SKILL.md not found in the archive",
	"Archive contains too many files": "Archive contains too many files",
	"Extracted archive size is too large": "Extracted archive size is too large",
	"Only custom tools can be edited": "Only custom tools can be edited",
	"The same request ID cannot be used for different questions": "The same request ID cannot be used for different questions",
	"Name cannot be empty": "Name cannot be empty",
	"Backlink URL must start with http:// or https://": "Backlink URL must start with http:// or https://",
	"Retest note must be at most 4000 characters": "Retest note must be at most 4000 characters",
	"Approval record has been deleted or does not exist": "Approval record has been deleted or does not exist",
	"Password is required": "Password is required",
	"Failed to hash password": "Failed to hash password",
	"Password is already set": "Password is already set",
	"Password not initialized; please set a password first": "Password not initialized; please set a password first",
	"No context snapshot available yet; please run the Main Agent first": "No context snapshot available yet; please run the Main Agent first",
	"An update is already in progress": "An update is already in progress",
	"Invalid reference ID; please select it again": "Invalid reference ID; please select it again",
	"Referenced content is too large; reduce the number of records and try again": "Referenced content is too large; reduce the number of records and try again",
	"Reference data is temporarily unavailable": "Reference data is temporarily unavailable",
	"Invalid reference type or search keyword exceeds 200 characters": "Invalid reference type or search keyword exceeds 200 characters",
	"Invalid archive ID": "Invalid archive ID",
	"Archive does not exist": "Archive does not exist",
	"Incorrect current password": "Incorrect current password",
	"The currently active LLM profile cannot be deleted; please activate another profile first": "The currently active LLM profile cannot be deleted; please activate another profile first",
	"Invalid delivery ID": "Invalid delivery ID",
	"Specified LLM profile does not exist or is invalid": "Specified LLM profile does not exist or is invalid",
	"Specified LLM profile does not exist or has no API Key set": "Specified LLM profile does not exist or has no API Key set",
	"Invalid notification mode; options: realtime / digest": "Invalid notification mode; options: realtime / digest",
	"Database temporarily unavailable": "Database temporarily unavailable",
	"File not found": "File not found",
	"New password is required": "New password is required",
	"Side question service is unavailable": "Side question service is unavailable",
	"Side question requests have reached concurrency limit; please try again later": "Side question requests have reached concurrency limit; please try again later",
	"Invalid request body": "Invalid request body",
	"Target is a directory; cannot read as a file": "Target is a directory; cannot read as a file",
	"Update is in progress; cannot rollback": "Update is in progress; cannot rollback",
	"Service is shutting down": "Service is shutting down",
	"Unauthorized": "Unauthorized",
	"Python not detected (neither python3 nor python found in PATH)": "Python not detected (neither python3 nor python found in PATH)",
	"Title cannot be empty": "Title cannot be empty",
	"A message can reference at most 10 records": "A message can reference at most 10 records",
	"Digest period must be between 1 and 1440 minutes": "Digest period must be between 1 and 1440 minutes",
	"Message cannot be empty": "Message cannot be empty",
	"Invalid channel ID": "Invalid channel ID",
	"Channel name cannot be empty": "Channel name cannot be empty",
	"Retester Agent does not exist or is not enabled; please configure retester in Agent management": "Retester Agent does not exist or is not enabled; please configure retester in Agent management",
	"Incorrect username or password": "Incorrect username or password",
	"Target does not exist": "Target does not exist",
	"Goal content cannot be empty": "Goal content cannot be empty",
	"Failed to read goal after writing": "Failed to read goal after writing",
	"Target is a directory": "Target is a directory",
	"Failed to read goal after update": "Failed to read goal after update",
	"Target directory not found": "Target directory not found",
	"Timeout waiting for LLM profile references to be released; please try again": "Timeout waiting for LLM profile references to be released; please try again",
	"Management backend datasource (PostgreSQL) is not connected": "Management backend datasource (PostgreSQL) is not connected",
	"Constraint content cannot be empty": "Constraint content cannot be empty",
	"Inherited finding is read-only; please edit it in the source task": "Inherited finding is read-only; please edit it in the source task",
	"Missing uploaded file (form field file)": "Missing uploaded file (form field file)",
	"Missing uploaded file (form field file) or size limit exceeded": "Missing uploaded file (form field file) or size limit exceeded",
	"Channel name is required": "Channel name is required",
	"At least title or pinned must be provided": "At least title or pinned must be provided",
	"SKILL.md missing after extraction": "SKILL.md missing after extraction",
	"Triggers only support custom agents": "Triggers only support custom agents",
	"This agent has no built-in default prompt and cannot be restored": "This agent has no built-in default prompt and cannot be restored",
	"Key already exists": "Key already exists",
	"Key already exists (built-in or custom tool)": "Key already exists (built-in or custom tool)",
	"This session is processing the previous message; please wait": "This session is processing the previous message; please wait",
	"This intent is not in a runnable state (only blocked/exhausted/stopped can be rerun)": "This intent is not in a runnable state (only blocked/exhausted/stopped can be rerun)",
	"Invalid request format": "Invalid request format",
	"Request body is too large": "Request body is too large",
	"Please select traffic": "Please select traffic",
	"Path not found": "Path not found",
	"Notification channel does not exist": "Notification channel does not exist",
	"Question must be 1-4000 characters and include a valid request ID": "Question must be 1-4000 characters and include a valid request ID",
	"Rate limit cannot be negative": "Rate limit cannot be negative",
	"asset_id is required": "asset_id is required",
	"Invalid ID": "Invalid ID",
	"Invalid Skill name": "Invalid Skill name",
	"Invalid path": "Invalid path",
}

type patternRule struct {
	re *regexp.Regexp
	en string
}

var dynamicPatterns = []patternRule{
	{regexp.MustCompile(`^agent_key must be at most (\d+) characters$`), "agent_key must be at most $1 characters"},
	{regexp.MustCompile(`^Title must be at most (\d+) characters$`), "Title must be at most $1 characters"},
	{regexp.MustCompile(`^Invalid channel type, available: (.*)$`), "Invalid channel type, available: $1"},
	{regexp.MustCompile(`^Channel type (.+) is not registered$`), "Channel type $1 is not registered"},
	{regexp.MustCompile(`^At most (\d+) associated tasks can be selected$`), "At most $1 associated tasks can be selected"},
	{regexp.MustCompile(`^Associated task #(\d+) does not exist$`), "Associated task #$1 does not exist"},
	{regexp.MustCompile(`^Invalid associated companies: select at most (\d+) valid companies$`), "Invalid associated companies: select at most $1 valid companies"},
	{regexp.MustCompile(`^Number of task_ids must be 1-(\d+)$`), "Number of task_ids must be 1-$1"},
	{regexp.MustCompile(`^Current version (.+) is not an official release, one-click update disabled$`), "Current version $1 is not an official release, one-click update disabled"},
	{regexp.MustCompile(`^Already up to date: (.+)$`), "Already up to date: $1"},
	{regexp.MustCompile(`^Skill already exists: (.+)\(confirm to overwrite and try again\)$`), "Skill already exists: $1 (confirm to overwrite and try again)"},
	{regexp.MustCompile(`^Archive contains invalid path (.+): (.*)$`), "Archive contains invalid path $1: $2"},
	{regexp.MustCompile(`^Invalid Skill name \(from SKILL\.md name field\): (.+) \(<=64 chars, starts with a letter, only lowercase letters/numbers/hyphens or non-ASCII letters, no spaces, dots or path separators\)$`), "Invalid Skill name (from SKILL.md name field): $1 (<=64 chars, starts with a letter, only lowercase letters/numbers/hyphens or non-ASCII letters, no spaces, dots or path separators)"},
}

type prefixRule struct {
	prefix string
	en     string
}

var prefixRules = []prefixRule{
	{"Unknown tool type: ", "Unknown tool type: "},
	{"Request body is not valid JSON: ", "Request body is not valid JSON: "},
	{"Task-level interception rule invalid: ", "Task-level interception rule invalid: "},
	{"Tool does not exist: ", "Tool does not exist: "},
	{"Not a built-in tool or does not exist: ", "Not a built-in tool or does not exist: "},
	{"Tool discovery failed: ", "Tool discovery failed: "},
	{"Failed to read SKILL.md: ", "Failed to read SKILL.md: "},
	{"File too large: ", "File too large: "},
	{"Installation failed: ", "Installation failed: "},
	{"list_projects_data failed: ", "list_projects_data failed: "},
	{"Failed to parse project list: ", "Failed to parse project list: "},
	{"list_tasks failed: ", "list_tasks failed: "},
	{"Failed to parse task list: ", "Failed to parse task list: "},
	{"Failed to create: ", "Failed to create: "},
	{"Failed to update: ", "Failed to update: "},
	{"Failed to delete: ", "Failed to delete: "},
	{"Failed to read: ", "Failed to read: "},
	{"Failed to save: ", "Failed to save: "},
}

// toEnglishError translates any legacy Chinese error message to English.
func toEnglishError(msg string) string {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return ""
	}
	if en, ok := apiErrorTranslations[msg]; ok {
		return en
	}
	for _, rule := range dynamicPatterns {
		if rule.re.MatchString(msg) {
			return rule.re.ReplaceAllString(msg, rule.en)
		}
	}
	for _, rule := range prefixRules {
		if strings.HasPrefix(msg, rule.prefix) {
			rest := strings.TrimPrefix(msg, rule.prefix)
			return rule.en + rest
		}
	}
	return msg
}

func localizedErr(w http.ResponseWriter, r *http.Request, code int, msg string) {
	writeErr(w, code, msg)
}
