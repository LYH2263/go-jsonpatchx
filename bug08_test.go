package jsonpatchx_test

import (
	"context"
	"testing"

	jsonpatchx "github.com/LYH2263/go-jsonpatchx"
)

func TestBug08_WalkHonorsCancel(t *testing.T) {
	d, err := jsonpatchx.NewDocument("")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	doc := `{"a":1,"b":2,"c":3,"d":4,"e":5,"f":6,"g":7,"h":8,"i":9,"j":10}`
	if err := d.Load([]byte(doc)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := d.WalkPaths(ctx, func(path string) error { return nil }); err == nil {
		t.Fatal("want cancel")
	}
}
