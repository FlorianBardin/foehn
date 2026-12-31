package orchestrator

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

// maxNameLength is the maximum length of a DNS label.
const maxNameLength = 63

// ErrInvalidName is returned when no valid app name can be built.
var ErrInvalidName = errors.New("invalid app name")

// normalizeName returns a name that is safe to use in a domain, a Docker image
// and a container name. If name is empty, the repository name is used instead.
// Returns [ErrInvalidName] if the result is empty or longer than 63 characters.
func normalizeName(name string, repoURL string) (string, error) {
	source := name
	if source == "" {
		source = strings.TrimSuffix(path.Base(repoURL), ".git")
	}

	var b strings.Builder
	for _, char := range strings.ToLower(source) {
		isAllowed := (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9')
		if isAllowed {
			b.WriteRune(char)
		} else if b.Len() > 0 && !strings.HasSuffix(b.String(), "-") {
			b.WriteRune('-')
		}
	}
	normalized := strings.TrimSuffix(b.String(), "-")

	if normalized == "" {
		return "", fmt.Errorf("%w: %q has no letter or digit", ErrInvalidName, source)
	}
	if len(normalized) > maxNameLength {
		return "", fmt.Errorf("%w: %q is longer than %d characters", ErrInvalidName, normalized, maxNameLength)
	}
	return normalized, nil
}
