package rpc

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/malivvan/binco/stream"
	svalues "github.com/malivvan/binco/stream/values"
	svarint "github.com/malivvan/binco/stream/varint"
)

// Routes of the echo server, see startEchoServer.
const (
	routeEcho       = "/echo"
	routeEchoBytes  = "/echo/bytes"
	routeEchoStruct = "/echo/struct"
	routeError      = "/error"
	routeErrorValue = "/error/value"
	routeSleep      = "/sleep"
	routeNotify     = "/notify"
	routeStream     = "/stream"
)

// A config sets up the Handlers of both sides of a connection.
type config struct {
	name  string
	setup func(h Handler)
}

// writeModes are the ways a Handler reads and writes messages.
var writeModes = []config{
	{"Sync", func(h Handler) { h.SetAsyncWrite(false) }},
	{"SyncUnbufferedRecv", func(h Handler) { h.SetAsyncWrite(false); h.SetBatchRecv(false) }},
	{"Async", func(h Handler) {}},
	{"AsyncNoBatch", func(h Handler) { h.SetBatchSend(false) }},
	{"AsyncBatchBuffer", func(h Handler) { h.SetSendBufferSize(64) }},
	{"Writev", func(h Handler) { h.SetAsyncWritev(true) }},
}

// variants are features orthogonal to the write mode.
var variants = []config{
	{"Plain", func(h Handler) {}},
	{"Coder", func(h Handler) { h.UseCoder(xorCoder{}) }},
	{"Pool", func(h Handler) { h.EnablePool(true) }},
	{"SyncResponse", func(h Handler) { h.SetAsyncResponse(false) }},
}

// forEachConfig runs f as a subtest for every write mode and variant.
func forEachConfig(t *testing.T, f func(t *testing.T, setup func(h Handler))) {
	for _, mode := range writeModes {
		for _, variant := range variants {
			mode, variant := mode, variant
			t.Run(mode.name+"/"+variant.name, func(t *testing.T) {
				f(t, func(h Handler) {
					mode.setup(h)
					variant.setup(h)
				})
			})
		}
	}
}

// echoServer is a Server with the echo routes.
type echoServer struct {
	*Server
	addr     string
	notified chan string
}

// startEchoServer starts a Server set up by setup, with the echo routes.
func startEchoServer(t *testing.T, setup func(h Handler)) *echoServer {
	es := &echoServer{notified: make(chan string, 1024)}
	es.Server, es.addr = startServer(t, func(h Handler) {
		if setup != nil {
			setup(h)
		}
		h.Handle(routeEcho, func(ctx *Request) {
			var s string
			if err := ctx.Bind(&s); err != nil {
				_ = ctx.Error(err)
				return
			}
			_ = ctx.Write(s)
		})
		h.Handle(routeEchoBytes, func(ctx *Request) {
			_ = ctx.Write(ctx.Body())
		})
		h.Handle(routeEchoStruct, func(ctx *Request) {
			var p payload
			if err := ctx.Bind(&p); err != nil {
				_ = ctx.Error(err)
				return
			}
			p.A++
			_ = ctx.Write(&p)
		})
		h.Handle(routeError, func(ctx *Request) {
			_ = ctx.Error("remote error")
		})
		h.Handle(routeErrorValue, func(ctx *Request) {
			_ = ctx.Write(errors.New("remote error value"))
		})
		h.Handle(routeSleep, func(ctx *Request) {
			time.Sleep(200 * time.Millisecond)
			_ = ctx.Write("late")
		}, true)
		h.Handle(routeNotify, func(ctx *Request) {
			var s string
			_ = ctx.Bind(&s)
			es.notified <- s
		})
		// Async so that the blocking Recv never runs on the read goroutine.
		h.HandleStream(routeStream, func(stream *Stream) {
			// Echo every message, then close when the peer does.
			for {
				var s string
				if err := stream.Recv(&s); err != nil {
					stream.CloseSend()
					return
				}
				_ = stream.Send(s)
			}
		}, true)
	})
	return es
}

