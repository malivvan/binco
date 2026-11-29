package rpc

import (
	"context"
	"io"
	"testing"
)

func TestStream_RecvContextAfterClose(t *testing.T) {
	c, _, p := pipeClient(t, NewHandler())
	s := c.NewStream("/s")

	p.write(streamMessage(s.Id(), "/s", "one", false, false))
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

func TestStream_EmptyMessageReleased(t *testing.T) {
	done := make(chan byte, 1)
	h := NewHandler()
	h.HandleMessageDone(func(c *Client, m *Message) { done <- m.Cmd() })
	c, _, p := pipeClient(t, h)
	s := c.NewStream("/s")

	p.write(streamMessage(s.Id(), "/s", nil, false, false))
	if got := recvWithin(t, done, "empty stream message release"); got != CmdStream {
		t.Fatalf("released cmd = %v, want CmdStream", got)
	}
}
