package jsonpatchx
import ("encoding/json"; "fmt"; "strings")
type Op struct {
        Op string `json:"op"`
        Path string `json:"path"`
        Value json.RawMessage `json:"value,omitempty"`
        From string `json:"from,omitempty"`
}
func Apply(doc []byte, ops []Op) ([]byte, error) {
        var root any
        if err := json.Unmarshal(doc, &root); err != nil { return nil, err }
        for _, op := range ops {
                switch op.Op {
                case "add", "replace":
                        var v any
                        if err := json.Unmarshal(op.Value, &v); err != nil { return nil, err }
                        if err := setPath(&root, op.Path, v, op.Op == "add"); err != nil { return nil, err }
                case "remove":
                        if err := removePath(&root, op.Path); err != nil { return nil, err }
                default:
                        return nil, fmt.Errorf("%w: op %s", ErrInvalid, op.Op)
                }
        }
        return json.Marshal(root)
}
func splitPath(p string) []string {
        p = strings.TrimPrefix(p, "/")
        if p == "" { return nil }
        return strings.Split(p, "/")
}
func setPath(root *any, path string, v any, create bool) error {
        parts := splitPath(path)
        if len(parts) == 0 { *root = v; return nil }
        cur := root
        for i, part := range parts {
                last := i == len(parts)-1
                m, ok := (*cur).(map[string]any)
                if !ok {
                        if !create { return ErrNotFound }
                        m = map[string]any{}
                        *cur = m
                }
                if last { m[part] = v; return nil }
                next, ok := m[part]
                if !ok {
                        if !create { return ErrNotFound }
                        next = map[string]any{}
                        m[part] = next
                }
                cur = &next
                // re-bind map entry
                m[part] = next
        }
        return nil
}
func removePath(root *any, path string) error {
        parts := splitPath(path)
        if len(parts) == 0 { return ErrInvalid }
        cur := *root
        for i, part := range parts {
                m, ok := cur.(map[string]any)
                if !ok { return ErrNotFound }
                if i == len(parts)-1 {
                        if _, ok := m[part]; !ok { return ErrNotFound }
                        delete(m, part)
                        return nil
                }
                cur, ok = m[part]
                if !ok { return ErrNotFound }
        }
        return nil
}