func TestRPC(t *testing.T) {
	forEachConfig(t, func(t *testing.T, setup func(h Handler)) {
		es := startEchoServer(t, setup)
		c := dialClient(t, es.addr, setup)

		t.Run("CallString", func(t *testing.T) {
			var rsp string
			if err := c.Call(routeEcho, "hello", &rsp, time.Second); err != nil || rsp != "hello" {
				t.Fatalf("Call = %v, %q", err, rsp)
			}
			req := "hello ptr"
			if err := c.Call(routeEcho, &req, &rsp, time.Second); err != nil || rsp != req {
				t.Fatalf("Call(*string) = %v, %q", err, rsp)
			}
			// Message values are local and not sent.
			values := map[interface{}]interface{}{"k": "v"}
			if err := c.Call(routeEcho, "values", &rsp, time.Second, values); err != nil || rsp != "values" {
				t.Fatalf("Call with values = %v, %q", err, rsp)
			}
		})

		t.Run("CallBytes", func(t *testing.T) {
			var rsp []byte
			if err := c.Call(routeEchoBytes, []byte("bytes"), &rsp, time.Second); err != nil || string(rsp) != "bytes" {
				t.Fatalf("Call = %v, %q", err, rsp)
			}
			req := []byte("bytes ptr")
			if err := c.Call(routeEchoBytes, &req, &rsp, time.Second); err != nil || string(rsp) != "bytes ptr" {
				t.Fatalf("Call(*[]byte) = %v, %q", err, rsp)
			}
		})

		t.Run("CallStruct", func(t *testing.T) {
			var rsp payload
			if err := c.Call(routeEchoStruct, &payload{A: 1, B: "b"}, &rsp, time.Second); err != nil || rsp != (payload{A: 2, B: "b"}) {
				t.Fatalf("Call = %v, %+v", err, rsp)
			}
		})

		t.Run("CallNilRsp", func(t *testing.T) {
			if err := c.Call(routeEcho, "x", nil, time.Second); err != nil {
				t.Fatalf("Call = %v", err)
			}
		})

		t.Run("CallErrors", func(t *testing.T) {
			var rsp string
			if err := c.Call(routeError, "x", &rsp, time.Second); err == nil || err.Error() != "remote error" {
				t.Fatalf("Call(error) = %v", err)
			}
			if err := c.Call(routeErrorValue, "x", &rsp, time.Second); err == nil || err.Error() != "remote error value" {
				t.Fatalf("Call(error value) = %v", err)
			}
			if err := c.Call("/not/found", "x", &rsp, time.Second); err == nil || err.Error() != ErrMethodNotFound.Error() {
				t.Fatalf("Call(not found) = %v", err)
			}
			var p payload
			if err := c.Call(routeEcho, "x", &p, time.Second); err == nil {
				t.Fatal("Call decoding into a mismatched type should fail")
			}
		})

		t.Run("CallContext", func(t *testing.T) {
			var rsp string
			if err := c.CallContext(context.Background(), routeEcho, "ctx", &rsp); err != nil || rsp != "ctx" {
				t.Fatalf("CallContext = %v, %q", err, rsp)
			}
			if err := c.CallWith(context.Background(), routeEcho, "with", &rsp); err != nil || rsp != "with" {
				t.Fatalf("CallWith = %v, %q", err, rsp)
			}
		})

		t.Run("CallAsync", func(t *testing.T) {
			type result struct {
				data string
				err  error
			}
			done := make(chan result, 2)
			handler := func(ctx *Request, err error) {
				var s string
				if err == nil {
					err = ctx.Bind(&s)
				}
				done <- result{s, err}
			}
			if err := c.CallAsync(routeEcho, "async", handler, time.Second); err != nil {
				t.Fatalf("CallAsync = %v", err)
			}
			if r := recvWithin(t, done, "async response"); r.err != nil || r.data != "async" {
				t.Fatalf("async result = %+v", r)
			}
			if err := c.CallAsync(routeError, "x", handler, time.Second); err != nil {
				t.Fatalf("CallAsync = %v", err)
			}
			if r := recvWithin(t, done, "async error"); r.err == nil || r.err.Error() != "remote error" {
				t.Fatalf("async error result = %+v", r)
			}
		})

		t.Run("Notify", func(t *testing.T) {
			if err := c.Notify(routeNotify, "n1", time.Second); err != nil {
				t.Fatalf("Notify = %v", err)
			}
			if err := c.Notify(routeNotify, "n2", 0); err != nil {
				t.Fatalf("Notify(0) = %v", err)
			}
			if err := c.NotifyContext(context.Background(), routeNotify, "n3"); err != nil {
				t.Fatalf("NotifyContext = %v", err)
			}
			if err := c.NotifyWith(context.Background(), routeNotify, "n4"); err != nil {
				t.Fatalf("NotifyWith = %v", err)
			}
			// PushMsg sends a prepared message as is.
			if err := c.PushMsg(c.NewMessage(CmdNotify, routeNotify, "n5"), time.Second); err != nil {
				t.Fatalf("PushMsg = %v", err)
			}
			// Handlers may run concurrently, so the order is not kept.
			got := map[string]bool{}
			for i := 0; i < 5; i++ {
				got[recvWithin(t, es.notified, "notify")] = true
			}
			for _, want := range []string{"n1", "n2", "n3", "n4", "n5"} {
				if !got[want] {
					t.Fatalf("notified %v, missing %q", got, want)
				}
			}
		})

		t.Run("Stream", func(t *testing.T) {
			stream := c.NewStream(routeStream)
			for _, s := range []string{"s1", "s2", "s3"} {
				if err := stream.Send(s); err != nil {
					t.Fatalf("Send = %v", err)
				}
				var got string
				if err := stream.Recv(&got); err != nil || got != s {
					t.Fatalf("Recv = %v, %q, want %q", err, got, s)
				}
			}
			if err := stream.SendAndClose("last"); err != nil {
				t.Fatalf("SendAndClose = %v", err)
			}
			var got string
			if err := stream.Recv(&got); err != nil || got != "last" {
				t.Fatalf("Recv = %v, %q", err, got)
			}
			if err := stream.Recv(&got); err == nil {
				t.Fatal("Recv after the peer closed should fail")
			}
		})

		t.Run("Concurrent", func(t *testing.T) {
			var wg sync.WaitGroup
			for i := 0; i < 20; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					req := payload{A: i, B: "concurrent"}
					var rsp payload
					if err := c.Call(routeEchoStruct, &req, &rsp, 2*time.Second); err != nil || rsp.A != i+1 {
						t.Errorf("Call %v = %v, %+v", i, err, rsp)
					}
				}(i)
			}
			wg.Wait()
		})
	})
}

