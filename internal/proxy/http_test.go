package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"

	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
	"github.com/VKCOM/vk-tunnel-client-go/internal/testutil"
)

func TestHTTPProxyProxy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/test" {
			http.NotFound(writer, request)
			return
		}

		writer.Header().Add("Set-Cookie", "a=1")
		writer.Header().Add("Set-Cookie", "b=2")
		writer.Header().Set("Content-Type", "text/plain")
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write([]byte("Hello World"))
	}))
	defer server.Close()

	host, port := testutil.SplitHostPort(t, server.Listener.Addr())
	proxy := NewHTTPProxy(core.UserProxyAppSettings{
		HTTPProtocol: core.HTTPProtocolHTTP,
		WSProtocol:   core.WSProtocolWS,
		Timeout:      core.DefaultTimeoutMS,
		Host:         host,
		Port:         port,
		Insecure:     1,
		WSOrigin:     0,
	})

	packet := core.ProxiedNetworkPacket{
		Seq:         "00000001",
		MessageType: core.MessageTypeFromBackHTTP,
		ParsedRequest: core.ParsedRequest{
			Method: "GET",
			URI:    "/test",
			Headers: core.HeaderMap{
				"Host": {"localhost"},
			},
		},
	}

	var sentFrameType int
	var sentPayload []byte
	err := proxy.Proxy(context.Background(), packet, func(frameType int, data []byte) error {
		sentFrameType = frameType
		sentPayload = append([]byte(nil), data...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if sentFrameType != websocket.BinaryMessage {
		t.Fatalf("expected binary frame, got %d", sentFrameType)
	}

	payloadText := string(sentPayload)
	if !strings.Contains(payloadText, "HTTP/1.1 200 OK") {
		t.Fatalf("missing response status in %q", payloadText)
	}
	if !strings.Contains(payloadText, "Set-Cookie: a=1") || !strings.Contains(payloadText, "Set-Cookie: b=2") {
		t.Fatalf("missing set-cookie headers in %q", payloadText)
	}
	if !strings.Contains(payloadText, "Hello World") {
		t.Fatalf("missing response body in %q", payloadText)
	}
}
