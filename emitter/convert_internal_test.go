package emitter

import (
	"strings"
	"sync"
	"testing"
)

// TestProcessTypeRejectsAnUnknownKind checks the internal guard in both rewriters:
// a type the scanner should never produce is reported instead of rendered.
func TestProcessTypeRejectsAnUnknownKind(t *testing.T) {
	unknown := TypeInfo[CompleteName]{Kind: KindUndefined}
	full := newFullNameOp(map[Package]PkgPath{}, new(sync.Mutex), NewGeneratorOptions())
	if err := full.ProcessType(unknown, TypeOptions{}); err == nil || !strings.Contains(err.Error(), "unexpected") {
		t.Fatalf("fullNameOp.ProcessType = %v, want an unexpected-kind error", err)
	}

	relative := newRelativeNameOp(NewGeneratorOptions())
	unknownRel := TypeInfo[FullName]{Kind: KindUndefined}
	if err := relative.ProcessType(unknownRel, TypeOptions{}); err == nil || !strings.Contains(err.Error(), "unexpected") {
		t.Fatalf("relativeNameOp.ProcessType = %v, want an unexpected-kind error", err)
	}
}
