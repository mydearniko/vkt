package auth

import (
	"strings"
	"testing"

	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
)

func TestFormatTunnelConfigurationErrorIncludesStatusHintForAccessDenied(t *testing.T) {
	err := formatTunnelConfigurationError(15, "Access denied", core.UserProxyAppSettings{})
	if err == nil {
		t.Fatal("expected error")
	}

	message := err.Error()
	if !strings.Contains(message, "error_code=15") {
		t.Fatalf("missing error code in %q", message)
	}
	if !strings.Contains(message, "https://dev.vk.com/ru/libraries/tunnel") {
		t.Fatalf("missing docs link in %q", message)
	}
	if !strings.Contains(message, "set app_id") {
		t.Fatalf("missing app_id hint in %q", message)
	}
}

func TestFormatTunnelConfigurationErrorKeepsGenericMessageForOtherErrors(t *testing.T) {
	err := formatTunnelConfigurationError(5, "User authorization failed", core.UserProxyAppSettings{})
	if err == nil {
		t.Fatal("expected error")
	}

	message := err.Error()
	if !strings.Contains(message, `error_code=5`) {
		t.Fatalf("missing error code in %q", message)
	}
	if strings.Contains(message, "dev.vk.com/ru/libraries/tunnel") {
		t.Fatalf("unexpected docs hint in %q", message)
	}
}
