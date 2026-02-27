package vktunnel

import (
	"context"
	"io"

	"github.com/VKCOM/vk-tunnel-client-go/internal/auth"
	"github.com/VKCOM/vk-tunnel-client-go/internal/config"
	"github.com/VKCOM/vk-tunnel-client-go/internal/protocol"
	"github.com/VKCOM/vk-tunnel-client-go/internal/proxy"
	"github.com/VKCOM/vk-tunnel-client-go/internal/tunnel"
)

type HTTPProxy = proxy.HTTPProxy
type WSProxy = proxy.WSProxy
type TunnelClient = tunnel.TunnelClient
type Session = tunnel.Session

func GetUserProxyAppSettings(argv []string) (UserProxyAppSettings, error) {
	return config.GetUserProxyAppSettings(argv)
}

func GetTunnelConnectionData(ctx context.Context, userSettings UserProxyAppSettings) (TunnelConnectionData, error) {
	return auth.GetTunnelConnectionData(ctx, userSettings)
}

func ParseHTTPRequest(rawText string) ParsedRequest {
	return protocol.ParseHTTPRequest(rawText)
}

func NewHTTPProxy(userSettings UserProxyAppSettings) *HTTPProxy {
	return proxy.NewHTTPProxy(userSettings)
}

func NewWSProxy(userSettings UserProxyAppSettings) *WSProxy {
	return proxy.NewWSProxy(userSettings)
}

func NewTunnelClient(
	ctx context.Context,
	send SendResponseToProxyServer,
	tunnelData TunnelConnectionData,
	userSettings UserProxyAppSettings,
	stdout io.Writer,
) *TunnelClient {
	return tunnel.NewTunnelClient(ctx, send, tunnelData, userSettings, stdout)
}

func VKTunnel(ctx context.Context, argv []string) (*Session, error) {
	return tunnel.VKTunnel(ctx, argv)
}
