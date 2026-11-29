package binco_test

import (
	"bytes"
	"errors"
	"os/exec"
	"testing"

	"github.com/malivvan/binco"
	"github.com/malivvan/binco/varint"
)

type selfEncoded struct{ v int }

func (m selfEncoded) MarshalBinco(bs []byte) (n int) { return varint.Int.Marshal(m.v, bs) }
func (m selfEncoded) SizeBinco() (size int)          { return varint.Int.Size(m.v) }

type selfEncodedTyped struct{ v int }

func (m selfEncodedTyped) MarshalTypedBinco(bs []byte) (n int) {
	n = varint.Int.Marshal(m.v, bs)
	return
}
func (m selfEncodedTyped) SizeTypedBinco() (size int) { return varint.Int.Size(m.v) }

// TestAppendMarshal covers the P4 append helpers for self-encoding values.
func TestAppendMarshal(t *testing.T) {
	dst := binco.AppendMarshal([]byte{0xAA}, selfEncoded{v: 300})
	if want := append([]byte{0xAA}, binco.Encode(varint.Int, 300)...); !bytes.Equal(dst, want) {
		t.Fatalf("AppendMarshal = %v, want %v", dst, want)
	}
	dst = binco.AppendMarshalTyped([]byte{0xAA}, selfEncodedTyped{v: 300})
	if want := append([]byte{0xAA}, binco.Encode(varint.Int, 300)...); !bytes.Equal(dst, want) {
		t.Fatalf("AppendMarshalTyped = %v, want %v", dst, want)
	}
}

// shortSerializer reports two bytes for every value but writes one. It is a
// broken codec, and the append helpers must refuse to trust it.
type shortSerializer struct{}

func (shortSerializer) Marshal(v int, bs []byte) (n int) {
	bs[0] = byte(v)
	return 1
}
func (shortSerializer) Unmarshal(bs []byte) (v int, n int, err error) { return int(bs[0]), 1, nil }
func (shortSerializer) Size(v int) (size int)                         { return 2 }
func (shortSerializer) Skip(bs []byte) (n int, err error)             { return 2, nil }

// shortMarshaller is the self-encoding counterpart of shortSerializer.
type shortMarshaller struct{}

func (shortMarshaller) MarshalBinco(bs []byte) (n int) { return 1 }
func (shortMarshaller) SizeBinco() (size int)          { return 2 }

type shortTypedMarshaller struct{}

func (shortTypedMarshaller) MarshalTypedBinco(bs []byte) (n int) { return 1 }
func (shortTypedMarshaller) SizeTypedBinco() (size int)          { return 2 }

// TestAppendEncode checks the serializer flavour of the append helper.
func TestAppendEncode(t *testing.T) {
	dst := binco.AppendEncode([]byte{0xAA}, varint.Int, 300)
	if want := append([]byte{0xAA}, binco.Encode(varint.Int, 300)...); !bytes.Equal(dst, want) {
		t.Fatalf("AppendEncode = %v, want %v", dst, want)
	}
}

// TestAppendRejectsInconsistentSize checks that a codec which writes a different
// number of bytes than it reported is reported instead of leaving zero padding.
func TestAppendRejectsInconsistentSize(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func()
	}{
		{"AppendEncode", func() { binco.AppendEncode(nil, shortSerializer{}, 1) }},
		{"AppendMarshal", func() { binco.AppendMarshal(nil, shortMarshaller{}) }},
		{"AppendMarshalTyped", func() { binco.AppendMarshalTyped(nil, shortTypedMarshaller{}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				err, ok := recover().(error)
				if !ok || !errors.Is(err, binco.ErrWrongSize) {
					t.Fatalf("panic value %v, want ErrWrongSize", err)
				}
			}()
			tc.call()
		})
	}
}

type shortCodec struct{}

func (shortCodec) Marshal(int, []byte) int            { return 1 }
func (shortCodec) Unmarshal([]byte) (int, int, error) { return 0, 1, nil }
func (shortCodec) Size(int) int                       { return 2 }
func (shortCodec) Skip([]byte) (int, error)           { return 1, nil }

type shortMarshallerContract struct{}

func (shortMarshallerContract) MarshalBinco(bs []byte) int { return 1 }
func (shortMarshallerContract) SizeBinco() int             { return 2 }

func TestConvenienceEncodersRejectWrongSize(t *testing.T) {
	cases := map[string]func(){
		"Encode":  func() { binco.Encode(shortCodec{}, 1) },
		"Marshal": func() { binco.Marshal(shortMarshallerContract{}) },
	}
	for name, fn := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if err, ok := recover().(error); !ok || !errors.Is(err, binco.ErrWrongSize) {
					t.Fatalf("panic = %v, want ErrWrongSize", recover())
				}
			}()
			fn()
		})
	}
}

func TestBudgetAccounting(t *testing.T) {
	b := binco.NewBudget(5, 2)
	if b.Bytes() != 0 || b.Elems() != 0 {
		t.Fatal("a new budget is not empty")
	}
	if err := b.AddBytes(5); err != nil {
		t.Fatalf("AddBytes exact: %v", err)
	}
	if err := b.AddBytes(1); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("AddBytes over = %v", err)
	}
	if err := b.AddElems(2); err != nil {
		t.Fatalf("AddElems exact: %v", err)
	}
	if err := b.AddElems(1); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("AddElems over = %v", err)
	}
	if err := b.AddBytes(-1); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("AddBytes negative = %v", err)
	}
	if err := b.AddElems(-1); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("AddElems negative = %v", err)
	}
	b.Reset()
	if b.Bytes() != 0 || b.Elems() != 0 {
		t.Fatal("Reset did not clear the totals")
	}
	// Unlimited and nil budgets accept every amount.
	unlimited := binco.NewBudget(0, 0)
	if unlimited.AddBytes(1<<20) != nil || unlimited.AddElems(1<<20) != nil {
		t.Fatal("unlimited budget rejected a value")
	}
	var nilBudget *binco.Budget
	if nilBudget.AddBytes(1) != nil || nilBudget.AddElems(1) != nil ||
		nilBudget.Bytes() != 0 || nilBudget.Elems() != 0 {
		t.Fatal("nil budget is not a no-op")
	}
	nilBudget.Reset()
}