func TestRPC_ServerToClient(t *testing.T) {
	// A server-role Client can call the client-role one on the same conn.
	forEachConfig(t, func(t *testing.T, setup func(h Handler)) {
		svrClients := make(chan *Client, 1)
		_, addr := startServer(t, func(h Handler) {
			setup(h)
			h.HandleConnected(func(c *Client) { svrClients <- c })
		})
		dialClient(t, addr, func(h Handler) {
			setup(h)
			h.Handle(routeEcho, func(ctx *Request) {
				var s string
				_ = ctx.Bind(&s)
				_ = ctx.Write("client:" + s)
			})
		})
		sc := recvWithin(t, svrClients, "server-side client")

		var rsp string
		if err := sc.Call(routeEcho, "hi", &rsp, time.Second); err != nil || rsp != "client:hi" {
			t.Fatalf("server Call = %v, %q", err, rsp)
		}
	})
}

func TestRPC_Timeout(t *testing.T) {
	for _, mode := range writeModes {
		mode := mode
		t.Run(mode.name, func(t *testing.T) {
			es := startEchoServer(t, mode.setup)
			var missed int32
			var mu sync.Mutex
			c := dialClient(t, es.addr, func(h Handler) {
				mode.setup(h)
				h.HandleSessionMiss(func(c *Client, m *Message) {
					mu.Lock()
					missed++
					mu.Unlock()
				})
			})

			var rsp string
			if err := c.Call(routeSleep, "x", &rsp, 20*time.Millisecond); err != ErrClientTimeout {
				t.Fatalf("Call = %v, want ErrClientTimeout", err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
			defer cancel()
			if err := c.CallContext(ctx, routeSleep, "x", &rsp); err != ErrClientTimeout {
				t.Fatalf("CallContext = %v, want ErrClientTimeout", err)
			}

			done := make(chan error, 1)
			if err := c.CallAsync(routeSleep, "x", func(ctx *Request, err error) {
				if ctx != nil {
					t.Errorf("ctx should be nil on timeout")
				}
				done <- err
			}, 20*time.Millisecond); err != nil {
				t.Fatalf("CallAsync = %v", err)
			}
			if err := recvWithin(t, done, "async timeout"); err != ErrTimeout {
				t.Fatalf("async err = %v, want ErrTimeout", err)
			}

			// The late responses arrive after their calls are gone.
			waitFor(t, "session misses", func() bool {
				mu.Lock()
				defer mu.Unlock()
				return missed == 3
			})
			// The async handler is not called again for the late response.
			assertNoRecv(t, done, 50*time.Millisecond, "second async callback")
		})
	}
}

// waitTimeout bounds every wait in the tests, so that a bug fails the test
// instead of hanging it.
const waitTimeout = 3 * time.Second

func TestMain(m *testing.M) {
	// The library logs every connect, disconnect and dropped message; keep
	// the test output readable.
	SetLevel(LevelNone)
	os.Exit(m.Run())
}

// waitFor polls cond until it returns true, failing the test after
// waitTimeout.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitTimeout)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// recvWithin receives a value from ch, failing the test after waitTimeout.
func recvWithin[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(waitTimeout):
		t.Fatalf("timed out waiting for %s", what)
	}
	var zero T
	return zero
}

// assertNoRecv fails the test if ch yields a value within d.
func assertNoRecv[T any](t *testing.T, ch <-chan T, d time.Duration, what string) {
	t.Helper()
	select {
	case v := <-ch:
		t.Fatalf("unexpected %s: %v", what, v)
	case <-time.After(d):
	}
}

// mustPanic fails the test if f does not panic.
func mustPanic(t *testing.T, what string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatalf("%s: expected panic", what)
		}
	}()
	f()
}

