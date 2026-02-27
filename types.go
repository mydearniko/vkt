package vktunnel

import "github.com/VKCOM/vk-tunnel-client-go/internal/core"

type HTTPProtocol = core.HTTPProtocol
type WSProtocol = core.WSProtocol
type MessageType = core.MessageType
type HeaderMap = core.HeaderMap
type ParsedRequest = core.ParsedRequest
type UserProxyAppSettings = core.UserProxyAppSettings
type TunnelConnectionData = core.TunnelConnectionData
type UserData = core.UserData
type ProxiedNetworkPacket = core.ProxiedNetworkPacket
type SendResponseToProxyServer = core.SendResponseToProxyServer

const (
	HTTPProtocolHTTP  = core.HTTPProtocolHTTP
	HTTPProtocolHTTPS = core.HTTPProtocolHTTPS

	WSProtocolWS  = core.WSProtocolWS
	WSProtocolWSS = core.WSProtocolWSS

	MessageTypeToSendHTTP      = core.MessageTypeToSendHTTP
	MessageTypeToSendWebSocket = core.MessageTypeToSendWebSocket

	MessageTypeFromBackHTTP            = core.MessageTypeFromBackHTTP
	MessageTypeFromBackWebSocketText   = core.MessageTypeFromBackWebSocketText
	MessageTypeFromBackWebSocketBinary = core.MessageTypeFromBackWebSocketBinary
	MessageTypeFromBackWebSocketClose  = core.MessageTypeFromBackWebSocketClose
)

const (
	UserStorageName   = core.UserStorageName
	UserSettingsFile  = core.UserSettingsFile
	DefaultProxyPort  = core.DefaultProxyPort
	DefaultProxyHost  = core.DefaultProxyHost
	DefaultProxyWSOri = core.DefaultProxyWSOri
	DefaultInsecure   = core.DefaultInsecure
	DefaultTimeoutMS  = core.DefaultTimeoutMS
	MaxTimeoutMS      = core.MaxTimeoutMS
	MaxPort           = core.MaxPort

	OAuthHost = core.OAuthHost
	APIHost   = core.APIHost

	APIVersion                = core.APIVersion
	OAuthUserRevokeTokenError = core.OAuthUserRevokeTokenError
	TunnelAppID               = core.TunnelAppID
)
