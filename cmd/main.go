package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Phanile/gvpn/internal/app"
	"github.com/Phanile/gvpn/internal/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGINT)
	defer stop()

	fmt.Println("starting gvpn...")

	cfg := config.MustLoad()

	app.Run(ctx, cfg)

	fmt.Println("config data mode:" + cfg.Mode)
	fmt.Println("config data virtual address:" + cfg.VirtualAddress)
	fmt.Println("config data listen port:" + fmt.Sprint(cfg.ListenPort))

	<-ctx.Done()

	fmt.Println("exiting gvpn...")
}
