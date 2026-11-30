package rpc

import (
	"context"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// wireMessage builds a wire message as the peer would send it. local is
// set on messages from the side that created the Wire.
func wireMessage(id uint64, method string, v interface{}, local, eof bool) []byte {
	msg := newMessage(CmdWire, method, v, false, false, id, nil, nil)
	msg.SetWireLocal(local)
	msg.SetWireEOF(eof)
	return msg.Buffer
}

func wireCount(c *Client) (local, remote int) {
	c.mux.Lock()
	defer c.mux.Unlock()
	return len(c.wireLocalMap), len(c.wireRemoteMap)
}

func TestWire_ServerInitiated(t *testing.T) {
	// Either side can open a Wire; here the server does.
	got := make(chan string, 4)
	svrClients := make(chan *Client, 1)
	_, addr := startServer(t, func(h Handler) {
		h.HandleConnected(func(c *Client) { svrClients <- c })
	})
	dialClient(t, addr, func(h Handler) {
		h.HandleWire("/push", func(s *Wire) {
			for {
				var v payload
				if err := s.Recv(&v); err != nil {
					got <- "eof"
					s.CloseSend()
					return
				}
				got <- v.B
			}
		})
	})
	sc := recvWithin(t, svrClients, "server-side client")

	s := sc.NewWire("/push")
	s2 := sc.NewWire("/push")
	if s.Id() == 0 || s.Id() == s2.Id() {
		t.Fatalf("wire ids %v and %v should be distinct and non-zero", s.Id(), s2.Id())
	}
	if err := s.SendWith(context.Background(), &payload{B: "a"}); err != nil {
		t.Fatalf("SendWith: %v", err)
	}
	if err := s.Send(&payload{B: "b"}, map[interface{}]interface{}{"k": "v"}); err != nil {
		t.Fatalf("Send with values: %v", err)
	}
	if err := s.SendAndCloseWith(context.Background(), &payload{B: "c"}); err != nil {
		t.Fatalf("SendAndCloseWith: %v", err)
	}
	for _, want := range []string{"a", "b", "c", "eof"} {
		if v := recvWithin(t, got, want); v != want {
			t.Fatalf("got %q, want %q", v, want)
		}
	}
	// The send half is closed.
	if err := s.Send("x"); err != ErrWireClosedSend {
		t.Fatalf("Send after close = %v", err)
	}
	if err := s.SendAndClose("x"); err != ErrWireClosedSend {
		t.Fatalf("SendAndClose after close = %v", err)
	}
	// The peer's EOF closes the receive half, and the Wire is removed.
	var v string
	if err := s.Recv(&v); err != io.EOF {
		t.Fatalf("Recv = %v, want io.EOF", err)
	}
	waitFor(t, "wire removed", func() bool { l, _ := wireCount(sc); return l == 1 })
}

func TestWire_RecvContext(t *testing.T) {
	c, _, p := pipeClient(t, NewHandler())
	s := c.NewWire("/s")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	var v string
	if err := s.RecvContext(ctx, &v); err != ErrTimeout {
		t.Fatalf("RecvContext = %v, want ErrTimeout", err)
	}

	// Replies to a local Wire come without the local bit.
	p.write(wireMessage(s.Id(), "/s", "one", false, false))
	if err := s.RecvWith(context.Background(), &v); err != nil || v != "one" {
		t.Fatalf("RecvWith = %v, %q", err, v)
	}

	// Empty messages are ignored.
	p.write(wireMessage(s.Id(), "/s", nil, false, false))
	p.write(wireMessage(s.Id(), "/s", "two", false, false))
	if err := s.Recv(&v); err != nil || v != "two" {
		t.Fatalf("Recv = %v, %q", err, v)
	}

	c.Stop()
	if err := s.Recv(&v); err != ErrClientStopped {
		t.Fatalf("Recv after Stop = %v", err)
	}
	if err := s.RecvContext(context.Background(), &v); err != ErrClientStopped {
		t.Fatalf("RecvContext after Stop = %v", err)
	}
	if err := s.Send("x"); err != ErrClientStopped {
		t.Fatalf("Send after Stop = %v", err)
	}
}

func TestWire_CloseRecv(t *testing.T) {
	h := NewHandler()
	var done int32
	h.HandleMessageDone(func(c *Client, m *Message) {
		if m.Cmd() == CmdWire {
			atomic.AddInt32(&done, 1)
		}
	})
	c, _, p := pipeClient(t, h)
	s := c.NewWire("/s")

	// Messages queued before CloseRecv can still be read, then io.EOF.
	p.write(wireMessage(s.Id(), "/s", "queued", false, false))
	waitFor(t, "message queued", func() bool { return len(s.chData) == 1 })
	s.CloseRecvContext(context.Background())
	s.CloseRecv() // only the first close counts
	var v string
	if err := s.Recv(&v); err != nil || v != "queued" {
		t.Fatalf("Recv = %v, %q", err, v)
	}
	if err := s.Recv(&v); err != io.EOF {
		t.Fatalf("Recv = %v, want io.EOF", err)
	}

	// Later messages are released without being queued.
	p.write(wireMessage(s.Id(), "/s", "late", false, false))
	waitFor(t, "late message released", func() bool { return atomic.LoadInt32(&done) == 2 })

	// Closing the send half as well removes the Wire.
	go s.CloseSendContext(context.Background())
	if m := p.read(); m.Cmd() != CmdWire || !m.IsWireEOF() || !m.IsWireLocal() || m.Seq() != s.Id() {
		t.Fatalf("unexpected EOF message: cmd=%v eof=%v local=%v", m.Cmd(), m.IsWireEOF(), m.IsWireLocal())
	}
	waitFor(t, "wire removed", func() bool { l, _ := wireCount(c); return l == 0 })
	s.CloseSendContext(context.Background()) // only the first close counts
}

func TestWire_RemoteSyncHandler(t *testing.T) {
	// A wire handler registered with async false runs on the read goroutine;
	// a first message with EOF opens and half-closes the Wire at once.
	got := make(chan string, 2)
	h := NewHandler()
	h.HandleWire("/s", func(s *Wire) {
		var v string
		_ = s.Recv(&v)
		got <- v
		if err := s.Recv(&v); err == io.EOF {
			got <- "eof"
		}
	}, false)
	c, _, p := pipeClient(t, h)

	p.write(wireMessage(7, "/s", "only", true, true))
	if v := recvWithin(t, got, "message"); v != "only" {
		t.Fatalf("got %q", v)
	}
	recvWithin(t, got, "eof")
	if _, r := wireCount(c); r != 1 {
		t.Fatalf("%v remote wires, want 1 until the send half closes", r)
	}
}

func TestWire_SendModes(t *testing.T) {
	t.Run("SyncWriteError", func(t *testing.T) {
		h := NewHandler()
		h.SetAsyncWrite(false)
		c, conn, _ := pipeClient(t, h)
		conn.setFailWrite(true)
		if err := c.NewWire("/s").Send("x"); err != errTestWrite {
			t.Fatalf("Send = %v", err)
		}
		waitFor(t, "client stopped", func() bool { return !clientRunning(c) })
	})

	t.Run("Reconnecting", func(t *testing.T) {
		c, _, _ := pipeClient(t, NewHandler())
		s := c.NewWire("/s")
		c.reconnecting.Store(true)
		if err := s.Send("x"); err != ErrClientReconnecting {
			t.Fatalf("Send = %v", err)
		}
		c.reconnecting.Store(false)
	})

	t.Run("AsyncQueueTimeout", func(t *testing.T) {
		c, _ := fullQueueClient(t, NewHandler())
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		defer cancel()
		if err := c.NewWire("/s").SendContext(ctx, "x"); err != ErrTimeout {
			t.Fatalf("SendContext = %v, want ErrTimeout", err)
		}
		if err := c.NewWire("/s").SendAndCloseContext(ctx, "x"); err != ErrTimeout {
			t.Fatalf("SendAndCloseContext = %v, want ErrTimeout", err)
		}
	})

	t.Run("AsyncStopped", func(t *testing.T) {
		c, _ := fullQueueClient(t, NewHandler())
		s := c.NewWire("/s")
		errs := make(chan error, 1)
		go func() { errs <- s.Send("x") }()
		time.Sleep(10 * time.Millisecond)
		c.Stop()
		// The send loop drains the queue when stopping, so the push may get in.
		if err := recvWithin(t, errs, "Send"); err != ErrClientStopped && err != nil {
			t.Fatalf("Send = %v", err)
		}
	})
}

func TestWire_ClearedOnStop(t *testing.T) {
	c, _, p := pipeClient(t, NewHandler())
	s := c.NewWire("/s")
	p.write(wireMessage(9, "/remote", "x", true, false)) // no handler
	c.Stop()
	var v string
	if err := s.Recv(&v); err != ErrClientStopped && err != io.EOF {
		t.Fatalf("Recv = %v", err)
	}
}

func TestWire_NewWireInvalidMethod(t *testing.T) {
	c, _, _ := pipeClient(t, NewHandler())
	mustPanic(t, "empty wire method", func() { c.NewWire("") })
	mustPanic(t, "long wire method", func() { c.NewWire(strings.Repeat("m", MaxMethodLen+1)) })
}

// TestWire_SendCloseSerialized checks that a concurrent Send can never be
// queued after SendAndClose: the send mutex decides the order once.
func TestWire_SendCloseSerialized(t *testing.T) {
	h := NewHandler()
	c := &Client{
		Handler:       h,
		chSend:        make(chan *Message, 256),
		chClose:       make(chan Empty),
		wireLocalMap:  map[uint64]*Wire{},
		wireRemoteMap: map[uint64]*Wire{},
	}
	c.running.Store(true)
	s := c.newWire("/s", 0, true)

	const senders = 32
	errs := make(chan error, senders+1)
	var wg sync.WaitGroup
	wg.Add(senders + 1)
	for i := 0; i < senders; i++ {
		go func() {
			defer wg.Done()
			errs <- s.Send("x")
		}()
	}
	go func() {
		defer wg.Done()
		errs <- s.SendAndClose("last")
	}()
	wg.Wait()
	close(errs)

	var sent int
	for err := range errs {
		if err == nil {
			sent++
			continue
		}
		if err != ErrWireClosedSend {
			t.Fatalf("Send = %v, want nil or ErrWireClosedSend", err)
		}
	}

	var msgs []*Message
	for len(c.chSend) > 0 {
		msgs = append(msgs, <-c.chSend)
	}
	if len(msgs) != sent {
		t.Fatalf("queued %d messages for %d successful sends", len(msgs), sent)
	}
	if len(msgs) == 0 || !msgs[len(msgs)-1].IsWireEOF() {
		t.Fatal("the last queued wire message must be the EOF")
	}
	for i, msg := range msgs {
		if msg.IsWireEOF() && i != len(msgs)-1 {
			t.Fatal("a message was queued after the EOF")
		}
		msg.Release()
	}
}

func TestWire_RecvContextAfterClose(t *testing.T) {
	c, _, p := pipeClient(t, NewHandler())
	s := c.NewWire("/s")

	p.write(wireMessage(s.Id(), "/s", "one", false, false))
	waitFor(t, "message queued", func() bool { return len(s.chData) == 1 })
	s.CloseRecv()

	var v string
	if err := s.RecvContext(context.Background(), &v); err != nil || v != "one" {
		t.Fatalf("RecvContext = %v, %q", err, v)
	}
	if err := s.RecvContext(context.Background(), &v); err != io.EOF {
		t.Fatalf("RecvContext after drain = %v, want io.EOF", err)
	}
}

func TestWire_EmptyMessageReleased(t *testing.T) {
	done := make(chan byte, 1)
	h := NewHandler()
	h.HandleMessageDone(func(c *Client, m *Message) { done <- m.Cmd() })
	c, _, p := pipeClient(t, h)
	s := c.NewWire("/s")

	p.write(wireMessage(s.Id(), "/s", nil, false, false))
	if got := recvWithin(t, done, "empty wire message release"); got != CmdWire {
		t.Fatalf("released cmd = %v, want CmdWire", got)
	}
}
