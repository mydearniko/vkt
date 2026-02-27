# vk-tunnel-client-go

Go implementation of the original `vk-tunnel-client` project.

## Layout

- `cmd/vkt`: CLI entrypoint
- `internal/core`: shared types and constants
- `internal/config`: config parsing and validation
- `internal/api`: VK HTTP client
- `internal/auth`: auth flow and token persistence
- `internal/protocol`: HTTP request parsing helpers
- `internal/proxy`: local HTTP and WebSocket proxies
- `internal/store`: local configstore-compatible persistence
- `internal/tunnel`: tunnel session orchestration

## Build

```bash
go build ./cmd/vkt
```

## Test

```bash
go test ./...
```

## Public package

The root package `github.com/VKCOM/vk-tunnel-client-go` intentionally stays small and re-exports the stable surface:

- `VKTunnel`
- `GetUserProxyAppSettings`
- `GetTunnelConnectionData`
- `ParseHTTPRequest`
- `NewHTTPProxy`
- `NewWSProxy`
- `NewTunnelClient`
