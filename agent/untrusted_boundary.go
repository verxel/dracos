package agent

import (
	"strings"

	"github.com/verxel/dracos/env"
)

// untrustedBoundaryEnabled reports whether Norma's untrusted-output boundary
// (agentcore.Options.UntrustedOutputBoundary: tool results framed between
// nonce-tagged markers) is on. It is on by default: unset, empty or any other
// value keeps it on; only DRACOS_UNTRUSTED_BOUNDARY set to "0", "false", "off"
// or "no" (case- and space-insensitive) turns it off. The legacy
// DRACOS_UNTRUSTED_BOUNDARY name is still accepted.
func untrustedBoundaryEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(env.Get("UNTRUSTED_BOUNDARY"))) {
	case "0", "false", "off", "no":
		return false
	}
	return true
}
