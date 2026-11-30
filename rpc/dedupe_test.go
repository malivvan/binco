package rpc

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/malivvan/binco/pkg/wire"
	wpkgcodec "github.com/malivvan/binco/pkg/wire/codec"
)

const (
	methodDedupe       = "/dedupe"
	methodDedupeKey    = "/dedupekey"
	methodDedupeCtx    = "/dedupectx"
	methodDedupeAsc    = "/dedupeasync"
	methodDedupeStruct = "/dedupestruct"
)

type dedupeReq struct {
	ID int
}

func (r dedupeReq) MarshalBinco(w wire.Writer) (n int, err error) {
	return wpkgcodec.Varint.Int.Marshal(r.ID, w)
}

func (r dedupeReq) SizeBinco() int {
	return wpkgcodec.Varint.Int.Size(r.ID)
}

func (r *dedupeReq) UnmarshalBinco(rd wire.Reader) (n int, err error) {
	id, n, err := wpkgcodec.Varint.Int.Unmarshal(rd)
	r.ID = id
	return n, err
}

// String makes dedupeReq a fmt.Stringer so the default dedupe key func can
// derive a key from it.
func (r *dedupeReq) String() string {
	return fmt.Sprintf("dedupeReq:%d", r.ID)
}

// dedupeResp is a struct response used to exercise the struct-decode dedupe
// path(where the decode-once optimization matters most).
type dedupeResp struct {
	ID   int
	Name string
	Tags []string
}

// sfTags is the binco wire serializer of dedupeResp.Tags.
var sfTags = wpkgcodec.NewSliceSerializer(wpkgcodec.Values.String, nil)

func (r dedupeResp) MarshalBinco(w wire.Writer) (n int, err error) {
	n1, err := wpkgcodec.Varint.Int.Marshal(r.ID, w)
	if err != nil {
		return n1, err
	}
	n2, err := wpkgcodec.Values.String.Marshal(r.Name, w)
	if err != nil {
		return n1 + n2, err
	}
	n3, err := sfTags.Marshal(r.Tags, w)
	return n1 + n2 + n3, err
}

func (r dedupeResp) SizeBinco() int {
	return wpkgcodec.Varint.Int.Size(r.ID) + wpkgcodec.Values.String.Size(r.Name) + sfTags.Size(r.Tags)
}

func (r *dedupeResp) UnmarshalBinco(rd wire.Reader) (n int, err error) {
	id, n1, err := wpkgcodec.Varint.Int.Unmarshal(rd)
	if err != nil {
		return n1, err
	}
	name, n2, err := wpkgcodec.Values.String.Unmarshal(rd)
	if err != nil {
		return n1 + n2, err
	}
	tags, n3, err := sfTags.Unmarshal(rd)
	r.ID, r.Name, r.Tags = id, name, tags
	return n1 + n2 + n3, err
}

// newDedupeServer starts a server on an ephemeral port that counts how
// many times each method is actually invoked and echoes a per-method response
// after a small delay(so concurrent Calls overlap and can be de-duplicated). It
// returns the server address.
func newDedupeServer(t *testing.T, hits *int32) string {
	_, addr := startServer(t, func(h Handler) {
		echo := func(ctx *Request) {
			atomic.AddInt32(hits, 1)
			var req dedupeReq
			_ = ctx.Bind(&req)
			time.Sleep(time.Second / 10)
			_ = ctx.Write(fmt.Sprintf("resp:%d", req.ID))
		}
		for _, m := range []string{methodDedupe, methodDedupeKey, methodDedupeCtx, methodDedupeAsc} {
			h.Handle(m, echo, true)
		}
		h.Handle(methodDedupeStruct, func(ctx *Request) {
			atomic.AddInt32(hits, 1)
			var req dedupeReq
			_ = ctx.Bind(&req)
			time.Sleep(time.Second / 10)
			_ = ctx.Write(&dedupeResp{ID: req.ID, Name: fmt.Sprintf("name-%d", req.ID), Tags: []string{"a", "b"}})
		}, true)
	})
	return addr
}

// newDedupeClient connects a Client using handler to addr, and stops it
// at the end of the test.
func newDedupeClient(t *testing.T, addr string, handler Handler) *Client {
	c, err := NewClient(tcpDialer(addr), handler)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	t.Cleanup(c.Stop)
	return c
}

