package jsonpatchx_test

import (
	"encoding/json"
	"testing"

	jsonpatchx "github.com/LYH2263/go-jsonpatchx"
)

func TestBug01_ApplyIsolatesOpValue(t *testing.T) {
	d, err := jsonpatchx.NewDocument("")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Load([]byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	val := json.RawMessage(`2`)
	ops := []jsonpatchx.Op{{Op: "replace", Path: "/a", Value: val}}
	if err := d.Apply(ops); err != nil {
		t.Fatal(err)
	}
	val[0] = '9'
	got := d.LastOps()
	if len(got) != 1 || string(got[0].Value) != "2" {
		t.Fatalf("leaked %q", got[0].Value)
	}
}
