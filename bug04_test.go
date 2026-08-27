package jsonpatchx_test

import (
	"encoding/json"
	"errors"
	"testing"

	jsonpatchx "github.com/LYH2263/go-jsonpatchx"
)

func TestBug04_UnloadApplyNoDirty(t *testing.T) {
	d, err := jsonpatchx.NewDocument("")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	var panicked bool
	var applyErr error
	func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		applyErr = d.Apply([]jsonpatchx.Op{{Op: "add", Path: "/x", Value: json.RawMessage(`1`)}})
	}()
	if panicked {
		t.Fatal("panic")
	}
	if applyErr == nil || !errors.Is(applyErr, jsonpatchx.ErrInvalid) {
		t.Fatalf("%v", applyErr)
	}
	if len(d.LastOps()) != 0 {
		t.Fatalf("dirty ops %v", d.LastOps())
	}
}