func TestClient_DedupeDefaultKey(t *testing.T) {
	var hits int32
	addr := newDedupeServer(t, &hits)

	handler := DefaultHandler.Clone()
	handler.Dedupe(methodDedupe)

	c := newDedupeClient(t, addr, handler)

	const n = 20
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			req := &dedupeReq{ID: 1}
			var rsp string
			if err := c.Call(methodDedupe, req, &rsp, time.Second*3); err != nil {
				t.Errorf("Call error: %v", err)
				return
			}
			if rsp != "resp:1" {
				t.Errorf("unexpected rsp %q, want %q", rsp, "resp:1")
			}
		}()
	}
	wg.Wait()

	// All n concurrent Calls share the same key, so the server should be hit
	// far fewer than n times(ideally once, allow a little slack for timing).
	if got := atomic.LoadInt32(&hits); got >= n {
		t.Fatalf("dedupe did not de-duplicate: server hits=%v, want < %v", got, n)
	}
}

func TestClient_DedupeCustomKey(t *testing.T) {
	var hits int32
	addr := newDedupeServer(t, &hits)

	handler := DefaultHandler.Clone()
	// Key by the request ID; two distinct IDs must not be de-duplicated.
	handler.Dedupe(methodDedupeKey, func(req interface{}) string {
		return fmt.Sprintf("%d", req.(*dedupeReq).ID)
	})

	c := newDedupeClient(t, addr, handler)

	const groups = 2
	const perGroup = 10
	var wg sync.WaitGroup
	wg.Add(groups * perGroup)
	for g := 0; g < groups; g++ {
		id := g + 1
		for i := 0; i < perGroup; i++ {
			go func() {
				defer wg.Done()
				req := &dedupeReq{ID: id}
				var rsp string
				if err := c.Call(methodDedupeKey, req, &rsp, time.Second*3); err != nil {
					t.Errorf("Call error: %v", err)
					return
				}
				if want := fmt.Sprintf("resp:%d", id); rsp != want {
					t.Errorf("unexpected rsp %q, want %q", rsp, want)
				}
			}()
		}
	}
	wg.Wait()

	// Two distinct keys => at least 2 real requests, but far fewer than the
	// total number of concurrent callers.
	got := atomic.LoadInt32(&hits)
	if got < groups {
		t.Fatalf("expected at least %v server hits(one per key), got %v", groups, got)
	}
	if got >= groups*perGroup {
		t.Fatalf("dedupe did not de-duplicate: server hits=%v, want < %v", got, groups*perGroup)
	}
}

func TestClient_DedupeCallContext(t *testing.T) {
	var hits int32
	addr := newDedupeServer(t, &hits)

	handler := DefaultHandler.Clone()
	handler.Dedupe(methodDedupeCtx)

	c := newDedupeClient(t, addr, handler)

	const n = 20
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
			defer cancel()
			req := &dedupeReq{ID: 1}
			var rsp string
			if err := c.CallContext(ctx, methodDedupeCtx, req, &rsp); err != nil {
				t.Errorf("CallContext error: %v", err)
				return
			}
			if rsp != "resp:1" {
				t.Errorf("unexpected rsp %q, want %q", rsp, "resp:1")
			}
		}()
	}
	wg.Wait()

	if got := atomic.LoadInt32(&hits); got >= n {
		t.Fatalf("dedupe did not de-duplicate CallContext: server hits=%v, want < %v", got, n)
	}
}

func TestClient_DedupeCallAsync(t *testing.T) {
	var hits int32
	addr := newDedupeServer(t, &hits)

	handler := DefaultHandler.Clone()
	handler.Dedupe(methodDedupeAsc)

	c := newDedupeClient(t, addr, handler)

	const n = 20
	var (
		wg     sync.WaitGroup
		okCnt  int32
		errCnt int32
	)
	wg.Add(n)
	for i := 0; i < n; i++ {
		req := &dedupeReq{ID: 1}
		err := c.CallAsync(methodDedupeAsc, req, func(ctx *Request, err error) {
			defer wg.Done()
			if err != nil {
				atomic.AddInt32(&errCnt, 1)
				return
			}
			var rsp string
			if err := ctx.Bind(&rsp); err != nil {
				atomic.AddInt32(&errCnt, 1)
				return
			}
			if rsp != "resp:1" {
				t.Errorf("unexpected rsp %q, want %q", rsp, "resp:1")
				atomic.AddInt32(&errCnt, 1)
				return
			}
			atomic.AddInt32(&okCnt, 1)
		}, time.Second*3)
		if err != nil {
			wg.Done()
			t.Fatalf("CallAsync error: %v", err)
		}
	}
	wg.Wait()

	// Every caller's handler must fire exactly once with the shared response.
	if got := atomic.LoadInt32(&okCnt); got != n {
		t.Fatalf("CallAsync dedupe: %v handlers succeeded, want %v (errs=%v)", got, n, atomic.LoadInt32(&errCnt))
	}
	// But only a few real requests should have reached the server.
	if got := atomic.LoadInt32(&hits); got >= n {
		t.Fatalf("dedupe did not de-duplicate CallAsync: server hits=%v, want < %v", got, n)
	}
}

