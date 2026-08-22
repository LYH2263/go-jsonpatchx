package jsonpatchx

import "encoding/json"

func CloneOps(ops []Op) []Op {
	if ops == nil {
		return nil
	}
	out := make([]Op, len(ops))
	for i, op := range ops {
		out[i] = Op{Op: op.Op, Path: op.Path, From: op.From}
		if op.Value != nil {
			out[i].Value = append(json.RawMessage(nil), op.Value...)
		}
	}
	return out
}
