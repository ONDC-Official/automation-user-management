package handlers

import (
	"strings"
	"testing"
)

func TestIsValidNewConfigName(t *testing.T) {
	cases := map[string]bool{
		"my-config":                  true,
		"ONDC-RET10-BPP-example.com": true,
		"a":                          true,
		"9_lives.v2":                 true,
		strings.Repeat("a", 50):      true,
		strings.Repeat("a", 51):      false,
		"":                           false,
		"has space":                  false,
		"-starts-with-dash":          false,
		".hidden":                    false,
		"..":                         false,
		"a/b":                        false,
		"a%20b":                      false,
		"a$b":                        false,
		"naïve":                      false,
	}
	for name, want := range cases {
		if got := isValidNewConfigName(name); got != want {
			t.Errorf("isValidNewConfigName(%q) = %v, want %v", name, got, want)
		}
	}
}
