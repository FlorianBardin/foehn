package registry

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestAddDuplicate(t *testing.T) {
	ctx := context.Background()

	r, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	err = r.Add(ctx, "blog", "https://github.com/me/blog.git")
	if err != nil {
		t.Fatal(err)
	}

	err = r.Add(ctx, "blog", "https://github.com/me/blog.git")
	if !errors.Is(err, ErrNameTaken) {
		t.Fatalf("expected: ErrNameTaken, received: %v", err)
	}
}

func TestGetAfterAdd(t *testing.T) {
	ctx := context.Background()

	r, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	url := "https://github.com/me/blog.git"

	err = r.Add(ctx, "blog", url)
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

func TestGetUnknown(t *testing.T) {
	ctx := context.Background()

	r, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	_, err = r.Get(ctx, "unknown")
	if !errors.Is(err, ErrAppNotFound) {
		t.Fatalf("expected: ErrAppNotFound, received: %v", err)
	}
}

func TestAddAfterRemove(t *testing.T) {
	ctx := context.Background()

	r, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	err = r.Add(ctx, "blog", "https://github.com/me/blog.git")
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