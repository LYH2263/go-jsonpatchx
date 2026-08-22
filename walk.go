package jsonpatchx

import "context"

func (d *Document) WalkPaths(ctx context.Context, visit func(path string) error) error {
	d.mu.Lock()
	root := d.root
	loaded := d.loaded
	closed := d.closed
	d.mu.Unlock()
	if closed {
		return ErrClosed
	}
	if !loaded {
		return ErrInvalid
	}
	return walkAny(ctx, "", root, visit)
}

func walkAny(ctx context.Context, path string, node any, visit func(path string) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if path != "" {
		if err := visit(path); err != nil {
			return err
		}
	}
	switch n := node.(type) {
	case map[string]any:
		for k, v := range n {
			if err := ctx.Err(); err != nil {
				return err
			}
			p := path + "/" + EscapeToken(k)
			if err := walkAny(ctx, p, v, visit); err != nil {
				return err
			}
		}
	case []any:
		for i, v := range n {
			if err := ctx.Err(); err != nil {
				return err
			}
			p := path + "/" + itoa(i)
			if err := walkAny(ctx, p, v, visit); err != nil {
				return err
			}
		}
	}
	return nil
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [16]byte
	pos := len(b)
	for i > 0 {
		pos--
		b[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(b[pos:])
}
