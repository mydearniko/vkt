package config

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
	"github.com/VKCOM/vk-tunnel-client-go/internal/logx"
)

type settingsOverlay struct {
	HTTPProtocol *core.HTTPProtocol
	WSProtocol   *core.WSProtocol
	Timeout      *int
	Host         *string
	Port         *int
	Insecure     *int
	WSOrigin     *int
	AppID        *int
	Staging      *bool
	Endpoints    *[]string
}

func GetUserProxyAppSettings(argv []string) (core.UserProxyAppSettings, error) {
	settings := defaultUserProxyAppSettings()

	fileOverlay, err := loadUserProxySettingsFile(filepath.Join(".", core.UserSettingsFile))
	if err != nil {
		return core.UserProxyAppSettings{}, err
	}
	applySettingsOverlay(&settings, fileOverlay)

	envOverlay, err := loadUserProxySettingsFromEnv()
	if err != nil {
		return core.UserProxyAppSettings{}, err
	}
	applySettingsOverlay(&settings, envOverlay)

	cliOverlay, err := parseUserProxySettingsCLI(argv)
	if err != nil {
		return core.UserProxyAppSettings{}, err
	}
	applySettingsOverlay(&settings, cliOverlay)

	if err := validateUserProxySettings(settings); err != nil {
		return core.UserProxyAppSettings{}, err
	}

	return settings, nil
}

func defaultUserProxyAppSettings() core.UserProxyAppSettings {
	return core.UserProxyAppSettings{
		HTTPProtocol: core.HTTPProtocolHTTP,
		WSProtocol:   core.WSProtocolWS,
		Timeout:      core.DefaultTimeoutMS,
		Host:         core.DefaultProxyHost,
		Port:         core.DefaultProxyPort,
		Insecure:     core.DefaultInsecure,
		WSOrigin:     core.DefaultProxyWSOri,
	}
}

func loadUserProxySettingsFile(path string) (settingsOverlay, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return settingsOverlay{}, nil
		}
		return settingsOverlay{}, err
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return settingsOverlay{}, err
	}

	return parseSettingsOverlay(raw)
}

func loadUserProxySettingsFromEnv() (settingsOverlay, error) {
	var overlay settingsOverlay

	if value, ok := os.LookupEnv("PROXY_HTTP_PROTO"); ok {
		proto := core.HTTPProtocol(value)
		overlay.HTTPProtocol = &proto
	}

	if value, ok := os.LookupEnv("PROXY_WS_PROTO"); ok {
		proto := core.WSProtocol(value)
		overlay.WSProtocol = &proto
	}

	if value, ok := os.LookupEnv("PROXY_TIMEOUT"); ok {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return settingsOverlay{}, fmt.Errorf("invalid PROXY_TIMEOUT: %w", err)
		}
		overlay.Timeout = &parsed
	}

	if value, ok := os.LookupEnv("PROXY_PORT"); ok {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return settingsOverlay{}, fmt.Errorf("invalid PROXY_PORT: %w", err)
		}
		overlay.Port = &parsed
	}

	if value, ok := os.LookupEnv("PROXY_HOST"); ok {
		overlay.Host = &value
	}

	if value, ok := os.LookupEnv("PROXY_WS_ORIGIN"); ok {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return settingsOverlay{}, fmt.Errorf("invalid PROXY_WS_ORIGIN: %w", err)
		}
		overlay.WSOrigin = &parsed
	}

	return overlay, nil
}

