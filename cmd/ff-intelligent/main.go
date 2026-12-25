package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"ff-intelligent-mygo/internal/cli"
	"ff-intelligent-mygo/internal/uiapp"
)

func main() {
	args := os.Args[1:]
	if cli.ShouldLaunchGUI(args) {
		if err := uiapp.Run(); err != nil {
			os.Stderr.WriteString("GUI failed: " + err.Error() + "\n")
			os.Exit(cli.ExitRuntime)
		}
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	code := cli.Run(ctx, args, os.Stdout, os.Stderr)
	os.Exit(code)
}
