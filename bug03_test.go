package metrictree_test

import (
	"context"
	"errors"
	"testing"

	mt "github.com/LYH2263/go-metrictree"
)

func TestBug03_DetachNotFound(t *testing.T) {
	tr := newTree(t)
	err := tr.Detach(context.Background(), "/missing")
	if err == nil {
		t.Fatal("want err")
	}
	if !errors.Is(err, mt.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}