// TestClient_DedupeCallAsyncPooled exercises the async fan-out with
// message pooling enabled on the client, so the leader's response Request is
// recycled right after its handler returns. Followers are dispatched via
// AsyncExecute and must still Bind the response correctly from the standalone
// clone(not the recycled Request).
func TestClient_DedupeCallAsyncPooled(t *testing.T) {
	var hits int32
	addr := newDedupeServer(t, &hits)

	handler := DefaultHandler.Clone()
	handler.EnablePool(true)
	handler.Dedupe(methodDedupeStruct)

	c := newDedupeClient(t, addr, handler)

	const n = 30
	var (
		wg     sync.WaitGroup
		okCnt  int32
		errCnt int32
	)
	wg.Add(n)
	for i := 0; i < n; i++ {
		req := &dedupeReq{ID: 1}
		err := c.CallAsync(methodDedupeStruct, req, func(ctx *Request, err error) {
			defer wg.Done()
			if err != nil {
				atomic.AddInt32(&errCnt, 1)
				return
			}
			var rsp dedupeResp
			if err := ctx.Bind(&rsp); err != nil {
				atomic.AddInt32(&errCnt, 1)
				return
			}
			if rsp.ID != 1 || rsp.Name != "name-1" || len(rsp.Tags) != 2 {
				t.Errorf("unexpected rsp %+v", rsp)
				atomic.AddInt32(&errCnt, 1)
				return
			}
			atomic.AddInt32(&okCnt, 1)
		}, time.Second*3)
		if err != nil {
			wg.Done()
			t.Fatalf("CallAsync error: %v", err)
		}
	}
	wg.Wait()

	if got := atomic.LoadInt32(&okCnt); got != n {
		t.Fatalf("pooled CallAsync dedupe: %v handlers succeeded, want %v (errs=%v)", got, n, atomic.LoadInt32(&errCnt))
	}
	if got := atomic.LoadInt32(&hits); got >= n {
		t.Fatalf("dedupe did not de-duplicate pooled CallAsync: server hits=%v, want < %v", got, n)
	}
}

func TestClient_DedupeStructResult(t *testing.T) {
	var hits int32
	addr := newDedupeServer(t, &hits)

	handler := DefaultHandler.Clone()
	handler.Dedupe(methodDedupeStruct)

	c := newDedupeClient(t, addr, handler)

	const n = 20
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			req := &dedupeReq{ID: 1}
			// Each caller decodes into its own rsp; the leader decodes once and
			// followers copy the shared result.
			var rsp dedupeResp
			if err := c.Call(methodDedupeStruct, req, &rsp, time.Second*3); err != nil {
				t.Errorf("Call error: %v", err)
				return
			}
			if rsp.ID != 1 || rsp.Name != "name-1" || len(rsp.Tags) != 2 || rsp.Tags[0] != "a" || rsp.Tags[1] != "b" {
				t.Errorf("unexpected rsp %+v", rsp)
			}
		}()
	}
	wg.Wait()

	// All n concurrent Calls shared one request(and one decode).
	if got := atomic.LoadInt32(&hits); got >= n {
		t.Fatalf("dedupe did not de-duplicate struct result: server hits=%v, want < %v", got, n)
	}
}

func TestHandler_DedupeKey(t *testing.T) {
	h := NewHandler()

	if _, ok := h.DedupeKey("/x", &dedupeReq{ID: 1}); ok {
		t.Fatal("DedupeKey should report not-enabled before Dedupe is called")
	}

	// Default key uses fmt.Stringer.
	h.Dedupe("/x")
	if key, ok := h.DedupeKey("/x", &dedupeReq{ID: 7}); !ok || key != "dedupeReq:7" {
		t.Fatalf("default key = (%q, %v), want (%q, true)", key, ok, "dedupeReq:7")
	}

	// Custom key func takes precedence.
	h.Dedupe("/y", func(req interface{}) string {
		return "custom"
	})
	if key, ok := h.DedupeKey("/y", &dedupeReq{ID: 7}); !ok || key != "custom" {
		t.Fatalf("custom key = (%q, %v), want (%q, true)", key, ok, "custom")
	}
}
