package jsonpatchx_test

import (
	"encoding/json"
	"testing"

	jsonpatchx "github.com/LYH2263/go-jsonpatchx"
)

func TestBug02_DiffOpsIsolated(t *testing.T) {
	d, err := jsonpatchx.NewDocument("")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Load([]byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	ops := []jsonpatchx.Op{{Op: "replace", Path: "/a", Value: json.RawMessage(`2`)}}
	if err := d.Apply(ops); err != nil {
		t.Fatal(err)
	}
	diff := d.Diff()
	diff[0].Value[0] = '9'
	got := d.LastOps()
	if string(got[0].Value) != "2" {
		t.Fatalf("polluted %q", got[0].Value)
	}
}
