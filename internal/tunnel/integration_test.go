package tunnel

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/VKCOM/vk-tunnel-client-go/internal/api"
	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
	"github.com/VKCOM/vk-tunnel-client-go/internal/store"
	"github.com/VKCOM/vk-tunnel-client-go/internal/testutil"
)

func TestVKTunnelHTTPIntegration(t *testing.T) {
	store := seedStoredAuth(t, "token-123", 123)

	proxiedServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/" {
			http.NotFound(writer, request)
			return
		}

		if got := request.Header.Get("Accept-Encoding"); got != "gzip;q=0,deflate;q=0" {
			t.Errorf("unexpected accept-encoding header %q", got)
		}
		if got := request.Host; got != "127.0.0.1" && got != "localhost" {
			t.Logf("proxied host %q", got)
		}

		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write([]byte(`{"result":true}`))
	}))
	defer proxiedServer.Close()

	proxyHost, proxyPort := testutil.SplitHostPort(t, proxiedServer.Listener.Addr())

	resultCh := make(chan []byte, 1)
	errCh := make(chan error, 1)

	var tunnelServer *httptest.Server
	upgrader := websocket.Upgrader{}
	tunnelServer = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/method/apps.getTunnelToken":
			if got := request.URL.Query().Get("access_token"); got != store.AccessToken {
				errCh <- fmt.Errorf("unexpected access token %q", got)
				http.Error(writer, "bad token", http.StatusBadRequest)
				return
			}

			tunnelHost := "ws" + strings.TrimPrefix(tunnelServer.URL, "http")
			writeJSON(writer, map[string]any{
				"response": map[string]any{
					"tunnel_url": "https://unit.test/tunnel",
					"token":      "main-token",
					"host":       tunnelHost,
					"url":        "connect",
				},
			})
		case "/connect":
			if request.Header.Get("UserID") != "123" {
				errCh <- fmt.Errorf("unexpected UserID header %q", request.Header.Get("UserID"))
				http.Error(writer, "bad user id", http.StatusBadRequest)
				return
			}
			if request.Header.Get("Token") != "main-token" {
				errCh <- fmt.Errorf("unexpected Token header %q", request.Header.Get("Token"))
				http.Error(writer, "bad token", http.StatusBadRequest)
				return
			}

			conn, err := upgrader.Upgrade(writer, request, nil)
			if err != nil {
				errCh <- err
				return
			}
			defer conn.Close()

			if err := conn.WriteMessage(websocket.BinaryMessage, append(
				append([]byte("00000001"), byte(core.MessageTypeFromBackHTTP)),
				[]byte("GET / HTTP/1.1\r\nHost: example.com\r\nAccept-Encoding: gzip\r\n\r\n")...,
			)); err != nil {
				errCh <- err
				return
			}

			_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
			_, payload, err := conn.ReadMessage()
			if err != nil {
				errCh <- err
				return
			}
			resultCh <- payload

			_ = conn.WriteControl(
				websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
				time.Now().Add(time.Second),
			)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer tunnelServer.Close()

	restoreHosts := overrideAPIHosts(tunnelServer.URL+"/oauth/", tunnelServer.URL+"/method/")
	defer restoreHosts()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	t.Setenv("PROXY_PORT", fmt.Sprintf("%d", proxyPort))
	t.Setenv("PROXY_HOST", proxyHost)

	session, err := VKTunnel(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-errCh:
		t.Fatal(err)
	case payload := <-resultCh:
		responseText := string(payload)
		if !strings.Contains(responseText, "HTTP/1.1 200 OK") {
			t.Fatalf("unexpected HTTP response %q", responseText)
		}
		if !strings.Contains(responseText, `{"result":true}`) {
			t.Fatalf("unexpected HTTP body %q", responseText)
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for tunneled HTTP response")
	}

	if err := session.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestVKTunnelWebSocketIntegration(t *testing.T) {
	seedStoredAuth(t, "token-123", 123)

	upgrader := websocket.Upgrader{
		CheckOrigin: func(_ *http.Request) bool {
			return true
		},
	}
	proxiedServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/ws" {
			http.NotFound(writer, request)
			return
		}

		conn, err := upgrader.Upgrade(writer, request, nil)
		if err != nil {
			t.Errorf("upgrade error: %v", err)
			return
		}
		defer conn.Close()

		for {
			messageType, payload, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if err := conn.WriteMessage(messageType, payload); err != nil {
				return
			}
		}
	}))
	defer proxiedServer.Close()

	proxyHost, proxyPort := testutil.SplitHostPort(t, proxiedServer.Listener.Addr())

	type tunnelMessage struct {
		frameType int
		payload   []byte
	}

	resultCh := make(chan tunnelMessage, 4)
	errCh := make(chan error, 1)

	var tunnelServer *httptest.Server
	tunnelServer = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/method/apps.getTunnelToken":
			tunnelHost := "ws" + strings.TrimPrefix(tunnelServer.URL, "http")
			writeJSON(writer, map[string]any{
				"response": map[string]any{
					"tunnel_url": "https://unit.test/tunnel",
					"token":      "main-token",
					"host":       tunnelHost,
					"url":        "connect",
				},
			})
		case "/connect":
			conn, err := upgrader.Upgrade(writer, request, nil)
			if err != nil {
				errCh <- err
				return
			}
			defer conn.Close()

			upgradeRequest := strings.Join([]string{
				"GET /ws HTTP/1.1",
				"Host: example.com",
				"Upgrade: websocket",
				"Connection: Upgrade",
				"Sec-WebSocket-Version: 13",
				"Sec-WebSocket-Key: abc123",
				"",
				"",
			}, "\r\n")
			if err := conn.WriteMessage(websocket.BinaryMessage, append(
				append([]byte("00000001"), byte(core.MessageTypeFromBackHTTP)),
				[]byte(upgradeRequest)...,
			)); err != nil {
				errCh <- err
				return
			}

			_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
			frameType, payload, err := conn.ReadMessage()
			if err != nil {
				errCh <- err
				return
			}
			resultCh <- tunnelMessage{frameType: frameType, payload: payload}

			if err := conn.WriteMessage(websocket.TextMessage, append(
				append([]byte("00000001"), byte(core.MessageTypeFromBackWebSocketText)),
				[]byte("hello through tunnel")...,
			)); err != nil {
				errCh <- err
				return
			}
			frameType, payload, err = conn.ReadMessage()
			if err != nil {
				errCh <- err
				return
			}
			resultCh <- tunnelMessage{frameType: frameType, payload: payload}

			if err := conn.WriteMessage(websocket.BinaryMessage, append(
				append([]byte("00000001"), byte(core.MessageTypeFromBackWebSocketBinary)),
				[]byte{1, 2, 3, 4}...,
			)); err != nil {
				errCh <- err
				return
			}
			frameType, payload, err = conn.ReadMessage()
			if err != nil {
				errCh <- err
				return
			}
			resultCh <- tunnelMessage{frameType: frameType, payload: payload}

			if err := conn.WriteMessage(websocket.BinaryMessage, append(
				[]byte("00000001"),
				byte(core.MessageTypeFromBackWebSocketClose),
			)); err != nil {
				errCh <- err
				return
			}

			_ = conn.WriteControl(
				websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
				time.Now().Add(time.Second),
			)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer tunnelServer.Close()

	restoreHosts := overrideAPIHosts(tunnelServer.URL+"/oauth/", tunnelServer.URL+"/method/")
	defer restoreHosts()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	t.Setenv("PROXY_PORT", fmt.Sprintf("%d", proxyPort))
	t.Setenv("PROXY_HOST", proxyHost)

	session, err := VKTunnel(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}

	messages := make([]tunnelMessage, 0, 3)
	for len(messages) < 3 {
		select {
		case err := <-errCh:
			t.Fatal(err)
		case message := <-resultCh:
			messages = append(messages, message)
		case <-ctx.Done():
			t.Fatal("timed out waiting for tunneled websocket messages")
		}
	}

	if messages[0].frameType != websocket.TextMessage || !strings.Contains(string(messages[0].payload), "101 Switching Protocols") {
		t.Fatalf("unexpected websocket upgrade response: type=%d payload=%q", messages[0].frameType, string(messages[0].payload))
	}

	if messages[1].frameType != websocket.TextMessage {
		t.Fatalf("unexpected tunneled text frame type %d", messages[1].frameType)
	}
	if got := string(messages[1].payload); got != "00000001"+string(core.MessageTypeToSendWebSocket)+"hello through tunnel" {
		t.Fatalf("unexpected tunneled text payload %q", got)
	}

	if messages[2].frameType != websocket.BinaryMessage {
		t.Fatalf("unexpected tunneled binary frame type %d", messages[2].frameType)
	}
	expectedBinary := append(append([]byte("00000001"), byte(core.MessageTypeToSendWebSocket)), []byte{1, 2, 3, 4}...)
	if string(messages[2].payload) != string(expectedBinary) {
		t.Fatalf("unexpected tunneled binary payload %v", messages[2].payload)
	}

	if err := session.Wait(); err != nil {
		t.Fatal(err)
	}
}

func seedStoredAuth(t *testing.T, accessToken string, userID int) store.StoredUserData {
	t.Helper()

	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)

	userStore, err := store.OpenUserStore()
	if err != nil {
		t.Fatal(err)
	}

	stored := store.StoredUserData{
		AccessToken: accessToken,
		UserID:      userID,
	}
	if err := userStore.Save(stored); err != nil {
		t.Fatal(err)
	}

	return stored
}

func overrideAPIHosts(oauthBase string, apiBase string) func() {
	previousOAuth := api.OAuthHostBase
	previousAPI := api.APIHostBase
	api.OAuthHostBase = oauthBase
	api.APIHostBase = apiBase
	return func() {
		api.OAuthHostBase = previousOAuth
		api.APIHostBase = previousAPI
	}
}

func writeJSON(writer http.ResponseWriter, value any) {
	writer.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(writer).Encode(value)
}
