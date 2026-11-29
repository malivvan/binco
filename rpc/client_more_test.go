package rpc

import "testing"

func TestParseAndApplySharedResult(t *testing.T) {
	c := &Client{Handler: NewHandler()}

	data := ValueToBytes("hello")
	if result, err := c.parseSharedResult(data, nil); result != nil || err != nil {
		t.Fatalf("parseSharedResult(nil) = %v, %v", result, err)
	}

	var s string
	result, err := c.parseSharedResult(data, &s)
	if err != nil || s != "hello" || result == nil {
		t.Fatalf("parseSharedResult(*string) = %v, %q, %v", result, s, err)
	}

	var b []byte
	if err := c.applySharedResult(result, data, &b); err != nil || string(b) != "hello" {
		t.Fatalf("applySharedResult(*[]byte) = %q, %v", b, err)
	}
	if err := c.applySharedResult(nil, data, &b); err != nil || string(b) != "hello" {
		t.Fatalf("applySharedResult(nil) = %q, %v", b, err)
	}

	intData := ValueToBytes(42)
	var n int
	if err := c.applySharedResult(nil, intData, &n); err != nil || n != 42 {
		t.Fatalf("applySharedResult(*int) = %v, %v", n, err)
	}
	if _, err := c.parseSharedResult(intData, 7); err == nil {
		t.Fatal("parseSharedResult with a non-pointer destination should fail")
	}
	if err := c.applySharedResult(nil, intData, 7); err == nil {
		t.Fatal("applySharedResult with a non-pointer destination should fail")
	}
}

func TestClientPoolGetNegative(t *testing.T) {
	pool := &ClientPool{size: 2, clients: []*Client{{}, {}}}
	if got := pool.Get(-1); got != pool.clients[0] {
		t.Fatal("Get(-1) should clamp to the first client")
	}
	if pool.Next() == nil {
		t.Fatal("Next on a non-empty pool should return a client")
	}
}