func parseUserProxySettingsCLI(argv []string) (settingsOverlay, error) {
	var overlay settingsOverlay
	var endpoints []string
	endpointsSet := false

	for index := 0; index < len(argv); index++ {
		arg := argv[index]
		if arg == "--" {
			break
		}
		if !strings.HasPrefix(arg, "--") {
			continue
		}

		keyValue := strings.TrimPrefix(arg, "--")
		negative := false
		if strings.HasPrefix(keyValue, "no-") {
			negative = true
			keyValue = strings.TrimPrefix(keyValue, "no-")
		}

		key := keyValue
		value := ""
		hasValue := false
		if before, after, ok := strings.Cut(keyValue, "="); ok {
			key = before
			value = after
			hasValue = true
		} else if index+1 < len(argv) && !strings.HasPrefix(argv[index+1], "--") {
			value = argv[index+1]
			hasValue = true
			index++
		}

		switch normalizeSettingKey(key) {
		case "http-protocol":
			valueString, err := requireCLIString(key, value, hasValue)
			if err != nil {
				return settingsOverlay{}, err
			}
			proto := core.HTTPProtocol(valueString)
			overlay.HTTPProtocol = &proto
		case "ws-protocol":
			valueString, err := requireCLIString(key, value, hasValue)
			if err != nil {
				return settingsOverlay{}, err
			}
			proto := core.WSProtocol(valueString)
			overlay.WSProtocol = &proto
		case "timeout":
			parsed, err := requireCLIInt(key, value, hasValue)
			if err != nil {
				return settingsOverlay{}, err
			}
			overlay.Timeout = &parsed
		case "host":
			valueString, err := requireCLIString(key, value, hasValue)
			if err != nil {
				return settingsOverlay{}, err
			}
			overlay.Host = &valueString
		case "port":
			parsed, err := requireCLIInt(key, value, hasValue)
			if err != nil {
				return settingsOverlay{}, err
			}
			overlay.Port = &parsed
		case "insecure":
			parsed, err := requireCLIInt(key, value, hasValue)
			if err != nil {
				return settingsOverlay{}, err
			}
			overlay.Insecure = &parsed
		case "ws-origin":
			parsed, err := requireCLIInt(key, value, hasValue)
			if err != nil {
				return settingsOverlay{}, err
			}
			overlay.WSOrigin = &parsed
		case "app-id":
			parsed, err := requireCLIInt(key, value, hasValue)
			if err != nil {
				return settingsOverlay{}, err
			}
			overlay.AppID = &parsed
		case "staging":
			parsed := true
			if negative {
				parsed = false
			} else if hasValue {
				valueBool, err := parseBool(value)
				if err != nil {
					return settingsOverlay{}, fmt.Errorf("invalid staging: %w", err)
				}
				parsed = valueBool
			}
			overlay.Staging = &parsed
		case "endpoints":
			if !hasValue {
				return settingsOverlay{}, fmt.Errorf("missing value for %q", key)
			}
			endpoints = append(endpoints, splitCSV(value)...)
			endpointsSet = true
		default:
		}
	}

	if endpointsSet {
		overlay.Endpoints = &endpoints
	}

	return overlay, nil
}

func parseSettingsOverlay(raw map[string]json.RawMessage) (settingsOverlay, error) {
	var overlay settingsOverlay

	for key, value := range raw {
		switch normalizeSettingKey(key) {
		case "http-protocol":
			parsed, err := parseJSONString(value)
			if err != nil {
				return settingsOverlay{}, fmt.Errorf("invalid http-protocol: %w", err)
			}
			proto := core.HTTPProtocol(parsed)
			overlay.HTTPProtocol = &proto
		case "ws-protocol":
			parsed, err := parseJSONString(value)
			if err != nil {
				return settingsOverlay{}, fmt.Errorf("invalid ws-protocol: %w", err)
			}
			proto := core.WSProtocol(parsed)
			overlay.WSProtocol = &proto
		case "timeout":
			parsed, err := parseJSONInt(value)
			if err != nil {
				return settingsOverlay{}, fmt.Errorf("invalid timeout: %w", err)
			}
			overlay.Timeout = &parsed
		case "host":
			parsed, err := parseJSONString(value)
			if err != nil {
				return settingsOverlay{}, fmt.Errorf("invalid host: %w", err)
			}
			overlay.Host = &parsed
		case "port":
			parsed, err := parseJSONInt(value)
			if err != nil {
				return settingsOverlay{}, fmt.Errorf("invalid port: %w", err)
			}
			overlay.Port = &parsed
		case "insecure":
			parsed, err := parseJSONInt(value)
			if err != nil {
				return settingsOverlay{}, fmt.Errorf("invalid insecure: %w", err)
			}
			overlay.Insecure = &parsed
		case "ws-origin":
			parsed, err := parseJSONInt(value)
			if err != nil {
				return settingsOverlay{}, fmt.Errorf("invalid ws-origin: %w", err)
			}
			overlay.WSOrigin = &parsed
		case "app-id":
			parsed, err := parseJSONInt(value)
			if err != nil {
				return settingsOverlay{}, fmt.Errorf("invalid app-id: %w", err)
			}
			overlay.AppID = &parsed
		case "staging":
			parsed, err := parseJSONBool(value)
			if err != nil {
				return settingsOverlay{}, fmt.Errorf("invalid staging: %w", err)
			}
			overlay.Staging = &parsed
		case "endpoints":
			parsed, err := parseJSONStrings(value)
			if err != nil {
				return settingsOverlay{}, fmt.Errorf("invalid endpoints: %w", err)
			}
			overlay.Endpoints = &parsed
		default:
		}
	}

	return overlay, nil
}

func normalizeSettingKey(key string) string {
	compact := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(key, "_", ""), "-", ""))

	switch compact {
	case "httpprotocol":
		return "http-protocol"
	case "wsprotocol":
		return "ws-protocol"
	case "wsorigin":
		return "ws-origin"
	case "appid":
		return "app-id"
	default:
		return strings.ToLower(strings.ReplaceAll(key, "_", "-"))
	}
}