// withDefaultHandler runs f with DefaultHandler replaced by a fresh Handler,
// restoring the original afterwards.
func withDefaultHandler(t *testing.T, f func(h Handler)) {
	t.Helper()
	old := DefaultHandler
	h := NewHandler()
	SetHandler(h)
	defer SetHandler(old)
	f(h)
}

// startServer starts a Server on an ephemeral port with its Handler set up by
// setup, and stops it at the end of the test. The accept loop is running when
// it returns.
func startServer(t *testing.T, setup func(h Handler)) (*Server, string) {
	t.Helper()
	s := NewServer()
	if setup != nil {
		setup(s.Handler)
	}
	return s, serve(t, s)
}

// serve serves s on an ephemeral port until the end of the test, and returns
// the address. The accept loop is running when it returns.
func serve(t *testing.T, s *Server) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = s.Serve(ln)
	}()
	waitFor(t, "server running", s.isRunning)
	t.Cleanup(func() {
		_ = s.Stop()
		<-done
	})
	return ln.Addr().String()
}

// clientRunning reads c.running under its lock.
func clientRunning(c *Client) bool {
	c.mux.Lock()
	defer c.mux.Unlock()
	return c.running.Load()
}

// tcpDialer returns a DialerFunc for addr.
func tcpDialer(addr string) DialerFunc {
	return func() (net.Conn, error) {
		return net.DialTimeout("tcp", addr, time.Second)
	}
}

// dialClient creates a client-role Client connected to addr, with a new
// Handler set up by setup, and stops it at the end of the test. Create it after
// the server so that it is stopped first and does not try to reconnect.
func dialClient(t *testing.T, addr string, setup func(h Handler)) *Client {
	t.Helper()
	h := NewHandler()
	if setup != nil {
		setup(h)
	}
	c, err := NewClient(tcpDialer(addr), h)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	t.Cleanup(c.Stop)
	return c
}

