package server

import "os"

// secretEnv lists the credentials read from the environment only at startup:
// DRACOS_PG_DSN and DRACOS_SECRET_KEY by NewManager, the LLM keys and proxy by
// agent.FromEnv inside New. The historical DRACOS_* and SCOPEWEAVER_* spellings
// are scrubbed too so a legacy deployment does not leak them to child processes.
var secretEnv = []string{
	"DRACOS_PG_DSN",
	"DRACOS_SECRET_KEY",
	"DRACOS_LLM_PROXY",
	"DRACOS_LLM_API_KEY",
	"DRACOS_ADMIN_PASSWORD",
	"DRACOS_PG_DSN",
	"DRACOS_SECRET_KEY",
	"DRACOS_LLM_PROXY",
	"DRACOS_LLM_API_KEY",
	"DRACOS_ADMIN_PASSWORD",
	"SCOPEWEAVER_PG_DSN",
	"SCOPEWEAVER_SECRET_KEY",
	"SCOPEWEAVER_LLM_PROXY",
	"SCOPEWEAVER_LLM_API_KEY",
	"SCOPEWEAVER_ADMIN_PASSWORD",
	"ANTHROPIC_API_KEY",
	"OPENAI_API_KEY",
	"OPENCODE_API_KEY",
}

// ScrubSecretEnv removes secretEnv from the process environment once startup has
// read it. Child processes (agent shells, custom tools, MCP stdio servers) copy
// os.Environ() when they are spawned, so they no longer inherit these values.
//
// It runs inside New, after both readers and before the MCP discovery goroutine
// and the task resume loop: both can spawn children, and resuming a task starts
// workers that run shells. Scrubbing in main after New returned left that window
// open.
func ScrubSecretEnv() {
	for _, k := range secretEnv {
		_ = os.Unsetenv(k)
	}
}

// Option configures New. Options keep the test call sites unchanged: only the
// binary opts into scrubbing, because tests create several servers in one
// process and still need DRACOS_PG_DSN on later calls.
type Option func(*Server)

// WithSecretScrub makes New drop the startup secrets after reading them, before
// the MCP discovery goroutine and the task resume loop can spawn children.
func WithSecretScrub() Option { return func(s *Server) { s.scrubSecrets = true } }