func TestBudgetHelpers(t *testing.T) {
	bs := make([]byte, 4)
	b := binco.NewBudget(4, 1)
	if err := binco.CheckLengthBudget(bs, 0, 4, b); err != nil {
		t.Fatalf("CheckLengthBudget: %v", err)
	}
	if err := binco.CheckLengthBudget(bs, 0, 5, b); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("CheckLengthBudget short = %v", err)
	}
	if err := binco.CheckLengthBudget(bs, 0, -1, b); !errors.Is(err, binco.ErrNegativeLength) {
		t.Fatalf("CheckLengthBudget negative = %v", err)
	}
	b = binco.NewBudget(0, 2)
	if err := binco.CheckLengthElemBudget(bs, 0, 2, 2, b); err != nil {
		t.Fatalf("CheckLengthElemBudget: %v", err)
	}
	if err := binco.CheckLengthElemBudget(bs, 0, 3, 2, b); !errors.Is(err, binco.ErrTruncated) {
		t.Fatalf("CheckLengthElemBudget short = %v", err)
	}
	b = binco.NewBudget(0, 1)
	if err := binco.CheckLengthElemBudget(bs, 0, 2, 2, b); !errors.Is(err, binco.ErrBudgetExceeded) {
		t.Fatalf("CheckLengthElemBudget over = %v", err)
	}
}

type budgetSerializer struct {
	unmarshalCalls int
	skipCalls      int
}

func (s *budgetSerializer) Marshal(v int, bs []byte) int { return varint.Int.Marshal(v, bs) }
func (s *budgetSerializer) Unmarshal(bs []byte) (int, int, error) {
	return s.UnmarshalBudget(bs, nil)
}
func (s *budgetSerializer) Size(v int) int { return varint.Int.Size(v) }
func (s *budgetSerializer) Skip(bs []byte) (int, error) {
	return s.SkipBudget(bs, nil)
}
func (s *budgetSerializer) UnmarshalBudget(bs []byte, b *binco.Budget) (int, int, error) {
	s.unmarshalCalls++
	if err := b.AddBytes(1); err != nil {
		return 0, 0, err
	}
	return varint.Int.Unmarshal(bs)
}
func (s *budgetSerializer) SkipBudget(bs []byte, b *binco.Budget) (int, error) {
	s.skipCalls++
	if err := b.AddBytes(1); err != nil {
		return 0, err
	}
	return varint.Int.Skip(bs)
}

func TestBudgetHelpersDispatch(t *testing.T) {
	buf := make([]byte, varint.Int.Size(7))
	varint.Int.Marshal(7, buf)
	bs := buf
	s := &budgetSerializer{}
	if v, n, err := binco.UnmarshalBudget(s, bs, binco.NewBudget(1, 0)); err != nil || v != 7 || n != len(bs) {
		t.Fatalf("UnmarshalBudget = (%d, %d, %v)", v, n, err)
	}
	if s.unmarshalCalls != 1 {
		t.Fatalf("UnmarshalBudget calls = %d", s.unmarshalCalls)
	}
	if _, err := binco.SkipBudget(s, bs, binco.NewBudget(1, 0)); err != nil || s.skipCalls != 1 {
		t.Fatalf("SkipBudget = %v, calls %d", err, s.skipCalls)
	}
	if _, err := binco.DecodeBudget(s, bs, binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("DecodeBudget: %v", err)
	}
	if _, _, err := binco.UnmarshalBudget(varint.Int, bs, binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("fallback UnmarshalBudget: %v", err)
	}
	if _, err := binco.SkipBudget(varint.Int, bs, binco.NewBudget(0, 0)); err != nil {
		t.Fatalf("fallback SkipBudget: %v", err)
	}
	if _, _, err := binco.UnmarshalBudget(s, bs, binco.NewBudget(0, 1)); err != nil {
		t.Fatalf("budget without byte limit: %v", err)
	}
}

func TestDepthCounter(t *testing.T) {
	var d binco.Depth
	if err := d.Enter(); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	d.Leave()
	d.Reset()
	for range binco.MaxDepth {
		if err := d.Enter(); err != nil {
			t.Fatalf("Enter: %v", err)
		}
	}
	if err := d.Enter(); !errors.Is(err, binco.ErrTooDeep) {
		t.Fatalf("Enter over limit = %v", err)
	}
	d.Leave()
	d.Reset()
	if err := d.Enter(); err != nil {
		t.Fatalf("Enter after Reset: %v", err)
	}
}

func TestDepthCounterType(t *testing.T) {
	var d binco.DepthCounter
	if err := d.Enter(); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	d.Leave()
	for range binco.MaxPointerDepth {
		if err := d.Enter(); err != nil {
			t.Fatalf("Enter: %v", err)
		}
	}
	if err := d.Enter(); !errors.Is(err, binco.ErrTooDeep) {
		t.Fatalf("Enter over limit = %v", err)
	}
	d.Leave()
}

func TestToolingCommands(t *testing.T) {
	if testing.Short() {
		t.Skip("tooling commands run the go tool")
	}
	for _, command := range []string{"doc-check", "examples"} {
		cmd := exec.Command("go", "run", "main.go", command)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", command, err, out)
		}
	}
}
