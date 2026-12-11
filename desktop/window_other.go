//go:build !windows

package main

import (
	"context"
	"log"

	"github.com/wailsapp/wails/v2/pkg/options"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func configureStartupWindow(app *options.App) {
	ready := app.OnDomReady
	app.StartHidden = true
	app.OnDomReady = func(ctx context.Context) {
		screens, err := wailsruntime.ScreenGetAll(ctx)
		if err != nil {
			log.Printf("startup screen: %v", err)
		} else {
			for _, screen := range screens {
				if screen.IsCurrent {
					_, _, width, height := startupBounds(0, 0, screen.Size.Width, screen.Size.Height)
					wailsruntime.WindowSetMinSize(ctx, min(640, width), min(480, height))
					wailsruntime.WindowSetSize(ctx, width, height)
					wailsruntime.WindowCenter(ctx)
					break
				}
			}
		}
		wailsruntime.WindowShow(ctx)
		if ready != nil {
			ready(ctx)
		}
	}
}
