package core

type HTTPProtocol string

const (
	HTTPProtocolHTTP  HTTPProtocol = "http"
	HTTPProtocolHTTPS HTTPProtocol = "https"
)

type WSProtocol string

const (
	WSProtocolWS  WSProtocol = "ws"
	WSProtocolWSS WSProtocol = "wss"
)

type MessageType byte

const (
	MessageTypeToSendHTTP      MessageType = '\x00'
	MessageTypeToSendWebSocket MessageType = '\x01'

	MessageTypeFromBackHTTP            MessageType = '\x00'
	MessageTypeFromBackWebSocketText   MessageType = '\x01'
	MessageTypeFromBackWebSocketBinary MessageType = '\x02'
	MessageTypeFromBackWebSocketClose  MessageType = '\x08'
)

type ParsedRequest struct {
	Method  string
	URI     string
	Headers HeaderMap
	Body    []byte
}

type UserProxyAppSettings struct {
	HTTPProtocol HTTPProtocol
	WSProtocol   WSProtocol
	Timeout      int
	Host         string
	Port         int
	Insecure     int
	WSOrigin     int
	AppID        *int
	Staging      *bool
	Endpoints    []string
}

type TunnelConnectionData struct {
	TunnelHost  string
	TunnelURL   string
	TunnelToken string
	URL         string
	UserID      int
}

type UserData struct {
	AccessToken string
	UserID      int
}

type ProxiedNetworkPacket struct {
	Seq                string
	Payload            []byte
	Endpoint           string
	MessageType        MessageType
	IsWebSocketUpgrade bool
	ParsedRequest      ParsedRequest
}

type SendResponseToProxyServer func(frameType int, data []byte) error

type vkAuthError struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}
