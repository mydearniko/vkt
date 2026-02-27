package tunnel

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
	"github.com/VKCOM/vk-tunnel-client-go/internal/logx"
	"github.com/VKCOM/vk-tunnel-client-go/internal/protocol"
	"github.com/VKCOM/vk-tunnel-client-go/internal/proxy"
	"github.com/VKCOM/vk-tunnel-client-go/internal/ui"
)

var (
	acceptEncodingPattern = regexp.MustCompile(`Accept-Encoding:.*`)
	hostPattern           = regexp.MustCompile(`Host: .*`)
)

type httpProxy interface {
	Proxy(ctx context.Context, packetData core.ProxiedNetworkPacket, sendResponse core.SendResponseToProxyServer) error
}

type wsProxy interface {
	Proxy(ctx context.Context, request core.ProxiedNetworkPacket, sendResponse core.SendResponseToProxyServer) error
	Close() error
}

type TunnelClient struct {
	ctx          context.Context
	send         core.SendResponseToProxyServer
	tunnelData   core.TunnelConnectionData
	userSettings core.UserProxyAppSettings
	httpProxy    httpProxy
	wsProxy      wsProxy
	stdout       io.Writer
}

func NewTunnelClient(
	ctx context.Context,
	send core.SendResponseToProxyServer,
	tunnelData core.TunnelConnectionData,
	userSettings core.UserProxyAppSettings,
	stdout io.Writer,
) *TunnelClient {
	return &TunnelClient{
		ctx:          ctx,
		send:         send,
		tunnelData:   tunnelData,
		userSettings: userSettings,
		httpProxy:    proxy.NewHTTPProxy(userSettings),
		wsProxy:      proxy.NewWSProxy(userSettings),
		stdout:       stdout,
	}
}

func (c *TunnelClient) OnConnectionOpen() {
	ui.ShowSuccessLog(c.stdout)
	httpTunnelURL := c.tunnelData.TunnelURL
	wsTunnelURL := strings.Replace(httpTunnelURL, "https://", "wss://", 1)
	fmt.Fprintf(c.stdout, "https: %s\nwss: %s\n", httpTunnelURL, wsTunnelURL)
}

func (c *TunnelClient) OnConnectionClose(code string) {
	logx.Logger.Info("disconnected", "code", code)
}

func (c *TunnelClient) OnConnectionError(err string) {
	logx.Logger.Error("main websocket error", "error", err)
}

func (c *TunnelClient) Close() error {
	return c.wsProxy.Close()
}

func (c *TunnelClient) OnMessage(data []byte) error {
	packetData, err := c.parseProxyRequest(data)
	if err != nil {
		return err
	}

	packetData.ParsedRequest.Headers.Set("Host", c.userSettings.Host)
	packetData.ParsedRequest.Headers.Set("Accept-Encoding", "gzip;q=0,deflate;q=0")

	if packetData.MessageType == core.MessageTypeFromBackHTTP && !packetData.IsWebSocketUpgrade {
		return c.httpProxy.Proxy(c.ctx, packetData, c.send)
	}

	return c.wsProxy.Proxy(c.ctx, packetData, c.send)
}

func (c *TunnelClient) transformPayload(payload []byte) []byte {
	transformed := string(payload)
	transformed = acceptEncodingPattern.ReplaceAllString(transformed, "Accept-Encoding: gzip;q=0,deflate;q=0")
	transformed = hostPattern.ReplaceAllString(transformed, "Host: "+c.userSettings.Host)
	return []byte(transformed)
}

func (c *TunnelClient) parseProxyRequest(data []byte) (core.ProxiedNetworkPacket, error) {
	if len(data) < 9 {
		return core.ProxiedNetworkPacket{}, fmt.Errorf("invalid packet length %d", len(data))
	}

	seq := string(data[0:8])
	messageType := core.MessageType(data[8])
	rawPayload := append([]byte(nil), data[9:]...)

	payload := rawPayload
	if messageType != core.MessageTypeFromBackWebSocketBinary {
		payload = c.transformPayload(rawPayload)
	}

	parsedRequest := protocol.ParseHTTPRequest(string(payload))
	upgradeHeaderValues := parsedRequest.Headers.Values("Upgrade")
	isWebSocketUpgrade := false
	for _, value := range upgradeHeaderValues {
		if strings.EqualFold(value, "websocket") {
			isWebSocketUpgrade = true
			break
		}
	}

	endpoint := ""
	lines := protocol.SplitLines(string(payload))
	if len(lines) > 0 {
		parts := strings.Fields(lines[0])
		if len(parts) > 1 {
			endpoint = parts[1]
		}
	}

	return core.ProxiedNetworkPacket{
		Seq:                seq,
		Payload:            payload,
		Endpoint:           endpoint,
		MessageType:        messageType,
		IsWebSocketUpgrade: isWebSocketUpgrade,
		ParsedRequest:      parsedRequest,
	}, nil
}
