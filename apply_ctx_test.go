package jsonpatchx

import (
	"context"
	"errors"
	"testing"
)

func newLoadedDoc(t *testing.T) *Document {
	t.Helper()
	d, err := NewDocument("")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	if err := d.Load([]byte(`{"a":1}`)); err != nil {
		t.Fatalf("Load: %v", err)
	}
	return d
}

func mustMarshalValue(t *testing.T, v string) []byte {
	t.Helper()
	b := []byte(v)
	return b
}

// A cancelled context must not mutate the document.
func TestApplyContextCancelledLeavesDocumentUntouched(t *testing.T) {
	d := newLoadedDoc(t)

	before := d.Bytes()
	beforeOps := d.LastOps()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	ops := []Op{{Op: "replace", Path: "/a", Value: mustMarshalValue(t, `2`)}}
	err := d.ApplyContext(ctx, ops)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ApplyContext with cancelled ctx: want context.Canceled, got %v", err)
	}

	if got := d.Bytes(); string(got) != string(before) {
		t.Fatalf("document mutated after cancelled apply: before=%s after=%s", before, got)
	}
	if got := d.LastOps(); len(got) != len(beforeOps) {
		t.Fatalf("lastOps (undo/diff stack) changed after cancelled apply: before=%d after=%d", len(beforeOps), len(got))
	}
}

// A live context still applies the patch and updates the undo/diff stack.
func TestApplyContextLiveAppliesPatch(t *testing.T) {
	d := newLoadedDoc(t)

	ops := []Op{{Op: "replace", Path: "/a", Value: mustMarshalValue(t, `2`)}}
	if err := d.ApplyContext(context.Background(), ops); err != nil {
		t.Fatalf("ApplyContext: %v", err)
	}
	if got := d.Bytes(); string(got) != `{"a":2}` {
		t.Fatalf("document not patched: got %s", got)
	}
	if got := d.LastOps(); len(got) != 1 || got[0].Op != "replace" {
		t.Fatalf("lastOps not updated: %+v", got)
	}
}
