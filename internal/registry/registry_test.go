package registry

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

// newTestRegistry opens a temporary registry and closes it after each test.
func newTestRegistry(t *testing.T) *Registry {
	t.Helper()

	r, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })

	return r
}

// TestAddDuplicate checks that adding the same name twice returns [ErrNameTaken].
func TestAddDuplicate(t *testing.T) {
	ctx := context.Background()

	r := newTestRegistry(t)

	err := r.Add(ctx, "blog", "https://github.com/me/blog.git")
	if err != nil {
		t.Fatal(err)
	}

	err = r.Add(ctx, "blog", "https://github.com/me/blog.git")
	if !errors.Is(err, ErrNameTaken) {
		t.Fatalf("expected: ErrNameTaken, received: %v", err)
	}
}

// TestGetAfterAdd checks that Get returns the URL saved by Add.
func TestGetAfterAdd(t *testing.T) {
	ctx := context.Background()

	r := newTestRegistry(t)

	url := "https://github.com/me/blog.git"

	err := r.Add(ctx, "blog", url)
	if err != nil {
		t.Fatal(err)
	}

	res, err := r.Get(ctx, "blog")
	if err != nil {
		t.Fatal(err)
	}

	if res != url {
		t.Fatalf("expected: %s, received: %s", url, res)
	}
}

// TestGetUnknown checks that getting an unknown app returns [ErrAppNotFound].
func TestGetUnknown(t *testing.T) {
	ctx := context.Background()

	r := newTestRegistry(t)

	_, err := r.Get(ctx, "unknown")
	if !errors.Is(err, ErrAppNotFound) {
		t.Fatalf("expected: ErrAppNotFound, received: %v", err)
	}
}

// TestAddAfterRemove checks that a name can be used again once its app is removed.
func TestAddAfterRemove(t *testing.T) {
	ctx := context.Background()

	r := newTestRegistry(t)

	err := r.Add(ctx, "blog", "https://github.com/me/blog.git")
	if err != nil {
		t.Fatal(err)
	}

	err = r.Remove(ctx, "blog")
	if err != nil {
		t.Fatal(err)
	}

	err = r.Add(ctx, "blog", "https://github.com/me/blog.git")
	if err != nil {
		t.Fatal(err)
	}
}

// TestRemoveOnlyTarget checks that removing an app does not affect the others.
func TestRemoveOnlyTarget(t *testing.T) {
	ctx := context.Background()

	r := newTestRegistry(t)

	for _, name := range []string{"blog", "shop"} {
		err := r.Add(ctx, name, "https://github.com/me/"+name+".git")
		if err != nil {
			t.Fatal(err)
		}
	}

	err := r.Remove(ctx, "blog")
	if err != nil {
		t.Fatal(err)
	}

	_, err = r.Get(ctx, "blog")
	if !errors.Is(err, ErrAppNotFound) {
		t.Fatalf("expected: ErrAppNotFound, received: %v", err)
	}

	_, err = r.Get(ctx, "shop")
	if err != nil {
		t.Fatalf("shop should still exist: %v", err)
	}
}

// TestRemoveUnknown checks that removing an unknown app returns [ErrAppNotFound].
func TestRemoveUnknown(t *testing.T) {
	ctx := context.Background()

	r := newTestRegistry(t)

	err := r.Remove(ctx, "unknown")
	if !errors.Is(err, ErrAppNotFound) {
		t.Fatalf("expected: ErrAppNotFound, received: %v", err)
	}
}
