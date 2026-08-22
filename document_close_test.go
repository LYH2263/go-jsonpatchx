package jsonpatchx

import (
	"context"
	"errors"
	"testing"
)

// docClosed is a tiny helper to build a document, load it, and close it.
func docClosed(t *testing.T) *Document {
	t.Helper()
	d, err := NewDocument("")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	if err := d.Load([]byte(`{"a":1}`)); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := d.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	return d
}

// After Close, the closed flag must be set so mutators report ErrClosed —
// not a nil-raw error, not ErrInvalid. This is the contract the save loop
// and editor rely on to converge.
func TestApplyAfterCloseReturnsErrClosed(t *testing.T) {
	d := docClosed(t)
	err := d.Apply([]Op{{Op: "replace", Path: "/a", Value: []byte("2")}})
	if !errors.Is(err, ErrClosed) {
		t.Fatalf("Apply after Close: want ErrClosed, got %v", err)
	}
}

func TestApplyContextAfterCloseReturnsErrClosed(t *testing.T) {
	d := docClosed(t)
	err := d.ApplyContext(context.Background(), []Op{{Op: "replace", Path: "/a", Value: []byte("2")}})
	if !errors.Is(err, ErrClosed) {
		t.Fatalf("ApplyContext after Close: want ErrClosed, got %v", err)
	}
}

func TestApplyTxnAfterCloseReturnsErrClosed(t *testing.T) {
	d := docClosed(t)
	err := d.ApplyTxn([]Op{{Op: "replace", Path: "/a", Value: []byte("2")}})
	if !errors.Is(err, ErrClosed) {
		t.Fatalf("ApplyTxn after Close: want ErrClosed, got %v", err)
	}
}

func TestLoadAfterCloseReturnsErrClosed(t *testing.T) {
	d := docClosed(t)
	if err := d.Load([]byte(`{"a":1}`)); !errors.Is(err, ErrClosed) {
		t.Fatalf("Load after Close: want ErrClosed, got %v", err)
	}
}

func TestWalkPathsAfterCloseReturnsErrClosed(t *testing.T) {
	d := docClosed(t)
	err := d.WalkPaths(context.Background(), func(string) error { return nil })
	if !errors.Is(err, ErrClosed) {
		t.Fatalf("WalkPaths after Close: want ErrClosed, got %v", err)
	}
}

// Close is idempotent and does not panic or double-close the audit.
func TestCloseIsIdempotent(t *testing.T) {
	d, err := NewDocument("")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	if err := d.Load([]byte(`{}`)); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := d.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := d.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	// Still reports closed to mutators.
	if err := d.Apply(nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("Apply after double Close: want ErrClosed, got %v", err)
	}
}

// CloseFlushCount must also set the closed flag so the same contract holds.
func TestApplyAfterCloseFlushCountReturnsErrClosed(t *testing.T) {
	d, err := NewDocument("")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	if err := d.Load([]byte(`{"a":1}`)); err != nil {
		t.Fatalf("Load: %v", err)
	}
	d.MarkPending()
	if got := d.CloseFlushCount(); got == 0 {
		t.Fatalf("CloseFlushCount: want >0 flushed bytes, got %d", got)
	}
	if err := d.Apply([]Op{{Op: "replace", Path: "/a", Value: []byte("2")}}); !errors.Is(err, ErrClosed) {
		t.Fatalf("Apply after CloseFlushCount: want ErrClosed, got %v", err)
	}
}

// Normal Apply path still works when the document is alive — guards against
// the closed check accidentally short-circuiting the happy path.
func TestApplyOnOpenDocumentStillWorks(t *testing.T) {
	d, err := NewDocument("")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	if err := d.Load([]byte(`{"a":1}`)); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := d.Apply([]Op{{Op: "replace", Path: "/a", Value: []byte("2")}}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if got := string(d.Bytes()); got != `{"a":2}` {
		t.Fatalf("Bytes after Apply: want %q, got %s", `{"a":2}`, got)
	}
}
