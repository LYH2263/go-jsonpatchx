package jsonpatchx
import (
        "strconv"
        "strings"
)
func UnescapeToken(tok string) string {
        tok = strings.ReplaceAll(tok, "~1", "/")
        return strings.ReplaceAll(tok, "~0", "~")
}
func EscapeToken(tok string) string {
        tok = strings.ReplaceAll(tok, "~", "~0")
        return strings.ReplaceAll(tok, "/", "~1")
}
func ParsePointer(path string) ([]string, error) {
        if path == "" { return nil, ErrInvalid }
        if path == "/" { return []string{""}, nil }
        if !strings.HasPrefix(path, "/") { return nil, ErrInvalid }
        parts := strings.Split(path[1:], "/")
        for i, p := range parts {
                parts[i] = UnescapeToken(p)
        }
        return parts, nil
}
func AsIndex(tok string) (int, bool) {
        if tok == "-" { return -1, true }
        n, err := strconv.Atoi(tok)
        if err != nil || n < 0 { return 0, false }
        return n, true
}
