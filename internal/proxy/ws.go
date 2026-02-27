package proxy

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/gorilla/websocket"

	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
	"github.com/VKCOM/vk-tunnel-client-go/internal/logx"
)

type wsConnection interface {
	WriteMessage(messageType int, data []byte) error
	ReadMessage() (messageType int, payload []byte, err error)
	Close() error
}

type wsDialer interface {
	DialContext(ctx context.Context, urlStr string, requestHeader http.Header) (wsConnection, *http.Response, error)
}

type gorillaWSDialer struct {
	dialer *websocket.Dialer
}

type gorillaWSConnection struct {
	conn *websocket.Conn
}

func (c *gorillaWSConnection) WriteMessage(messageType int, data []byte) error {
	return c.conn.WriteMessage(messageType, data)
}

func (c *gorillaWSConnection) ReadMessage() (int, []byte, error) {
	return c.conn.ReadMessage()
}

func (c *gorillaWSConnection) Close() error {
	return c.conn.Close()
}

func (d *gorillaWSDialer) DialContext(
	ctx context.Context,
	urlStr string,
	requestHeader http.Header,
) (wsConnection, *http.Response, error) {
	conn, response, err := d.dialer.DialContext(ctx, urlStr, requestHeader)
	if err != nil {
		return nil, response, err
	}

	return &gorillaWSConnection{conn: conn}, response, nil
}

type WSProxy struct {
	userSettings core.UserProxyAppSettings
	dialer       *websocket.Dialer
	mu           sync.RWMutex
	connections  map[string]wsConnection
}

func NewWSProxy(userSettings core.UserProxyAppSettings) *WSProxy {
	return &WSProxy{
		userSettings: userSettings,
		dialer: &websocket.Dialer{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: userSettings.Insecure == 0,
			},
		},
		connections: make(map[string]wsConnection),
	}
}

func (p *WSProxy) Proxy(
	ctx context.Context,
	request core.ProxiedNetworkPacket,
	sendResponseToVKTunnelBack core.SendResponseToProxyServer,
) error {
	if request.MessageType == core.MessageTypeFromBackWebSocketClose {
		return p.closeConnection(request.Seq)
	}

	if request.MessageType != core.MessageTypeFromBackHTTP {
		connection := p.getConnection(request.Seq)
		if connection != nil {
			frameType := websocket.TextMessage
			if request.MessageType == core.MessageTypeFromBackWebSocketBinary {
				frameType = websocket.BinaryMessage
			}
			if err := connection.WriteMessage(frameType, request.Payload); err != nil {
				return err
			}
		}
	}

	if request.IsWebSocketUpgrade {
		return p.createConnection(ctx, request.Seq, request.Endpoint, request.ParsedRequest.Headers, sendResponseToVKTunnelBack)
	}

	return nil
}

func (p *WSProxy) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	var firstErr error
	for seq, connection := range p.connections {
		if err := connection.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		delete(p.connections, seq)
	}

	return firstErr
}

func (p *WSProxy) filterWebSocketHeaders(headers core.HeaderMap) http.Header {
	allowedHeaders := map[string]struct{}{
		"Sec-Websocket-Protocol":   {},
		"Sec-Websocket-Extensions": {},
		"Sec-Websocket-Key":        {},
		"Sec-Websocket-Version":    {},
	}

	filtered := make(http.Header)
	for key, values := range headers {
		canonical := http.CanonicalHeaderKey(key)
		if _, ok := allowedHeaders[canonical]; !ok {
			continue
		}
		for _, value := range values {
			filtered.Add(canonical, value)
		}
	}

	return filtered
}

func (p *WSProxy) closeConnection(seq string) error {
	p.mu.Lock()
	connection := p.connections[seq]
	delete(p.connections, seq)
	p.mu.Unlock()

	if connection == nil {
		return nil
	}

	return connection.Close()
}

