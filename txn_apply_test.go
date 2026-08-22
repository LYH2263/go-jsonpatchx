package jsonpatchx

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
)

// mustDoc builds a loaded document from raw JSON, aborting the test on error.
func mustDoc(t *testing.T, raw string) *Document {
	t.Helper()
	d, err := NewDocument("")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	if err := d.Load([]byte(raw)); err != nil {
		t.Fatalf("Load: %v", err)
	}
	return d
}

func opAdd(p, v string) Op    { return Op{Op: "add", Path: p, Value: []byte(v)} }
func opRemove(p string) Op     { return Op{Op: "remove", Path: p} }
func opReplace(p, v string) Op { return Op{Op: "replace", Path: p, Value: []byte(v)} }
func opTest(p, v string) Op    { return Op{Op: "test", Path: p, Value: []byte(v)} }

// ApplyTxn must be atomic: when a later op in the batch fails, the document must
// be restored to its pre-batch snapshot. No half-applied state may be visible
// to Bytes(), the rollback interface, or lastOps.
func TestApplyTxnRollsBackOnFailure(t *testing.T) {
	initial := `{"a":1,"b":2}`
	d := mustDoc(t, initial)

	// Batch: op 1 succeeds (adds /c), op 2 fails (removes a non-existent /x).
	batch := []Op{
		opAdd("/c", "3"),
		opRemove("/x"), // ErrNotFound -> abort
	}

	err := d.ApplyTxn(batch)
	if err == nil {
		t.Fatal("expected ApplyTxn to fail on the second op, got nil error")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	got := d.Bytes()
	if !bytes.Equal(got, []byte(initial)) {
		t.Fatalf("document not rolled back to pre-batch snapshot after failed txn\nwant %s\ngot  %s", initial, got)
	}

	// lastOps must not reflect a partially-applied batch.
	if ops := d.LastOps(); len(ops) != 0 {
		t.Fatalf("lastOps must be empty after a failed txn, got %d ops", len(ops))
	}
}

// The rollback interface (MarkPending/FlushPending) must observe the same
// clean pre-batch snapshot that the document itself holds after a failed txn.
func TestApplyTxnConsistentWithRollbackInterface(t *testing.T) {
	initial := `{"a":1,"b":2}`
	d := mustDoc(t, initial)

	d.MarkPending() // snapshot the pre-batch state for rollback.

	// op 1 succeeds, op 2 fails: a guard test op catches a precondition
	// violation mid-batch (a very realistic abort path).
	batch := []Op{
		opAdd("/c", "3"),
		opTest("/a", "999"), // /a is 1, not 999 -> ErrTestFailed -> abort
	}
	err := d.ApplyTxn(batch)
	if err == nil {
		t.Fatal("expected ApplyTxn to fail")
	}
	if !errors.Is(err, ErrTestFailed) {
		t.Fatalf("expected ErrTestFailed, got %v", err)
	}

	// The live document and the rollback snapshot must agree: both equal the
	// pre-batch state. A dirty half-update would make these diverge.
	live := d.Bytes()
	snap := d.FlushPending()
	if !bytes.Equal(live, []byte(initial)) {
		t.Fatalf("live doc is dirty after failed txn\nwant %s\ngot  %s", initial, live)
	}
	if !bytes.Equal(snap, []byte(initial)) {
		t.Fatalf("rollback snapshot diverges from pre-batch state\nwant %s\ngot  %s", initial, snap)
	}
	if !bytes.Equal(live, snap) {
		t.Fatalf("live doc and rollback snapshot disagree after failed txn\nlive %s\nsnap %s", live, snap)
	}
}

// A failed txn must not corrupt subsequent operations: a later successful apply
// must compose on the clean pre-batch state, not on a ghost half-update.
func TestApplyTxnFailureDoesNotPoisonSubsequentApply(t *testing.T) {
	initial := `{"a":1,"b":2}`
	d := mustDoc(t, initial)

	// Failing batch: add /c (ok), remove /x (fails).
	if err := d.ApplyTxn([]Op{opAdd("/c", "3"), opRemove("/x")}); err == nil {
		t.Fatal("expected first ApplyTxn to fail")
	}

	// Successful apply on top of the rolled-back state.
	if err := d.Apply([]Op{opReplace("/a", "99")}); err != nil {
		t.Fatalf("subsequent Apply failed: %v", err)
	}

	want := `{"a":99,"b":2}`
	got := string(d.Bytes())
	// Normalize JSON spacing for comparison.
	if compact(t, got) != compact(t, want) {
		t.Fatalf("subsequent apply composed on dirty state\nwant %s\ngot  %s", want, got)
	}
}

// A fully successful batch must commit the final state and set lastOps.
func TestApplyTxnCommitsFullBatchOnSuccess(t *testing.T) {
	d := mustDoc(t, `{"a":1,"b":2}`)

	batch := []Op{opAdd("/c", "3"), opReplace("/a", "9")}
	if err := d.ApplyTxn(batch); err != nil {
		t.Fatalf("ApplyTxn: %v", err)
	}

	want := `{"a":9,"b":2,"c":3}`
	if compact(t, string(d.Bytes())) != compact(t, want) {
		t.Fatalf("full batch not committed\nwant %s\ngot  %s", want, d.Bytes())
	}
	if ops := d.LastOps(); len(ops) != 2 {
		t.Fatalf("lastOps not set after successful txn, got %d ops", len(ops))
	}
}

func compact(t *testing.T, s string) string {
	t.Helper()
	var m any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("compact: unmarshal %q: %v", s, err)
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("compact: marshal: %v", err)
	}
	return string(b)
}
