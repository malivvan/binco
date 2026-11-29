// Copyright 2020 lesismal. All rights reserved.
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package util

import (
	"bytes"
	"errors"
	"testing"

	"github.com/malivvan/binco/rpc/log"
	"github.com/malivvan/binco/stream"
	svalues "github.com/malivvan/binco/stream/values"
	svarint "github.com/malivvan/binco/stream/varint"
)

func init() {
	log.SetLevel(log.LevelNone)
}

type payload struct {
	A int
	B string
}

func (p payload) MarshalBinco(w stream.Writer) (n int, err error) {
	n1, err := svarint.Int.Marshal(p.A, w)
	if err != nil {
		return n1, err
	}
	n2, err := svalues.String.Marshal(p.B, w)
	return n1 + n2, err
}

func (p payload) SizeBinco() int {
	return svarint.Int.Size(p.A) + svalues.String.Size(p.B)
}

func (p *payload) UnmarshalBinco(r stream.Reader) (n int, err error) {
	a, n1, err := svarint.Int.Unmarshal(r)
	if err != nil {
		return n1, err
	}
	b, n2, err := svalues.String.Unmarshal(r)
	p.A, p.B = a, b
	return n1 + n2, err
}

func TestStrBytes(t *testing.T) {
	if b := StrToBytes("hello"); string(b) != "hello" || len(b) != 5 || cap(b) != 5 {
		t.Fatalf("StrToBytes = %q", b)
	}
	if s := BytesToStr([]byte("hello")); s != "hello" {
		t.Fatalf("BytesToStr = %q", s)
	}
	if b := StrToBytes(""); len(b) != 0 {
		t.Fatalf("StrToBytes(\"\") = %q", b)
	}
}

func TestSafe(t *testing.T) {
	ran := false
	Safe(func() { ran = true })
	if !ran {
		t.Fatal("Safe should call f")
	}
	// A panic is recovered.
	Safe(func() { panic("boom") })
}

func TestAdapters(t *testing.T) {
	data := ValueToBytes(NewMarshaler(svarint.Int, 7))
	var n int
	if err := BytesToValue(data, NewUnmarshaler(svarint.Int, &n)); err != nil || n != 7 {
		t.Fatalf("adapter round trip = %v, %v", n, err)
	}
	if err := BytesToValue(data, NewUnmarshaler(svarint.Int, nil)); err != nil {
		t.Fatalf("adapter without a destination = %v", err)
	}
}

func TestValueToBytes(t *testing.T) {
	bs := []byte("bytes")
	s := "string"
	err := errors.New("error")

	for _, tc := range []struct {
		name  string
		v     interface{}
		want  string
		owned bool
	}{
		{"nil", nil, "", true},
		{"[]byte", bs, "bytes", false},
		{"*[]byte", &bs, "bytes", false},
		{"string", s, "string", true},
		{"*string", &s, "string", true},
		{"error", err, "error", true},
		{"*error", &err, "error", true},
		{"int", 1, "\x02", true},
		{"bool", true, "\x01", true},
		{"struct", &payload{A: 1, B: "b"}, "\x02\x01b", true},
	} {
		if got := ValueToBytes(tc.v); string(got) != tc.want {
			t.Fatalf("ValueToBytes(%s) = %q, want %q", tc.name, got, tc.want)
		}
		got, owned := ValueToBytesOwned(tc.v)
		if string(got) != tc.want || owned != tc.owned {
			t.Fatalf("ValueToBytesOwned(%s) = %q, %v, want %q, %v", tc.name, got, owned, tc.want, tc.owned)
		}
	}

	// []byte is returned without copying.
	if got := ValueToBytes(bs); &got[0] != &bs[0] {
		t.Fatal("ValueToBytes should not copy a []byte")
	}

	// A value without a binco stream marshaller encodes as nil.
	if got := ValueToBytes(make(chan int)); got != nil {
		t.Fatalf("ValueToBytes of an unencodable value = %q", got)
	}
	if got, owned := ValueToBytesOwned(make(chan int)); got != nil || !owned {
		t.Fatalf("ValueToBytesOwned of an unencodable value = %q, %v", got, owned)
	}
}

func TestBytesToValue(t *testing.T) {
	data := []byte("\x02\x01b")

	var b []byte
	if err := BytesToValue(data, &b); err != nil || !bytes.Equal(b, data) {
		t.Fatalf("BytesToValue(*[]byte) = %v, %q", err, b)
	}
	b[0] = 'X'
	if data[0] != 0x02 {
		t.Fatal("BytesToValue should copy into *[]byte")
	}

	var s string
	if err := BytesToValue(data, &s); err != nil || s != string(data) {
		t.Fatalf("BytesToValue(*string) = %v, %q", err, s)
	}
	var e error
	if err := BytesToValue([]byte("oops"), &e); err != nil || e == nil || e.Error() != "oops" {
		t.Fatalf("BytesToValue(*error) = %v, %v", err, e)
	}
	var p payload
	if err := BytesToValue(data, &p); err != nil || p != (payload{A: 1, B: "b"}) {
		t.Fatalf("BytesToValue(struct) = %v, %+v", err, p)
	}
	var n int
	if err := BytesToValue([]byte("\x02"), &n); err != nil || n != 1 {
		t.Fatalf("BytesToValue(*int) = %v, %v", err, n)
	}
	if err := BytesToValue(data, nil); err != nil {
		t.Fatalf("BytesToValue(nil) = %v", err)
	}
	if err := BytesToValue(data, &n); err == nil {
		t.Fatal("BytesToValue with trailing bytes should fail")
	}
	if err := BytesToValue(data, &struct{ X int }{}); err == nil {
		t.Fatal("BytesToValue without an Unmarshaler should fail")
	}
}
