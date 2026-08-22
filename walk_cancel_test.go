package jsonpatchx

import (
	"context"
	"errors"
	"testing"
)

func TestWalkPaths_FailFastOnCancel(t *testing.T) {
	d, err := NewDocument("")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Load([]byte(`{"a":{"b":1,"c":2},"d":3}`)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var visited []string
	err = d.WalkPaths(ctx, func(p string) error {
		visited = append(visited, p)
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	if len(visited) != 0 {
		t.Fatalf("walked despite cancel: %v", visited)
	}
}
