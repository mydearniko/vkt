package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	vktunnel "github.com/VKCOM/vk-tunnel-client-go"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	session, err := vktunnel.VKTunnel(ctx, os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := session.Wait(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
