package jsonpatchx

import "testing"

// CloseFlushCount must report the real number of pending bytes still in the
// buffer at close time, not zero. Regression: pending was cleared before the
// snapshot, so the count always came back 0 and auditors logged a miss.
func TestCloseFlushCount_ReportsPendingBytes(t *testing.T) {
	d, err := NewDocument("")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	if err := d.Load([]byte(`{"a":1}`)); err != nil {
		t.Fatalf("Load: %v", err)
	}
	// Stage some pending bytes and read back how many are waiting.
	d.MarkPending()
	want := len(d.FlushPending())
	if want == 0 {
		t.Fatalf("expected pending bytes to stage, got 0")
	}

	got := d.CloseFlushCount()
	if got != want {
		t.Fatalf("CloseFlushCount = %d, want %d (pending bytes in buffer at close)", got, want)
	}
}

// An already-closed document reports zero and stays closed.
func TestCloseFlushCount_AlreadyClosed(t *testing.T) {
	d, err := NewDocument("")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	if err := d.Load([]byte(`{"a":1}`)); err != nil {
		t.Fatalf("Load: %v", err)
	}
	d.MarkPending()

	if got := d.CloseFlushCount(); got == 0 {
		t.Fatalf("first close should report pending bytes, got 0")
	}
	// Second close: nothing left to flush.
	if got := d.CloseFlushCount(); got != 0 {
		t.Fatalf("second close CloseFlushCount = %d, want 0", got)
	}
}
