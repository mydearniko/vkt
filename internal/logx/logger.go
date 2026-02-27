package logx

import (
	"log/slog"
	"os"
	"strings"
)

var Logger = slog.New(
	slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: logLevel(),
	}),
)

func logLevel() slog.Level {
	if strings.EqualFold(os.Getenv("VK_TUNNEL_LOG_LEVEL"), "debug") {
		return slog.LevelDebug
	}

	return slog.LevelInfo
}
