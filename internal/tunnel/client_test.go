package tunnel

import (
	"context"
	"testing"

	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
)

func TestTunnelClientParseProxyRequest(t *testing.T) {
	client := NewTunnelClient(
		context.Background(),
		func(_ int, _ []byte) error { return nil },
		core.TunnelConnectionData{},
		core.UserProxyAppSettings{
			HTTPProtocol: core.HTTPProtocolHTTP,
			WSProtocol:   core.WSProtocolWS,
			Timeout:      core.DefaultTimeoutMS,
			Host:         "myhost",
			Port:         1234,
			Insecure:     0,
			WSOrigin:     1,
		},
		testWriter{t},
	)

	rawData := append([]byte("00000001"), byte(core.MessageTypeFromBackHTTP))
	rawData = append(rawData, []byte("GET /test HTTP/1.1\n\n")...)

	result, err := client.parseProxyRequest(rawData)
	if err != nil {
		t.Fatal(err)
	}

	if result.Seq != "00000001" {
		t.Fatalf("unexpected seq %q", result.Seq)
	}
	if result.MessageType != core.MessageTypeFromBackHTTP {
		t.Fatalf("unexpected message type %d", result.MessageType)
	}
	if result.Endpoint != "/test" {
		t.Fatalf("unexpected endpoint %q", result.Endpoint)
	}
}

func TestTunnelClientTransformPayload(t *testing.T) {
	client := NewTunnelClient(
		context.Background(),
		func(_ int, _ []byte) error { return nil },
		core.TunnelConnectionData{},
		core.UserProxyAppSettings{
			HTTPProtocol: core.HTTPProtocolHTTP,
			WSProtocol:   core.WSProtocolWS,
			Timeout:      core.DefaultTimeoutMS,
			Host:         "myhost",
			Port:         1234,
			Insecure:     0,
			WSOrigin:     1,
		},
		testWriter{t},
	)

	transformed := string(client.transformPayload([]byte("GET / HTTP/1.1\nHost: example.com\nAccept-Encoding: gzip\n\n")))
	if transformed != "GET / HTTP/1.1\nHost: myhost\nAccept-Encoding: gzip;q=0,deflate;q=0\n\n" {
		t.Fatalf("unexpected transformed payload %q", transformed)
	}
}

type testWriter struct {
	t *testing.T
}

func (w testWriter) Write(p []byte) (int, error) {
	return len(p), nil
}
