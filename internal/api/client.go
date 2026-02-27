package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
)

var (
	OAuthHostBase = core.OAuthHostBase
	APIHostBase   = core.APIHostBase
)

type Client struct {
	client *http.Client
}

type FetchAuthDataResponse struct {
	AuthCode         string `json:"auth_code"`
	DeviceID         string `json:"device_id"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

type FetchUserDataResponse struct {
	UserID           int    `json:"user_id"`
	AccessToken      string `json:"access_token"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

type FetchTunnelDataResponse struct {
	Response *struct {
		TunnelURL string `json:"tunnel_url"`
		Token     string `json:"token"`
		Host      string `json:"host"`
		URL       string `json:"url"`
	} `json:"response"`
	Error *struct {
		ErrorCode int    `json:"error_code"`
		ErrorMsg  string `json:"error_msg"`
	} `json:"error"`
}

func NewClient() *Client {
	return &Client{
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (c *Client) FetchAuthData(ctx context.Context) (FetchAuthDataResponse, error) {
	var response FetchAuthDataResponse
	err := c.getJSON(ctx, OAuthHostBase+"get_auth_code?scope=offline&client_id="+strconv.Itoa(core.TunnelAppID), &response)
	return response, err
}

func (c *Client) FetchUserData(ctx context.Context, deviceID string) (FetchUserDataResponse, error) {
	var response FetchUserDataResponse
	err := c.getJSON(ctx, OAuthHostBase+"code_auth_token?device_id="+url.QueryEscape(deviceID)+"&client_id="+strconv.Itoa(core.TunnelAppID), &response)
	return response, err
}

func (c *Client) FetchTunnelData(
	ctx context.Context,
	accessToken string,
	settings core.UserProxyAppSettings,
) (FetchTunnelDataResponse, error) {
	params := url.Values{}
	params.Set("access_token", accessToken)
	params.Set("version", "1")
	params.Set("v", core.APIVersion)
	if settings.AppID != nil {
		params.Set("app_id", strconv.Itoa(*settings.AppID))
	}
	if settings.Staging != nil && *settings.Staging {
		params.Set("staging", strconv.FormatBool(*settings.Staging))
	}
	if settings.Endpoints != nil {
		params.Set("endpoints", joinCSV(settings.Endpoints))
	}

	var response FetchTunnelDataResponse
	err := c.getJSON(ctx, APIHostBase+"apps.getTunnelToken?"+params.Encode(), &response)
	return response, err
}

func (c *Client) getJSON(ctx context.Context, requestURL string, target any) error {
	var lastErr error

	for attempt := 0; attempt <= core.TunnelDataRequestRetries; attempt++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
		if err != nil {
			return err
		}

		response, err := c.client.Do(request)
		if err == nil {
			lastErr = readJSONResponse(response, target)
			if lastErr == nil {
				return nil
			}
			if response.StatusCode < http.StatusInternalServerError && response.StatusCode != http.StatusTooManyRequests {
				return lastErr
			}
		} else {
			lastErr = err
		}

		if attempt == core.TunnelDataRequestRetries {
			break
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(core.TunnelDataRequestRetryDelay):
		}
	}

	return lastErr
}

func readJSONResponse(response *http.Response, target any) error {
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	if response.StatusCode >= http.StatusInternalServerError || response.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("unexpected API status %d", response.StatusCode)
	}

	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("failed to decode API response: %w", err)
	}

	return nil
}

func joinCSV(values []string) string {
	if len(values) == 0 {
		return ""
	}

	result := values[0]
	for _, value := range values[1:] {
		result += "," + value
	}

	return result
}
