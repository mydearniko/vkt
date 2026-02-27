package tunnel

import (
	"sync"

	"github.com/gorilla/websocket"
)

type tunnelSocket struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

func newTunnelSocket(conn *websocket.Conn) *tunnelSocket {
	return &tunnelSocket{conn: conn}
}

func (s *tunnelSocket) ReadMessage() (int, []byte, error) {
	return s.conn.ReadMessage()
}

func (s *tunnelSocket) Send(frameType int, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn.WriteMessage(frameType, append([]byte(nil), data...))
}

func (s *tunnelSocket) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn.Close()
}
