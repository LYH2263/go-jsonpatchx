package jsonpatchx_test

import (
	"context"
	"encoding/json"
	"testing"

	jsonpatchx "github.com/LYH2263/go-jsonpatchx"
)

func TestBug07_ApplyContextHonorsCancel(t *testing.T) {
	d, err := jsonpatchx.NewDocument("")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Load([]byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	before := string(d.Bytes())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := d.ApplyContext(ctx, []jsonpatchx.Op{{Op: "replace", Path: "/a", Value: json.RawMessage(`2`)}}); err == nil {
		t.Fatal("want cancel")
	}
	if string(d.Bytes()) != before {
		t.Fatalf("mutated under cancel")
	}
}
