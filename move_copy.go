package jsonpatchx

import (
	"context"
	"encoding/json"
	"fmt"
)

// ApplyAll applies every op in ops to a copy of doc and returns the result.
// It does not honor cancellation; use ApplyAllContext when the caller may give
// up partway through (e.g. a large replay that the client abandoned).
func ApplyAll(doc []byte, ops []Op) ([]byte, error) {
	return ApplyAllContext(doc, context.Background(), ops)
}

// ApplyAllContext applies every op in ops to a copy of doc, checking ctx
// before each op. On cancellation it stops without running the remaining ops,
// so an abandoned replay returns promptly instead of being driven to
// completion and pinning the caller until the whole bundle is consumed.
func ApplyAllContext(doc []byte, ctx context.Context, ops []Op) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var root any
	if err := json.Unmarshal(doc, &root); err != nil {
		return nil, err
	}
	if err := applyOps(ctx, &root, ops); err != nil {
		return nil, err
	}
	return json.Marshal(root)
}

func applyOps(ctx context.Context, root *any, ops []Op) error {
	for _, op := range ops {
		// Stop as soon as the caller cancels; do not grind through the rest.
		if err := ctx.Err(); err != nil {
			return err
		}
		switch op.Op {
		case "add", "replace":
			var v any
			if err := json.Unmarshal(op.Value, &v); err != nil {
				return err
			}
			if err := setPath(root, op.Path, v, op.Op == "add"); err != nil {
				return err
			}
		case "remove":
			if err := removePath(root, op.Path); err != nil {
				return err
			}
		case "move":
			v, err := getPath(*root, op.From)
			if err != nil {
				return err
			}
			if err := removePath(root, op.From); err != nil {
				return err
			}
			if err := setPath(root, op.Path, deepCopy(v), true); err != nil {
				return err
			}
		case "copy":
			v, err := getPath(*root, op.From)
			if err != nil {
				return err
			}
			if err := setPath(root, op.Path, deepCopy(v), true); err != nil {
				return err
			}
		case "test":
			v, err := getPath(*root, op.Path)
			if err != nil {
				return err
			}
			var want any
			if err := json.Unmarshal(op.Value, &want); err != nil {
				return err
			}
			if !jsonEqual(v, want) {
				return TestFail(fmt.Errorf("path %s", op.Path))
			}
		default:
			return fmt.Errorf("%w: op %s", ErrInvalid, op.Op)
		}
	}
	return nil
}

func getPath(root any, path string) (any, error) {
	parts := splitPath(path)
	cur := root
	for _, part := range parts {
		switch node := cur.(type) {
		case map[string]any:
			v, ok := node[part]
			if !ok {
				return nil, ErrNotFound
			}
			cur = v
		case []any:
			idx, ok := AsIndex(part)
			if !ok || idx < 0 || idx >= len(node) {
				return nil, ErrNotFound
			}
			cur = node[idx]
		default:
			return nil, ErrNotFound
		}
	}
	return cur, nil
}

func deepCopy(v any) any {
	b, _ := json.Marshal(v)
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func jsonEqual(a, b any) bool {
	ab, _ := json.Marshal(a)
	bb, _ := json.Marshal(b)
	return string(ab) == string(bb)
}