func applySettingsOverlay(settings *core.UserProxyAppSettings, overlay settingsOverlay) {
	if overlay.HTTPProtocol != nil {
		settings.HTTPProtocol = *overlay.HTTPProtocol
	}
	if overlay.WSProtocol != nil {
		settings.WSProtocol = *overlay.WSProtocol
	}
	if overlay.Timeout != nil {
		settings.Timeout = *overlay.Timeout
	}
	if overlay.Host != nil {
		settings.Host = *overlay.Host
	}
	if overlay.Port != nil {
		settings.Port = *overlay.Port
	}
	if overlay.Insecure != nil {
		settings.Insecure = *overlay.Insecure
	}
	if overlay.WSOrigin != nil {
		settings.WSOrigin = *overlay.WSOrigin
	}
	if overlay.AppID != nil {
		value := *overlay.AppID
		settings.AppID = &value
	}
	if overlay.Staging != nil {
		value := *overlay.Staging
		settings.Staging = &value
	}
	if overlay.Endpoints != nil {
		settings.Endpoints = append([]string(nil), (*overlay.Endpoints)...)
	}
}

func validateUserProxySettings(settings core.UserProxyAppSettings) error {
	if settings.HTTPProtocol != core.HTTPProtocolHTTP && settings.HTTPProtocol != core.HTTPProtocolHTTPS {
		return fmt.Errorf("invalid httpProtocol: %s. must be 'http' or 'https'", settings.HTTPProtocol)
	}

	if settings.WSProtocol != core.WSProtocolWS && settings.WSProtocol != core.WSProtocolWSS {
		return fmt.Errorf("invalid wsProtocol: %s. must be 'ws' or 'wss'", settings.WSProtocol)
	}

	if settings.Timeout < 0 {
		return fmt.Errorf("invalid timeout: %d. must be a non-negative integer", settings.Timeout)
	}

	if settings.Timeout > core.MaxTimeoutMS {
		logx.Logger.Warn("timeout exceeds recommended limit", "timeout_ms", settings.Timeout, "max_timeout_ms", core.MaxTimeoutMS)
	}

	if strings.TrimSpace(settings.Host) == "" {
		return fmt.Errorf("invalid host: %q. must be a non-empty string", settings.Host)
	}

	if settings.Port < 1 || settings.Port > core.MaxPort {
		return fmt.Errorf("invalid port: %d. must be an integer between 1 and 65535", settings.Port)
	}

	if settings.Insecure != 0 && settings.Insecure != 1 {
		return fmt.Errorf("invalid insecure: %d. must be 0 or 1", settings.Insecure)
	}

	if settings.WSOrigin != 0 && settings.WSOrigin != 1 {
		return fmt.Errorf("invalid wsOrigin: %d. must be 0 or 1", settings.WSOrigin)
	}

	if settings.AppID != nil && *settings.AppID < 1 {
		return fmt.Errorf("invalid app_id: %d. must be a positive integer", *settings.AppID)
	}

	for _, endpoint := range settings.Endpoints {
		if endpoint == "" {
			return fmt.Errorf("invalid endpoints: endpoints must not contain empty values")
		}
	}

	return nil
}

func parseJSONString(raw json.RawMessage) (string, error) {
	var value string
	err := json.Unmarshal(raw, &value)
	return value, err
}

func parseJSONInt(raw json.RawMessage) (int, error) {
	var value int
	err := json.Unmarshal(raw, &value)
	return value, err
}

func parseJSONBool(raw json.RawMessage) (bool, error) {
	var value bool
	err := json.Unmarshal(raw, &value)
	return value, err
}

func parseJSONStrings(raw json.RawMessage) ([]string, error) {
	var values []string
	if err := json.Unmarshal(raw, &values); err == nil {
		return values, nil
	}

	var value string
	if err := json.Unmarshal(raw, &value); err == nil {
		return splitCSV(value), nil
	}

	return nil, fmt.Errorf("expected string array")
}

func parseBool(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes":
		return true, nil
	case "0", "false", "no":
		return false, nil
	default:
		return false, fmt.Errorf("unsupported boolean value %q", value)
	}
}

func splitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		result = append(result, trimmed)
	}

	return result
}

func requireCLIString(key string, value string, hasValue bool) (string, error) {
	if !hasValue {
		return "", fmt.Errorf("missing value for %q", key)
	}

	coerced := coerceCLIValue(value)
	valueString, ok := coerced.(string)
	if !ok {
		return "", fmt.Errorf("invalid %s: %v", key, coerced)
	}

	return valueString, nil
}

func requireCLIInt(key string, value string, hasValue bool) (int, error) {
	if !hasValue {
		return 0, fmt.Errorf("missing value for %q", key)
	}

	coerced := coerceCLIValue(value)
	switch typed := coerced.(type) {
	case int:
		return typed, nil
	case float64:
		if math.Trunc(typed) != typed {
			return 0, fmt.Errorf("invalid %s: %v", key, typed)
		}
		return int(typed), nil
	default:
		return 0, fmt.Errorf("invalid %s: %v", key, coerced)
	}
}

func coerceCLIValue(value string) any {
	if value == "" {
		return value
	}

	if parsedBool, err := parseBool(value); err == nil {
		return parsedBool
	}

	if parsedInt, err := strconv.Atoi(value); err == nil {
		return parsedInt
	}

	if parsedFloat, err := strconv.ParseFloat(value, 64); err == nil {
		return parsedFloat
	}

	return value
}
