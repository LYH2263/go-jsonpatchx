package jsonpatchx

import (
	"encoding/json"
	"sync"

	"github.com/LYH2263/go-jsonpatchx/internal/audit"
	"github.com/LYH2263/go-jsonpatchx/internal/clone"
)

type Document struct {
	mu      sync.Mutex
	closed  bool
	loaded  bool
	raw     []byte
	root    any
	lastOps []Op
	pending []byte
	audit   *audit.Logger
}

func NewDocument(auditPath string) (*Document, error) {
	d := &Document{}
	if auditPath != "" {
		al, err := audit.Open(auditPath)
		if err != nil {
			return nil, err
		}
		d.audit = al
	}
	return d, nil
}

func (d *Document) Load(raw []byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return ErrClosed
	}
	cp := clone.Bytes(raw)
	var root any
	if err := json.Unmarshal(cp, &root); err != nil {
		return err
	}
	d.raw = cp
	d.root = root
	d.loaded = true
	d.lastOps = nil
	return nil
}

func (d *Document) Bytes() []byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	return clone.Bytes(d.raw)
}

func (d *Document) MarkPending() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.pending = clone.Bytes(d.raw)
}

func (d *Document) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return nil
	}
	// The closed flag is the authoritative signal that the document is gone.
	// Mutators (Apply/ApplyTxn/Load/WalkPaths) gate on it and return ErrClosed,
	// so we must never fake "closed" by niling out raw/root instead.
	d.closed = true
	d.raw = nil
	d.root = nil
	d.loaded = false
	if d.audit != nil {
		return d.audit.Close()
	}
	return nil
}
