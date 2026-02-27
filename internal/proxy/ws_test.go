package proxy

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
)

func TestWSProxyFilterWebSocketHeaders(t *testing.T) {
	proxy := NewWSProxy(core.UserProxyAppSettings{})

	filtered := proxy.filterWebSocketHeaders(core.HeaderMap{
		"Sec-WebSocket-Protocol":   {"json"},
		"Sec-WebSocket-Extensions": {"permessage-deflate"},
		"Sec-WebSocket-Key":        {"abc123"},
		"Sec-WebSocket-Version":    {"13"},
		"X-Custom-Header":          {"ignore"},
	})

	if filtered.Get("Sec-Websocket-Protocol") != "json" {
		t.Fatalf("unexpected protocol header %#v", filtered)
	}
	if filtered.Get("X-Custom-Header") != "" {
		t.Fatalf("custom header should be filtered: %#v", filtered)
	}
}

func TestWSProxyCloseConnection(t *testing.T) {
	proxy := NewWSProxy(core.UserProxyAppSettings{})
	connection := &fakeWSConnection{}
	proxy.connections["SEQ123"] = connection

	if err := proxy.closeConnection("SEQ123"); err != nil {
		t.Fatal(err)
	}
	if !connection.closed {
		t.Fatal("expected websocket connection to be closed")
	}
}

func TestWSProxyProxyClosesConnectionOnClosePacket(t *testing.T) {
	proxy := NewWSProxy(core.UserProxyAppSettings{})
	connection := &fakeWSConnection{}
	proxy.connections["SEQ123"] = connection

	err := proxy.Proxy(
		context.Background(),
		core.ProxiedNetworkPacket{
			Seq:         "SEQ123",
			MessageType: core.MessageTypeFromBackWebSocketClose,
		},
		func(_ int, _ []byte) error { return nil },
	)
	if err != nil {
		t.Fatal(err)
	}
	if !connection.closed {
		t.Fatal("expected websocket connection to be closed")
	}
}

func TestBuildWebSocketUpgradeResponse(t *testing.T) {
	response := &http.Response{
		Status: "101 Switching Protocols",
		Header: http.Header{
			"Upgrade":    {"websocket"},
			"Connection": {"Upgrade"},
		},
	}

	got := buildWebSocketUpgradeResponse(response)
	if got == "" || got[:12] != "HTTP/1.1 101" {
		t.Fatalf("unexpected upgrade response %q", got)
	}
}

type fakeWSConnection struct {
	closed bool
}

func (c *fakeWSConnection) WriteMessage(_ int, _ []byte) error {
	return nil
}

func (c *fakeWSConnection) ReadMessage() (int, []byte, error) {
	return 0, nil, errors.New("not implemented")
}

func (c *fakeWSConnection) Close() error {
	c.closed = true
	return nil
}
