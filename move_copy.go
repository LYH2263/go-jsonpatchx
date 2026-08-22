package jsonpatchx
import (
        "encoding/json"
        "fmt"
)
func ApplyAll(doc []byte, ops []Op) ([]byte, error) {
        var root any
        if err := json.Unmarshal(doc, &root); err != nil { return nil, err }
        for _, op := range ops {
                switch op.Op {
                case "add", "replace":
                        var v any
                        if err := json.Unmarshal(op.Value, &v); err != nil { return nil, err }
                        if err := setPath(&root, op.Path, v, op.Op == "add"); err != nil {
                                return nil, err
                        }
                case "remove":
                        if err := removePath(&root, op.Path); err != nil { return nil, err }
                case "move":
                        v, err := getPath(root, op.From)
                        if err != nil { return nil, err }
                        if err := removePath(&root, op.From); err != nil { return nil, err }
                        if err := setPath(&root, op.Path, deepCopy(v), true); err != nil {
                                return nil, err
                        }
                case "copy":
                        v, err := getPath(root, op.From)
                        if err != nil { return nil, err }
                        if err := setPath(&root, op.Path, deepCopy(v), true); err != nil {
                                return nil, err
                        }
                case "test":
                        v, err := getPath(root, op.Path)
                        if err != nil { return nil, err }
                        var want any
                        if err := json.Unmarshal(op.Value, &want); err != nil { return nil, err }
                        if !jsonEqual(v, want) {
                                return nil, fmt.Errorf("%w: test failed", ErrConflict)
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
                        if !ok { return nil, ErrNotFound }
                        cur = v
                case []any:
                        idx, ok := AsIndex(part)
                        if !ok || idx < 0 || idx >= len(node) { return nil, ErrNotFound }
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
