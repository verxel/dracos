package env

import (
	"os"
	"testing"
)

func TestLookupPrefersDRACOSOverLegacyNames(t *testing.T) {
	t.Setenv("DRACOS_TEST_VALUE", "current")
	t.Setenv("SCOPEWEAVER_TEST_VALUE", "legacy")
	t.Setenv("SCOPEWEAVER_TEST_VALUE", "older")

	if got, ok := Lookup("TEST_VALUE"); !ok || got != "current" {
		t.Fatalf("Lookup() = (%q, %v), want (current, true)", got, ok)
	}
}

func TestLookupHonorsExplicitEmptyDRACOSValue(t *testing.T) {
	t.Setenv("DRACOS_TEST_EMPTY", "")
	t.Setenv("SCOPEWEAVER_TEST_EMPTY", "legacy")

	if got, ok := Lookup("TEST_EMPTY"); !ok || got != "" {
		t.Fatalf("Lookup() = (%q, %v), want explicit empty and present", got, ok)
	}
}

func TestLookupFallsBackToLegacyPrefixes(t *testing.T) {
	t.Setenv("DRACOS_TEST_VALUE", "current")
	if err := os.Unsetenv("DRACOS_TEST_VALUE"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SCOPEWEAVER_TEST_VALUE", "legacy")
	t.Setenv("SCOPEWEAVER_TEST_VALUE", "legacy")

	if got, ok := Lookup("TEST_VALUE"); !ok || got != "legacy" {
		t.Fatalf("DRACOS fallback = (%q, %v), want (legacy, true)", got, ok)
	}
}

func TestLookupFallsBackToScopeWeaver(t *testing.T) {
	t.Setenv("DRACOS_TEST_VALUE", "current")
	t.Setenv("SCOPEWEAVER_TEST_VALUE", "legacy")
	if err := os.Unsetenv("DRACOS_TEST_VALUE"); err != nil {
		t.Fatal(err)
	}
	if err := os.Unsetenv("SCOPEWEAVER_TEST_VALUE"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SCOPEWEAVER_TEST_VALUE", "older")

	if got, ok := Lookup("TEST_VALUE"); !ok || got != "older" {
		t.Fatalf("SCOPEWEAVER fallback = (%q, %v), want (older, true)", got, ok)
	}
}

func TestNameReturnsCanonicalPrefix(t *testing.T) {
	if got := Name("PG_DSN"); got != "DRACOS_PG_DSN" {
		t.Fatalf("Name() = %q, want DRACOS_PG_DSN", got)
	}
}
