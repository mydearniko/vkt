package proxy

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gorilla/websocket"

	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
	"github.com/VKCOM/vk-tunnel-client-go/internal/logx"
)

type httpDoer interface {
	Do(request *http.Request) (*http.Response, error)
}

type HTTPProxy struct {
	userSettings core.UserProxyAppSettings
	client       httpDoer
}

func NewHTTPProxy(userSettings core.UserProxyAppSettings) *HTTPProxy {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: userSettings.Insecure == 0,
		},
		DisableCompression: true,
	}

	return &HTTPProxy{
		userSettings: userSettings,
		client: &http.Client{
			Timeout:   timeoutDuration(userSettings),
			Transport: transport,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (p *HTTPProxy) Proxy(
	ctx context.Context,
	packetData core.ProxiedNetworkPacket,
	sendResponseToVKTunnelBack core.SendResponseToProxyServer,
) error {
	proxiedServerURL := fmt.Sprintf(
		"%s://%s:%d%s",
		p.userSettings.HTTPProtocol,
		p.userSettings.Host,
		p.userSettings.Port,
		packetData.ParsedRequest.URI,
	)

	response, body, err := p.getResponseFromProxiedServer(ctx, proxiedServerURL, packetData.ParsedRequest)
	if err != nil {
		return err
	}
	if response == nil {
		return nil
	}

	buffer := make([]byte, 0, 9+len(body)+256)
	buffer = append(buffer, []byte(packetData.Seq)...)
	buffer = append(buffer, byte(packetData.MessageType))
	buffer = append(buffer, []byte(p.generateHeadersForVKTunnelBack(response, len(body)))...)
	buffer = append(buffer, body...)

	if err := sendResponseToVKTunnelBack(websocket.BinaryMessage, buffer); err != nil {
		return err
	}

	realIP := packetData.ParsedRequest.Headers.Get("X-Real-Ip")
	if realIP == "" {
		realIP = "-"
	}
	host := packetData.ParsedRequest.Headers.Get("Host")
	if host == "" {
		host = "-"
	}
	userAgent := packetData.ParsedRequest.Headers.Get("User-Agent")
	if userAgent == "" {
		userAgent = "-"
	}

	logx.Logger.Info(
		"http request proxied",
		"seq", packetData.Seq,
		"real_ip", realIP,
		"status", response.StatusCode,
		"host", host,
		"method", packetData.ParsedRequest.Method,
		"uri", packetData.ParsedRequest.URI,
		"user_agent", userAgent,
		"length", len(body),
	)

	return nil
}

func (p *HTTPProxy) getResponseFromProxiedServer(
	ctx context.Context,
	proxiedServerURL string,
	parsedRequest core.ParsedRequest,
) (*http.Response, []byte, error) {
	request, err := http.NewRequestWithContext(
		ctx,
		parsedRequest.Method,
		proxiedServerURL,
		bytes.NewReader(parsedRequest.Body),
	)
	if err != nil {
		return nil, nil, err
	}

	request.Host = p.userSettings.Host
	request.Header = parsedRequest.Headers.Clone().HTTPHeader()
	request.Header.Set("Accept-Encoding", "gzip;q=0,deflate;q=0")

	response, err := p.client.Do(request)
	if err != nil {
		return nil, nil, err
	}

	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		return nil, nil, err
	}

	return response, body, nil
}

func (p *HTTPProxy) generateHeadersForVKTunnelBack(response *http.Response, bodyLength int) string {
	statusText := http.StatusText(response.StatusCode)
	if response.Status != "" && len(response.Status) > 4 {
		statusText = response.Status[4:]
	}
	rawResponse := fmt.Sprintf("HTTP/1.1 %d %s\r\n", response.StatusCode, statusText)

	hasTransferEncoding := len(response.TransferEncoding) > 0 || response.Header.Get("Transfer-Encoding") != ""

	for key, values := range response.Header {
		if key == "Transfer-Encoding" {
			continue
		}

		if key == "Content-Length" {
			if hasTransferEncoding {
				rawResponse += fmt.Sprintf("Content-Length: %d\r\n", bodyLength)
				continue
			}
		}

		for _, value := range values {
			rawResponse += fmt.Sprintf("%s: %s\r\n", key, value)
		}
	}

	rawResponse += "\r\n"
	return rawResponse
}

func timeoutDuration(settings core.UserProxyAppSettings) time.Duration {
	return time.Duration(settings.Timeout) * time.Millisecond
}
