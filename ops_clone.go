package jsonpatchx

// CloneOps returns an independent deep copy of ops so that caller-owned
// buffers (notably Op.Value, which is a json.RawMessage aliasing a shared
// backing array) can be reused after Apply without dirtying lastOps or any
// exported history. A shallow copy is not enough: the slice headers would be
// copied but the Value byte slices would still share storage with the caller.
func CloneOps(ops []Op) []Op {
	if ops == nil {
		return nil
	}
	out := make([]Op, len(ops))
	for i, op := range ops {
		out[i] = op
		if op.Value != nil {
			out[i].Value = append([]byte(nil), op.Value...)
		}
	}
	return out
}
