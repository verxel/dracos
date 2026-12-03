// Package env resolves DRACOS environment variables with backward
// compatibility for the historical ScopeWeaver names.
//
// New deployments should use the DRACOS_* names. Existing deployments that
// still export SCOPEWEAVER_* names keep working: every
// lookup prefers DRACOS_<suffix>, then falls back through the legacy prefixes.
package env

import "os"

// legacyPrefixes are checked in order after the current DRACOS_ prefix.
var legacyPrefixes = []string{"SCOPEWEAVER_"}

// Get returns the value of DRACOS_<suffix>, falling back to the legacy
// SCOPEWEAVER_<suffix> name. It returns "" when none is set.
func Get(suffix string) string {
	v, _ := Lookup(suffix)
	return v
}

// Lookup is Get with an explicit presence flag. An explicitly set empty value
// still counts as present, so a caller can disable a feature by exporting the
// variable as an empty string.
func Lookup(suffix string) (string, bool) {
	if v, ok := os.LookupEnv("DRACOS_" + suffix); ok {
		return v, true
	}
	for _, prefix := range legacyPrefixes {
		if v, ok := os.LookupEnv(prefix + suffix); ok {
			return v, true
		}
	}
	return "", false
}

// LookupScopeWeaverFirst preserves the historical precedence used by the
// early ScopeWeaver-compatible LLM settings: DRACOS_ always wins, followed by
// SCOPEWEAVER_.
func LookupScopeWeaverFirst(suffix string) (string, bool) {
	if v, ok := os.LookupEnv("DRACOS_" + suffix); ok {
		return v, true
	}
	if v, ok := os.LookupEnv("SCOPEWEAVER_" + suffix); ok {
		return v, true
	}
	return "", false
}

// Name returns the current canonical name for a suffix. It is used for log and
// error messages so operators are pointed at DRACOS_* even when a legacy name
// supplied the value.
func Name(suffix string) string {
	return "DRACOS_" + suffix
}
