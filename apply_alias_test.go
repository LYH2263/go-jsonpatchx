package jsonpatchx

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestApplyDoesNotAliasCallerValueBuffer reproduces the collaboration cross-talk
// bug: a caller reuses one Op.Value buffer across batches. After Apply returns,
// mutating that buffer (simulating the next batch) must not change LastOps or
// the value exported via the doc's stored ops.
func TestApplyDoesNotAliasCallerValueBuffer(t *testing.T) {
	d, err := NewDocument("")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	if err := d.Load([]byte(`{}`)); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Caller reuses a single Value buffer across two batches.
	valBuf := []byte(`"first"`)
	ops := []Op{{Op: "replace", Path: "/a", Value: json.RawMessage(valBuf)}}

	if err := d.Apply(ops); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	got := d.LastOps()
	// Snapshot what history should look like before the caller mutates its buffer.
	wantValue := append([]byte(nil), []byte(`"first"`)...)

	// Caller now rewrites the shared buffer for the next batch.
	copy(valBuf, []byte(`"secnd"`)) // same length, different content

	// History must be unaffected.
	if len(got) != 1 {
		t.Fatalf("LastOps len = %d, want 1", len(got))
	}
	if !reflect.DeepEqual([]byte(got[0].Value), wantValue) {
		t.Fatalf("LastOps value mutated after caller reused buffer: got %q, want %q",
			string(got[0].Value), string(wantValue))
	}

	// LastOps() must return an independent copy each call too; mutating one
	// return must not affect a subsequent return.
	a := d.LastOps()
	b := d.LastOps()
	if len(a) == 0 || len(b) == 0 {
		t.Fatalf("expected non-empty LastOps")
	}
	copy(a[0].Value, []byte(`"ZZZZZZ"`))
	if !reflect.DeepEqual([]byte(b[0].Value), wantValue) {
		t.Fatalf("LastOps returns aliasing slices: mutating one return dirtyied the other")
	}
}

// TestApplyTxnDoesNotAliasCallerValueBuffer checks the transaction path too.
func TestApplyTxnDoesNotAliasCallerValueBuffer(t *testing.T) {
	d, err := NewDocument("")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	if err := d.Load([]byte(`{"a":1}`)); err != nil {
		t.Fatalf("Load: %v", err)
	}

	valBuf := []byte(`42`)
	ops := []Op{{Op: "replace", Path: "/a", Value: json.RawMessage(valBuf)}}

	if err := d.ApplyTxn(ops); err != nil {
		t.Fatalf("ApplyTxn: %v", err)
	}

	got := d.LastOps()
	wantValue := append([]byte(nil), []byte(`42`)...)

	copy(valBuf, []byte(`99`))

	if len(got) != 1 {
		t.Fatalf("LastOps len = %d, want 1", len(got))
	}
	if !reflect.DeepEqual([]byte(got[0].Value), wantValue) {
		t.Fatalf("ApplyTxn LastOps value mutated after caller reused buffer: got %q, want %q",
			string(got[0].Value), string(wantValue))
	}
}

// TestCloneOpsDeepCopiesValue is a focused unit test for the clone helper.
func TestCloneOpsDeepCopiesValue(t *testing.T) {
	valBuf := []byte(`"x"`)
	orig := []Op{{Op: "replace", Path: "/p", Value: json.RawMessage(valBuf)}}

	cp := CloneOps(orig)
	if &orig[0] == &cp[0] {
		t.Fatalf("CloneOps returned same backing array")
	}
	// Mutate caller buffer; copy must be unaffected.
	copy(valBuf, []byte(`"y"`))
	if got := string(cp[0].Value); got != `"x"` {
		t.Fatalf("CloneOps did not deep copy Value: got %s, want %q", got, `"x"`)
	}
	// Mutate the copy's value; original must be unaffected.
	copy(cp[0].Value, []byte(`"z"`))
	if got := string(orig[0].Value); got != `"y"` {
		t.Fatalf("CloneOps shares Value storage with source: got %s, want %q", got, `"y"`)
	}
}
