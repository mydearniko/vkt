package auth

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/VKCOM/vk-tunnel-client-go/internal/api"
	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
	"github.com/VKCOM/vk-tunnel-client-go/internal/logx"
	"github.com/VKCOM/vk-tunnel-client-go/internal/store"
)

func GetTunnelConnectionData(ctx context.Context, userSettings core.UserProxyAppSettings) (core.TunnelConnectionData, error) {
	userStore, err := store.OpenUserStore()
	if err != nil {
		return core.TunnelConnectionData{}, err
	}

	stored, err := userStore.Load()
	if err != nil {
		return core.TunnelConnectionData{}, err
	}

	client := api.NewClient()
	if stored.AccessToken == "" || stored.UserID == 0 {
		userData, err := authenticate(ctx, client, os.Stdin, os.Stdout)
		if err != nil {
			return core.TunnelConnectionData{}, err
		}

		stored = store.StoredUserData{
			AccessToken: userData.AccessToken,
			UserID:      userData.UserID,
		}
		if err := userStore.Save(stored); err != nil {
			return core.TunnelConnectionData{}, err
		}
	}

	tunnelData, err := client.FetchTunnelData(ctx, stored.AccessToken, userSettings)
	if err != nil {
		return core.TunnelConnectionData{}, err
	}

	if tunnelData.Error != nil {
		if tunnelData.Error.ErrorCode == core.OAuthUserRevokeTokenError {
			if clearErr := userStore.Clear(); clearErr != nil {
				return core.TunnelConnectionData{}, clearErr
			}

			fmt.Fprintln(os.Stdout, "Previous settings have been removed. Please authorize again and retry.")
			return GetTunnelConnectionData(ctx, userSettings)
		}

		return core.TunnelConnectionData{}, formatTunnelConfigurationError(
			tunnelData.Error.ErrorCode,
			tunnelData.Error.ErrorMsg,
			userSettings,
		)
	}

	if tunnelData.Response == nil {
		return core.TunnelConnectionData{}, fmt.Errorf("received empty tunnel configuration")
	}

	return core.TunnelConnectionData{
		TunnelToken: tunnelData.Response.Token,
		TunnelHost:  tunnelData.Response.Host,
		TunnelURL:   tunnelData.Response.TunnelURL,
		URL:         tunnelData.Response.URL,
		UserID:      stored.UserID,
	}, nil
}

func formatTunnelConfigurationError(
	errorCode int,
	errorMessage string,
	userSettings core.UserProxyAppSettings,
) error {
	base := fmt.Sprintf(
		"failed to fetch tunnel configuration from VK API: error_code=%d error_msg=%q",
		errorCode,
		errorMessage,
	)

	if errorCode == 15 && strings.EqualFold(errorMessage, "Access denied") {
		hints := []string{
			"VK's official tunnel docs currently report service unavailability due technical work: https://dev.vk.com/ru/libraries/tunnel",
		}

		if userSettings.AppID == nil {
			hints = append(
				hints,
				"if you are tunneling a Mini App or game, set app_id (and optionally endpoints) in vk-tunnel-config.json and ensure your VK account is an app administrator",
			)
		}

		return fmt.Errorf("%s. %s", base, strings.Join(hints, ". "))
	}

	return errors.New(base)
}

func authenticate(ctx context.Context, client *api.Client, in io.Reader, out io.Writer) (core.UserData, error) {
	authData, err := client.FetchAuthData(ctx)
	if err != nil {
		return core.UserData{}, err
	}

	if authData.Error != "" {
		return core.UserData{}, fmt.Errorf("failed auth code %s %s", authData.Error, authData.ErrorDescription)
	}

	return confirmAuth(ctx, client, in, out, authData.AuthCode, authData.DeviceID)
}

func confirmAuth(
	ctx context.Context,
	client *api.Client,
	in io.Reader,
	out io.Writer,
	authCode string,
	deviceID string,
) (core.UserData, error) {
	confirmAuthLink := api.OAuthHostBase + "code_auth?stage=check&code=" + authCode

	for {
		if err := promptAuthConfirmation(ctx, in, out, confirmAuthLink); err != nil {
			return core.UserData{}, err
		}

		response, err := client.FetchUserData(ctx, deviceID)
		if err != nil {
			if ctx.Err() != nil {
				return core.UserData{}, ctx.Err()
			}
			logx.Logger.Error("failed to request user data", "error", err)
			continue
		}

		if response.Error != "" {
			continue
		}

		return core.UserData{
			AccessToken: response.AccessToken,
			UserID:      response.UserID,
		}, nil
	}
}

func promptAuthConfirmation(ctx context.Context, in io.Reader, out io.Writer, link string) error {
	fmt.Fprintf(
		out,
		"Please open the following link in your browser and log in: %s\n\nOnly after you have confirmed authorization in your browser, press ENTER to continue.\n",
		link,
	)

	result := make(chan error, 1)
	go func() {
		reader := bufio.NewReader(in)
		_, err := reader.ReadString('\n')
		if errors.Is(err, io.EOF) {
			result <- nil
			return
		}
		result <- err
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-result:
		return err
	}
}
