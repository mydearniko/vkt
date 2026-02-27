package tunnel

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/gorilla/websocket"

	"github.com/VKCOM/vk-tunnel-client-go/internal/auth"
	"github.com/VKCOM/vk-tunnel-client-go/internal/config"
	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
)

type Session struct {
	TunnelData core.TunnelConnectionData

	socket *tunnelSocket
	client *TunnelClient

	done      chan struct{}
	closeOnce sync.Once
	errMu     sync.Mutex
	waitErr   error
}

func VKTunnel(ctx context.Context, argv []string) (*Session, error) {
	userSettings, err := config.GetUserProxyAppSettings(argv)
	if err != nil {
		return nil, err
	}

	tunnelData, err := auth.GetTunnelConnectionData(ctx, userSettings)
	if err != nil {
		return nil, err
	}

	vkProxyServerURL := joinURL(tunnelData.TunnelHost, tunnelData.URL)
	headers := map[string][]string{
		"UserID": {strconv.Itoa(tunnelData.UserID)},
		"Token":  {tunnelData.TunnelToken},
	}

	conn, response, err := websocket.DefaultDialer.DialContext(ctx, vkProxyServerURL, headers)
	if err != nil {
		if response != nil {
			return nil, fmt.Errorf("failed to connect to tunnel websocket: %w (status %s)", err, response.Status)
		}
		return nil, err
	}

	socket := newTunnelSocket(conn)
	client := NewTunnelClient(ctx, socket.Send, tunnelData, userSettings, os.Stdout)

	session := &Session{
		TunnelData: tunnelData,
		socket:     socket,
		client:     client,
		done:       make(chan struct{}),
	}

	client.OnConnectionOpen()

	go session.readLoop()
	go func() {
		<-ctx.Done()
		_ = session.Close()
	}()

	return session, nil
}

func (s *Session) Wait() error {
	<-s.done

	s.errMu.Lock()
	defer s.errMu.Unlock()
	return s.waitErr
}

func (s *Session) Close() error {
	return s.shutdown(nil, true)
}

func (s *Session) CloseTunnelConnection() error {
	return s.Close()
}

func (s *Session) readLoop() {
	for {
		messageType, data, err := s.socket.ReadMessage()
		if err != nil {
			s.handleSocketError(err)
			return
		}

		if messageType != websocket.TextMessage && messageType != websocket.BinaryMessage {
			continue
		}

		if err := s.client.OnMessage(data); err != nil {
			s.client.OnConnectionError(err.Error())
		}
	}
}

func (s *Session) handleSocketError(err error) {
	var closeErr *websocket.CloseError
	if errors.As(err, &closeErr) {
		s.client.OnConnectionClose(strconv.Itoa(closeErr.Code))
	} else if !isNormalSocketShutdown(err) {
		s.client.OnConnectionError(err.Error())
	}

	_ = s.shutdown(normalizeSocketError(err), false)
}

func (s *Session) shutdown(err error, closeSocket bool) error {
	var closeErr error
	s.closeOnce.Do(func() {
		if closeSocket {
			closeErr = s.socket.Close()
		}
		if proxyErr := s.client.Close(); err == nil && proxyErr != nil {
			err = proxyErr
		}

		s.errMu.Lock()
		s.waitErr = err
		s.errMu.Unlock()

		close(s.done)
	})

	return closeErr
}

func joinURL(base string, suffix string) string {
	if suffix == "" {
		return base
	}

	return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(suffix, "/")
}

func normalizeSocketError(err error) error {
	if isNormalSocketShutdown(err) {
		return nil
	}

	return err
}

func isNormalSocketShutdown(err error) bool {
	if err == nil {
		return true
	}
	if errors.Is(err, net.ErrClosed) {
		return true
	}

	var closeErr *websocket.CloseError
	if errors.As(err, &closeErr) {
		return closeErr.Code == websocket.CloseNormalClosure || closeErr.Code == websocket.CloseGoingAway
	}

	return strings.Contains(err.Error(), "use of closed network connection")
}