func (p *WSProxy) createConnection(
	ctx context.Context,
	seq string,
	endpoint string,
	headers core.HeaderMap,
	sendResponseToVKProxyServer core.SendResponseToProxyServer,
) error {
	proxiedServerOrigin := fmt.Sprintf("%s://%s:%d", p.userSettings.WSProtocol, p.userSettings.Host, p.userSettings.Port)
	proxiedServerURL := proxiedServerOrigin + endpoint

	dialer := *p.dialer
	if subprotocols := splitHeaderValues(headers.Get("Sec-WebSocket-Protocol")); len(subprotocols) > 0 {
		dialer.Subprotocols = subprotocols
	}

	requestHeaders := p.filterWebSocketHeaders(headers)
	requestHeaders.Del("Sec-Websocket-Key")
	requestHeaders.Del("Sec-Websocket-Version")
	requestHeaders.Del("Sec-Websocket-Extensions")
	requestHeaders.Del("Sec-Websocket-Protocol")

	if p.userSettings.WSOrigin == 1 {
		requestHeaders.Set("Host", p.userSettings.Host)
		requestHeaders.Set("Origin", proxiedServerOrigin)
	}

	conn, response, err := (&gorillaWSDialer{dialer: &dialer}).DialContext(ctx, proxiedServerURL, requestHeaders)
	if err != nil {
		logx.Logger.Error("local websocket connection failed", "seq", seq, "error", err)
		return err
	}

	if previous := p.swapConnection(seq, conn); previous != nil {
		_ = previous.Close()
	}

	if response != nil {
		upgradeResponse := buildWebSocketUpgradeResponse(response)
		if err := sendResponseToVKProxyServer(websocket.TextMessage, []byte(seq+string(core.MessageTypeToSendHTTP)+upgradeResponse)); err != nil {
			return err
		}
	}

	go p.forwardMessages(seq, conn, sendResponseToVKProxyServer)
	return nil
}

func (p *WSProxy) forwardMessages(
	seq string,
	connection wsConnection,
	sendResponseToVKProxyServer core.SendResponseToProxyServer,
) {
	defer func() {
		_ = p.closeConnection(seq)
	}()

	for {
		messageType, data, err := connection.ReadMessage()
		if err != nil {
			logx.Logger.Error("local websocket read failed", "seq", seq, "error", err)
			return
		}

		switch messageType {
		case websocket.TextMessage:
			payload := make([]byte, 0, len(seq)+1+len(data))
			payload = append(payload, []byte(seq)...)
			payload = append(payload, byte(core.MessageTypeToSendWebSocket))
			payload = append(payload, data...)
			if err := sendResponseToVKProxyServer(websocket.TextMessage, payload); err != nil {
				logx.Logger.Error("failed to send websocket text message to tunnel", "seq", seq, "error", err)
				return
			}
		case websocket.BinaryMessage:
			payload := make([]byte, 0, len(seq)+1+len(data))
			payload = append(payload, []byte(seq)...)
			payload = append(payload, byte(core.MessageTypeToSendWebSocket))
			payload = append(payload, data...)
			if err := sendResponseToVKProxyServer(websocket.BinaryMessage, payload); err != nil {
				logx.Logger.Error("failed to send websocket binary message to tunnel", "seq", seq, "error", err)
				return
			}
		}
	}
}

func (p *WSProxy) getConnection(seq string) wsConnection {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.connections[seq]
}

func (p *WSProxy) swapConnection(seq string, connection wsConnection) wsConnection {
	p.mu.Lock()
	defer p.mu.Unlock()
	previous := p.connections[seq]
	p.connections[seq] = connection
	return previous
}

func buildWebSocketUpgradeResponse(response *http.Response) string {
	lines := []string{fmt.Sprintf("HTTP/1.1 %s", response.Status)}
	for key, values := range response.Header {
		for _, value := range values {
			lines = append(lines, fmt.Sprintf("%s: %s", key, value))
		}
	}

	return strings.Join(lines, "\n") + "\n\n"
}

func splitHeaderValues(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		result = append(result, part)
	}

	return result
}
