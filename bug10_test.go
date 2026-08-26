package jsonpatchx_test

import (
	"testing"

	jsonpatchx "github.com/LYH2263/go-jsonpatchx"
)

func TestBug10_CloseFlushesPendingFirst(t *testing.T) {
	d, err := jsonpatchx.NewDocument("")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Load([]byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	d.MarkPending()
	if d.CloseFlushCount() == 0 {
		t.Fatal("want flush")
	}
}
