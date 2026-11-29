package rpc

import "testing"

func TestNativeAllocatorMethods(t *testing.T) {
	var a Allocator = &NativeAllocator{}

	b := a.Malloc(2)
	if len(b) != 2 {
		t.Fatalf("Malloc(2) len = %v", len(b))
	}
	b[0] = 'a'

	b = a.Realloc(b, 4)
	if len(b) != 4 || b[0] != 'a' {
		t.Fatalf("Realloc = %q, want the original content and the new length", b)
	}

	b = a.Append(b, 'b')
	b = a.AppendString(b, "cd")
	if string(b) != "a\x00\x00\x00bcd" {
		t.Fatalf("Append/AppendString = %q", b)
	}
	a.Free(b)
}

func TestDefaultAllocatorDebugNoops(t *testing.T) {
	old := DefaultAllocator
	DefaultAllocator = &NativeAllocator{}
	defer func() { DefaultAllocator = old }()

	SetDebug(true)
	SetDebug(false)
	LogDebugInfo()
}
