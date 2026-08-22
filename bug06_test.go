package jsonpatchx_test

import (
	"encoding/json"
	"testing"

	jsonpatchx "github.com/LYH2263/go-jsonpatchx"
)

func TestBug06_TxnApplyRollback(t *testing.T) {
	d, err := jsonpatchx.NewDocument("")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Load([]byte(`{"a":1,"b":2}`)); err != nil {
		t.Fatal(err)
	}
	before := string(d.Bytes())
	err = d.ApplyTxn([]jsonpatchx.Op{
		{Op: "replace", Path: "/a", Value: json.RawMessage(`9`)},
		{Op: "remove", Path: "/missing"},
	})
	if err == nil {
		t.Fatal("want fail")
	}
	if string(d.Bytes()) != before {
		t.Fatalf("partial mutate %s -> %s", before, d.Bytes())
	}
}
