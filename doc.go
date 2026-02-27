// Package vktunnel provides the public API for the Go implementation of VK Tunnel.
//
// The repository is structured as:
//   - cmd/vkt: installable CLI entrypoint
//   - internal/core: shared types and constants
//   - internal/config: CLI/env/file settings parsing
//   - internal/api: VK OAuth and API HTTP client
//   - internal/auth: token persistence and auth flow
//   - internal/protocol: request/frame parsing helpers
//   - internal/proxy: local HTTP and WebSocket proxying
//   - internal/store: persistent user storage
//   - internal/tunnel: main tunnel session and protocol client
package vktunnel
