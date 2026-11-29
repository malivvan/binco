package binco_test

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/malivvan/binco"
)

// TestReversePointerMapScope checks the decode-side map: lookups report the type an
// id was defined with, Leave ends a level, and Clear forgets both the pointers
// and the nesting budget.
func TestReversePointerMapScope(t *testing.T) {
	rev := binco.NewReversePointerMap()
	v := 5
	ptr := unsafe.Pointer(&v)
	intPtr := reflect.TypeFor[*int]()
	rev.Put(1, ptr, intPtr)

	got, typ, ok := rev.Get(1)
	if !ok || got != ptr || typ != intPtr {
		t.Fatalf("Get(1) = (%v, %v, %v), want (%v, %v, true)", got, typ, ok, ptr, intPtr)
	}
	if rev.Len() != 1 {
		t.Fatalf("Len = %d, want 1", rev.Len())
	}

	if err := rev.Enter(); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	rev.Leave()

	rev.Clear()
	if rev.Len() != 0 {
		t.Fatalf("Clear left %d entries", rev.Len())
	}
	if _, _, ok := rev.Get(1); ok {
		t.Fatal("Get after Clear reported the entry")
	}

	// Clear resets the depth counter, so a full budget is available again.
	for range binco.MaxDepth {
		if err := rev.Enter(); err != nil {
			t.Fatalf("Enter after Clear: %v", err)
		}
	}
	rev.Clear()
	if err := rev.Enter(); err != nil {
		t.Fatalf("Enter after the second Clear: %v", err)
	}
}

func TestPointerMapRoundTrip(t *testing.T) {
	m := binco.NewPointerMap()
	v := 7
	ptr := unsafe.Pointer(&v)
	typ := reflect.TypeFor[*int]()

	id := m.Put(ptr, typ)
	if id != 0 || m.Next() != 1 || m.Len() != 1 {
		t.Fatalf("Put = %d, Next = %d, Len = %d", id, m.Next(), m.Len())
	}
	got, ok := m.Get(ptr, typ)
	if !ok || got != id {
		t.Fatalf("Get = (%d, %v), want (%d, true)", got, ok, id)
	}
	if _, ok := m.Get(ptr, reflect.TypeFor[int]()); ok {
		t.Fatal("Get matched a different type")
	}
	m.Clear()
	if m.Len() != 0 || m.Next() != 0 {
		t.Fatalf("Clear left Len=%d Next=%d", m.Len(), m.Next())
	}
}

func TestTypeUnderlyingIsByteSlice(t *testing.T) {
	typ := reflect.TypeFor[binco.Type]()
	if typ.Kind() != reflect.Slice || typ.Elem().Kind() != reflect.Uint8 {
		t.Fatalf("binco.Type = %v, want []byte", typ)
	}
	var zero binco.Type
	if !zero.IsZero() || zero != nil {
		t.Fatalf("zero Type = %v", zero)
	}
}
