package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
)

func TestGetUserProxyAppSettingsCLIOverridesEnvAndFile(t *testing.T) {
	tempDir := t.TempDir()
	writeTestFile(t, filepath.Join(tempDir, core.UserSettingsFile), `{"host":"file-host","port":1111}`)

	previousDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(previousDir) }()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PROXY_HOST", "env-host")
	t.Setenv("PROXY_PORT", "2222")

	settings, err := GetUserProxyAppSettings([]string{
		"--host=cli-host",
		"--port=3333",
		"--http-protocol=https",
		"--ws-protocol=wss",
	})
	if err != nil {
		t.Fatal(err)
	}

	if settings.Host != "cli-host" {
		t.Fatalf("expected CLI host, got %q", settings.Host)
	}
	if settings.Port != 3333 {
		t.Fatalf("expected CLI port, got %d", settings.Port)
	}
	if settings.HTTPProtocol != core.HTTPProtocolHTTPS {
		t.Fatalf("expected https protocol, got %q", settings.HTTPProtocol)
	}
	if settings.WSProtocol != core.WSProtocolWSS {
		t.Fatalf("expected wss protocol, got %q", settings.WSProtocol)
	}
}

func TestGetUserProxyAppSettingsReadsEnv(t *testing.T) {
	t.Setenv("PROXY_HTTP_PROTO", "https")
	t.Setenv("PROXY_WS_PROTO", "wss")
	t.Setenv("PROXY_PORT", "4000")
	t.Setenv("PROXY_HOST", "envhost.local")
	t.Setenv("PROXY_WS_ORIGIN", "0")

	settings, err := GetUserProxyAppSettings(nil)
	if err != nil {
		t.Fatal(err)
	}

	if settings.HTTPProtocol != core.HTTPProtocolHTTPS {
		t.Fatalf("expected https protocol, got %q", settings.HTTPProtocol)
	}
	if settings.WSProtocol != core.WSProtocolWSS {
		t.Fatalf("expected wss protocol, got %q", settings.WSProtocol)
	}
	if settings.Port != 4000 {
		t.Fatalf("expected port 4000, got %d", settings.Port)
	}
	if settings.Host != "envhost.local" {
		t.Fatalf("expected env host, got %q", settings.Host)
	}
	if settings.WSOrigin != 0 {
		t.Fatalf("expected ws origin 0, got %d", settings.WSOrigin)
	}
}

func TestGetUserProxyAppSettingsValidatesInvalidCLI(t *testing.T) {
	if _, err := GetUserProxyAppSettings([]string{"--insecure=2"}); err == nil {
		t.Fatal("expected invalid insecure error")
	}

	if _, err := GetUserProxyAppSettings([]string{"--ws-origin="}); err == nil {
		t.Fatal("expected invalid ws-origin error")
	}

	if _, err := GetUserProxyAppSettings([]string{"--host=1"}); err == nil {
		t.Fatal("expected invalid host error")
	}
}

func writeTestFile(t *testing.T, path string, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}
