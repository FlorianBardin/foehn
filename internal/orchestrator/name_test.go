package orchestrator

import (
	"errors"
	"strings"
	"testing"
)

// TestNormalizeName checks the names built from a given name or a repository URL.
func TestNormalizeName(t *testing.T) {
	repoURL := "https://github.com/me/blog.git"

	tests := []struct {
		title       string
		name        string
		repoURL     string
		expected    string
		expectedErr error
	}{
		{title: "default from https url", repoURL: repoURL, expected: "blog"},
		{title: "default from url without .git", repoURL: "https://github.com/me/blog", expected: "blog"},
		{title: "default from url with trailing slash", repoURL: "https://github.com/me/blog/", expected: "blog"},
		{title: "default from ssh url", repoURL: "git@github.com:me/Mon_App.git", expected: "mon-app"},
		{title: "given name wins over url", name: "shop", repoURL: repoURL, expected: "shop"},
		{title: "uppercase", name: "Shop", repoURL: repoURL, expected: "shop"},
		{title: "repeated and outer separators", name: "--my  __app--", repoURL: repoURL, expected: "my-app"},
		{title: "accents become hyphens", name: "café-bar", repoURL: repoURL, expected: "caf-bar"},
		{title: "63 characters", name: strings.Repeat("a", 63), repoURL: repoURL, expected: strings.Repeat("a", 63)},
		{title: "64 characters", name: strings.Repeat("a", 64), repoURL: repoURL, expectedErr: ErrInvalidName},
		{title: "only hyphens", name: "---", repoURL: repoURL, expectedErr: ErrInvalidName},
		{title: "empty name and url", expectedErr: ErrInvalidName},
	}

	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			got, err := normalizeName(tt.name, tt.repoURL)
			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("expected error: %v, received: %v", tt.expectedErr, err)
			}
			if got != tt.expected {
				t.Fatalf("expected: %q, received: %q", tt.expected, got)
			}
		})
	}
}
