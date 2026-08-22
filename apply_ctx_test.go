package jsonpatchx

import (
	"context"
	"errors"
	"testing"
)

func TestApplyAllContext_FailFastOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ops := []Op{{Op: "add", Path: "/a", Value: []byte("1")}}
	_, err := ApplyAllContext([]byte(`{}`), ctx, ops)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
}

func TestApplyAllContext_RunsOpsWhenNotCancelled(t *testing.T) {
	ops := []Op{{Op: "add", Path: "/a", Value: []byte("1")}}
	out, err := ApplyAllContext([]byte(`{}`), context.Background(), ops)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"a":1}` {
		t.Fatalf("got %s", out)
	}
}

func TestApplyOps_StopsOnCancelBeforeFirstOp(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	root := any(map[string]any{})
	ops := []Op{
		{Op: "add", Path: "/a", Value: []byte("1")},
		{Op: "add", Path: "/b", Value: []byte("2")},
	}
	if err := applyOps(ctx, &root, ops); !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	if m, ok := root.(map[string]any); ok && len(m) != 0 {
		t.Fatalf("ops ran despite cancel: %v", m)
	}
}

func TestApplyContext_CancelDoesNotApplyOps(t *testing.T) {
	d, err := NewDocument("")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Load([]byte(`{"v":0}`)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = d.ApplyContext(ctx, []Op{{Op: "replace", Path: "/v", Value: []byte("9")}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	if got := string(d.Bytes()); got != `{"v":0}` {
		t.Fatalf("document mutated despite cancel: %s", got)
	}
}
