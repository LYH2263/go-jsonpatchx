package jsonpatchx

import (
	"encoding/json"
	"errors"
	"testing"
)

func loadDoc(t *testing.T, raw string) *Document {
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

// nil/empty Op string must fail with a decidable error, never panic.
func TestApplyAllNilEmptyOp(t *testing.T) {
	doc := []byte(`{"a":1}`)
	cases := []struct {
		name string
		op   Op
	}{
		{"empty Op", Op{}},
		{"only path", Op{Path: "/a"}},
		{"add no value", Op{Op: "add", Path: "/a"}},
		{"replace no value", Op{Op: "replace", Path: "/a"}},
		{"move no from", Op{Op: "move", Path: "/b"}},
		{"copy no from", Op{Op: "copy", Path: "/b"}},
		{"test no value", Op{Op: "test", Path: "/a"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, err := ApplyAll(doc, []Op{c.op})
			if err == nil {
				t.Fatalf("expected error, got %s", out)
			}
			if !errors.Is(err, ErrInvalid) {
				t.Fatalf("expected ErrInvalid, got %v", err)
			}
		})
	}
}

// Apply on an unloaded document must NOT panic and must NOT dirty lastOps.
func TestApplyUnloadedNoPanicNoDirty(t *testing.T) {
	d, err := NewDocument("")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	// nil Op — previously triggered a deliberate panic + dirty history.
	err = d.Apply([]Op{{Op: "", Path: "/a"}})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid, got %v", err)
	}
	if ops := d.LastOps(); ops != nil {
		t.Fatalf("lastOps dirty after failed apply: %#v", ops)
	}

	// a second apply on the still-unloaded doc must also be clean + decidable
	err = d.Apply([]Op{{Op: "add", Path: "/a", Value: json.RawMessage(`1`)}})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid on second apply, got %v", err)
	}
	if ops := d.LastOps(); ops != nil {
		t.Fatalf("lastOps dirty after second failed apply: %#v", ops)
	}
}

// A failed apply (bad op) must leave history untouched, even on a loaded doc.
func TestApplyFailedLeavesHistoryClean(t *testing.T) {
	d := loadDoc(t, `{"a":1}`)

	// seed history with a good apply
	if err := d.Apply([]Op{{Op: "replace", Path: "/a", Value: json.RawMessage(`2`)}}); err != nil {
		t.Fatalf("seed apply: %v", err)
	}
	seeded := d.LastOps()
	if len(seeded) != 1 || seeded[0].Op != "replace" {
		t.Fatalf("seed lastOps mismatch: %#v", seeded)
	}

	// now a bad apply (value uninitialized) must NOT overwrite history
	err := d.Apply([]Op{{Op: "add", Path: "/b"}}) // no Value
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid, got %v", err)
	}

	got := d.LastOps()
	if len(got) != 1 || got[0].Op != "replace" || got[0].Path != "/a" {
		t.Fatalf("history corrupted by failed apply: %#v", got)
	}

	// document bytes must be the post-seed state, not a half-applied mess
	var v map[string]any
	if err := json.Unmarshal(d.Bytes(), &v); err != nil {
		t.Fatalf("unmarshal bytes: %v", err)
	}
	if a, _ := v["a"].(float64); a != 2 {
		t.Fatalf("document bytes mutated by failed apply: %#v", v)
	}
	if _, ok := v["b"]; ok {
		t.Fatalf("half-applied key leaked into document: %#v", v)
	}
}

// ApplyTxn parity: same guarantees.
func TestApplyTxnFailedLeavesHistoryClean(t *testing.T) {
	d := loadDoc(t, `{"a":1}`)
	if err := d.ApplyTxn([]Op{{Op: "add", Path: "/b"}}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid, got %v", err)
	}
	if ops := d.LastOps(); ops != nil {
		t.Fatalf("lastOps dirty after failed txn: %#v", ops)
	}
}
