package main

import (
	"strings"
	"testing"
)

func TestResolveItems(t *testing.T) {
	// Test that ResolveItems can be called without error
	// This is a basic test - more comprehensive tests would require
	// mocking the registry
	items := []string{"gopls"}
	servers, unknown := ResolveItems(items)

	if len(servers) == 0 {
		t.Error("Expected at least one server")
	}
	if len(unknown) != 0 {
		t.Errorf("Expected no unknown items, got: %v", unknown)
	}
}

// applyShorthands rewrites the argument list for the spellings this program
// kept from an older command layout. It does not handle "ls": that is an alias
// on the list command, so clihelp resolves it, and applyShorthands passing it
// through unchanged is correct.
//
// This test asserted that "ls" expanded to "template list" and had been failing
// since the aliases took that job over — asserting a design the code had left.
func TestApplyShorthands(t *testing.T) {
	for _, tt := range []struct {
		name string
		in   []string
		want []string
	}{
		{"an old spelling is rewritten", []string{"status"}, []string{"list"}},
		{"a two-word one", []string{"template", "list"}, []string{"search"}},
		{"and its arguments are kept", []string{"template", "show", "docker"}, []string{"info", "docker"}},
		{"a command alias is left to clihelp", []string{"ls"}, []string{"ls"}},
		{"so is anything else", []string{"add", "docker"}, []string{"add", "docker"}},
		{"nothing at all", nil, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := applyShorthands(tt.in)
			if strings.Join(got, " ") != strings.Join(tt.want, " ") {
				t.Errorf("applyShorthands(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