// testConn wraps a net.Conn and can be told to fail writes.
type testConn struct {
	net.Conn
	failWrite int32
	writes    int32
}

var errTestWrite = errors.New("test: write failed")

func (c *testConn) setFailWrite(fail bool) {
	var v int32
	if fail {
		v = 1
	}
	atomic.StoreInt32(&c.failWrite, v)
}

func (c *testConn) Write(b []byte) (int, error) {
	atomic.AddInt32(&c.writes, 1)
	if atomic.LoadInt32(&c.failWrite) == 1 {
		return 0, errTestWrite
	}
	return c.Conn.Write(b)
}

// peer is the raw far end of a net.Pipe, speaking the rpc wire format.
type peer struct {
	t    *testing.T
	conn net.Conn
}

// read reads one raw message, failing the test after waitTimeout.
func (p *peer) read() *Message {
	p.t.Helper()
	msg, err := p.tryRead(waitTimeout)
	if err != nil {
		p.t.Fatalf("peer read: %v", err)
	}
	return msg
}

// tryRead reads one raw message within d.
func (p *peer) tryRead(d time.Duration) (*Message, error) {
	_ = p.conn.SetReadDeadline(time.Now().Add(d))
	head := make([]byte, HeadLen)
	if _, err := io.ReadFull(p.conn, head); err != nil {
		return nil, err
	}
	bodyLen := Header(head).BodyLen()
	buf := make([]byte, HeadLen+bodyLen)
	copy(buf, head)
	if _, err := io.ReadFull(p.conn, buf[HeadLen:]); err != nil {
		return nil, err
	}
	return &Message{Buffer: buf}, nil
}

// write writes raw bytes, failing the test after waitTimeout.
func (p *peer) write(b []byte) {
	p.t.Helper()
	_ = p.conn.SetWriteDeadline(time.Now().Add(waitTimeout))
	if _, err := p.conn.Write(b); err != nil {
		p.t.Fatalf("peer write: %v", err)
	}
}

// writeAsync is write for a goroutine: Fatalf must run on the test goroutine,
// so a failure is reported with Errorf instead.
func (p *peer) writeAsync(b []byte) {
	_ = p.conn.SetWriteDeadline(time.Now().Add(waitTimeout))
	if _, err := p.conn.Write(b); err != nil {
		p.t.Errorf("peer write: %v", err)
	}
}

// pipeClient creates a server-role Client (no reconnect) on one end of a
// net.Pipe, and returns the Client, its conn and the peer on the other end.
// Writes on a net.Pipe block until the peer reads them.
func pipeClient(t *testing.T, h Handler) (*Client, *testConn, *peer) {
	t.Helper()
	a, b := net.Pipe()
	conn := &testConn{Conn: a}
	c := newClientWithConn(conn, h, nil)
	t.Cleanup(func() {
		c.Stop()
		_ = b.Close()
	})
	return c, conn, &peer{t: t, conn: b}
}

// pipeDialer returns a DialerFunc that dials net.Pipes and sends the peer end
// of each on the returned channel.
func pipeDialer(t *testing.T) (DialerFunc, chan *peer) {
	peers := make(chan *peer, 8)
	return func() (net.Conn, error) {
		a, b := net.Pipe()
		t.Cleanup(func() { _ = b.Close() })
		peers <- &peer{t: t, conn: b}
		return a, nil
	}, peers
}

// xorCoder is a MessageCoder flipping every byte after the body length.
type xorCoder struct{}

func (xorCoder) Encode(c *Client, m *Message) *Message {
	for i := HeaderIndexBodyLenEnd; i < len(m.Buffer); i++ {
		m.Buffer[i] ^= 0xFF
	}
	return m
}

func (xorCoder) Decode(c *Client, m *Message) *Message {
	return xorCoder{}.Encode(c, m)
}

// payload is a struct encoded with binco stream codecs.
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
