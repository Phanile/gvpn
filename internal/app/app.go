package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/Phanile/gvpn/internal/config"
)

func Run(ctx context.Context, cfg *config.Config) error {
	switch cfg.Mode {
	case config.ModeServer:
		return errors.New("server mode not implemented")
	case config.ModeClient:
		return errors.New("client mode not implemented")
	default:
		return fmt.Errorf("invalid mode: %s", cfg.Mode)
	}
}
