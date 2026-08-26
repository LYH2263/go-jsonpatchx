package jsonpatchx_test

import (
	"encoding/json"
	"errors"
	"testing"

	jsonpatchx "github.com/LYH2263/go-jsonpatchx"
)

func TestBug03_ApplyAfterClose(t *testing.T) {
	d, err := jsonpatchx.NewDocument("")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Load([]byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	_ = d.Close()
	var panicked bool
	var applyErr error
	func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		applyErr = d.Apply([]jsonpatchx.Op{{Op: "replace", Path: "/a", Value: json.RawMessage(`2`)}})
	}()
	if panicked {
		t.Fatal("panic")
	}
	if !errors.Is(applyErr, jsonpatchx.ErrClosed) {
		t.Fatalf("%v", applyErr)
	}
}
