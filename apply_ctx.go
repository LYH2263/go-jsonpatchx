package jsonpatchx

import "context"

func (d *Document) ApplyContext(ctx context.Context, ops []Op) error {
	return d.Apply(ops)
}
