package main

import (
	"context"

	"github.com/therenotomorrow/edd/internal/app"
	"github.com/therenotomorrow/edd/internal/settings"
)

func main() {
	cfg := settings.Must()
	ctx := context.Background()

	app.Default(cfg).Run(ctx)
}
