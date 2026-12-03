package agent

import (
	"log"
	"path/filepath"

	"github.com/verxel/dracos/norma/agentcore"
	"github.com/verxel/dracos/norma/noaadapter"
)

// noaWarn returns a diagnostics sink tagging non-fatal noa messages with the
// session, routed through the package logger (agents have no per-instance one).
func noaWarn(session string) func(string) {
	return func(msg string) { log.Printf("[noa] %s: %s", session, msg) }
}

// noa is the "model-driven context compression" mechanism introduced in norma v0.4.0; as a platform experiment, the user toggles it in
// system settings. It is mutually exclusive with built-in compaction: noaadapter.Enable is the only entry point; enabling it attaches at once
// a context takeover handler (Compactor), the Compress tool, and three persistent prompt sections; not calling Enable means off
// (built-in compaction works as usual). The switch is resolved by the noaEnabledFn injected into each agent and read
// once per run, so toggling only affects runs started afterwards; no agent rebuild is needed.

// enableNoa wires noa into opts when the resolver reports it enabled. archiveRoot is the persistent base directory for compressed originals
// (taken from the global workDir; all agents land under <workDir>/noa, not scattered across task/intent directories), sessionID
// names the archive subdirectory beneath it (globally unique, so no collisions within the same base directory).
//
// noa is experimental: a wiring failure must not interrupt real tasks. On error, report via onWarn and fall back to built-in compaction.
// On success, clear opts.Compaction to avoid an agentcore warning about "two context managers set at once".
func enableNoa(opts *agentcore.Options, enabled func() bool, archiveRoot, sessionID string, onWarn func(string)) *noaadapter.Session {
	if enabled == nil || !enabled() {
		return nil
	}
	if _, local := opts.Compactor.(*localCompactor); local {
		if onWarn != nil {
			onWarn("Native Ollama contexts up to 64K retain the 72% compaction policy; experimental noa is skipped")
		}
		return nil
	}
	if opts.OnWarn == nil {
		opts.OnWarn = onWarn
	}
	// Keep the profile's resolved context window when replacing its compactor
	// (250K and 1M profiles): MaxTokens limits output separately, and an absent
	// window keeps the SDK fallback.
	window := 0
	if opts.Compaction != nil && opts.Compaction.ContextWindow > 0 {
		window = opts.Compaction.ContextWindow
	}
	session, err := noaadapter.EnableWithSession(opts, noaadapter.Options{
		ArchiveBaseDir:    filepath.Join(archiveRoot, "noa"),
		SessionID:         sessionID,
		OnWarn:            onWarn,
		ModelContextLimit: window,
	})
	if err != nil {
		if onWarn != nil {
			onWarn("Could not enable noa compaction; falling back to built-in compaction: " + err.Error())
		}
		return nil
	}
	// Compactor supersedes Compaction; explicitly clear the latter to avoid repeated warnings.
	opts.Compaction = nil
	return session
}
