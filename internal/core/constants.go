package core

import "time"

const (
	UserStorageName   = "@vkontakte/vk-tunnel"
	UserSettingsFile  = "vk-tunnel-config.json"
	DefaultProxyPort  = 10888
	DefaultProxyHost  = "localhost"
	DefaultProxyWSOri = 1
	DefaultInsecure   = 0
	DefaultTimeoutMS  = 5000
	MaxTimeoutMS      = 15000
	MaxPort           = 65535

	OAuthHost = "https://oauth.vk.ru/"
	APIHost   = "https://api.vk.ru/method/"

	APIVersion                = "5.199"
	OAuthUserRevokeTokenError = 5
	TunnelAppID               = 7357112

	TunnelDataRequestRetries    = 3
	TunnelDataRequestRetryDelay = 2 * time.Second
)

var (
	OAuthHostBase = OAuthHost
	APIHostBase   = APIHost
)
