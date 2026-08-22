package jsonpatchx

import (
	"encoding/json"
	"fmt"
)

func ApplyAll(doc []byte, ops []Op) ([]byte, error) {
	var root any
	if err := json.Unmarshal(doc, &root); err != nil {
		return nil, err
	}
	for i, op := range ops {
		if op.Op == "" {
			return nil, fmt.Errorf("%w: op at %d is empty", ErrInvalid, i)
		}
		switch op.Op {
		case "add", "replace":
			if len(op.Value) == 0 {
				return nil, fmt.Errorf("%w: op %s at %d: value required", ErrInvalid, op.Op, i)
			}
			var v any
			if err := json.Unmarshal(op.Value, &v); err != nil {
				return nil, fmt.Errorf("%w: op %s at %d: %v", ErrInvalid, op.Op, i, err)
			}
			if err := setPath(&root, op.Path, v, op.Op == "add"); err != nil {
				return nil, err
			}
		case "remove":
			if err := removePath(&root, op.Path); err != nil {
				return nil, err
			}
		case "move":
			if op.From == "" {
				return nil, fmt.Errorf("%w: op move at %d: from required", ErrInvalid, i)
			}
			v, err := getPath(root, op.From)
			if err != nil {
				return nil, err
			}
			if err := removePath(&root, op.From); err != nil {
				return nil, err
			}
			if err := setPath(&root, op.Path, deepCopy(v), true); err != nil {
				return nil, err
			}
		case "copy":
			if op.From == "" {
				return nil, fmt.Errorf("%w: op copy at %d: from required", ErrInvalid, i)
			}
			v, err := getPath(root, op.From)
			if err != nil {
				return nil, err
			}
			if err := setPath(&root, op.Path, deepCopy(v), true); err != nil {
				return nil, err
			}
		case "test":
			v, err := getPath(root, op.Path)
			if err != nil {
				return nil, err
			}
			if len(op.Value) == 0 {
				return nil, fmt.Errorf("%w: op test at %d: value required", ErrInvalid, i)
			}
			var want any
			if err := json.Unmarshal(op.Value, &want); err != nil {
				return nil, fmt.Errorf("%w: op test at %d: %v", ErrInvalid, i, err)
			}
			if !jsonEqual(v, want) {
				return nil, TestFail(fmt.Errorf("path %s", op.Path))
			}
		default:
			return nil, fmt.Errorf("%w: op %s", ErrInvalid, op.Op)
		}
	}
	return json.Marshal(root)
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
