package base

import (
	"fmt"
	"reflect"
	"weak"
)

// Pointer targets keep their IDs even when hidden. A strong key here
// would keep the control, its callbacks and sometimes an entire view alive.
type controlKey struct {
	typ reflect.Type
	ref weak.Pointer[byte]
}

// Value targets (e.g. a grid and row index) may themselves contain
// pointers. Keep these only while the action is in recent frames.
type actionID struct {
	id   string
	seen uint64
}

var (
	controlIDs    = make(map[controlKey]string)
	actionIDs     = make(map[any]actionID)
	semanticFrame uint64
)

func semanticID(kind SemanticKind, target any) string {
	if target == nil {
		return fmt.Sprintf("%s@%d", kind, len(*semantics))
	}
	semanticMu.Lock()
	defer semanticMu.Unlock()
	v := reflect.ValueOf(target)
	if v.Kind() == reflect.Pointer {
		// Erase the pointee type without reading the object. The dynamic
		// type distinguishes a struct from its first field at the same address.
		key := controlKey{v.Type(), weak.Make((*byte)(v.UnsafePointer()))}
		if id := controlIDs[key]; id != "" {
			return id
		}
		id := nextSemanticID(kind)
		controlIDs[key] = id
		return id
	}
	entry := actionIDs[target]
	if entry.id == "" {
		entry.id = nextSemanticID(kind)
	}
	entry.seen = semanticFrame
	actionIDs[target] = entry
	return entry.id
}

func nextSemanticID(kind SemanticKind) string {
	semanticSeq[kind]++
	return fmt.Sprintf("%s-%d", kind, semanticSeq[kind])
}

func sweepSemanticIDs(nodes []SemanticNode) {
	semanticMu.Lock()
	defer semanticMu.Unlock()
	semanticFrame++
	if semanticFrame%8 == 0 && len(actionIDs) > 0 {
		// Memoized subtrees replay nodes without calling semanticID.
		for i := range nodes {
			n := &nodes[i]
			v := reflect.ValueOf(n.Target)
			if !v.IsValid() || v.Kind() == reflect.Pointer || !v.Comparable() {
				continue
			}
			if entry, ok := actionIDs[n.Target]; ok && entry.id == n.ID {
				entry.seen = semanticFrame
				actionIDs[n.Target] = entry
			}
		}
		for key, entry := range actionIDs {
			if semanticFrame-entry.seen > 8 {
				delete(actionIDs, key)
			}
		}
	}
	if semanticFrame%60 == 0 {
		for key := range controlIDs {
			if key.ref.Value() == nil {
				delete(controlIDs, key)
			}
		}
	}
}
