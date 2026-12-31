package app

import (
	"context"
	"fmt"
	"log"
	"runtime"
	"time"

	"go.bug.st/serial"

	"github.com/ikondratev/node-display/internal/collector"
	"github.com/ikondratev/node-display/internal/display"
	"github.com/ikondratev/node-display/internal/model"
	"github.com/ikondratev/node-display/internal/renderer"
)

const (
	collectInterval     = time.Second
	renderInterval      = renderer.BlinkPeriod
	reconnectMinBackoff = time.Second
	reconnectMaxBackoff = 5 * time.Second
	displayWriteTimeout = 2 * time.Second
	DefaultPreviewPath  = "bin/hello.png"
)

type App struct {
	previewPath     string
	collectInterval time.Duration
	renderInterval  time.Duration
	host            *collector.Host

	snapshot    model.Snapshot
	hasSnapshot bool
	lastCollect time.Time
}

func New(previewPath string) *App {
	return &App{
		previewPath:     previewPath,
		host:            collector.NewHost("/proc"),
		collectInterval: collectInterval,
		renderInterval:  renderInterval,
	}
}

func (a *App) Run(ctx context.Context) error {
	if runtime.GOOS != "linux" {
		return a.runPreviewOnly()
	}

	backoff := reconnectMinBackoff
	for {
		if ctx.Err() != nil {
			log.Printf("shutting down")
			return nil
		}

		portPath, err := display.FindDisplayPort()
		if err != nil {
			log.Printf("display not found: %v", err)
			if !wait(ctx, backoff) {
				log.Printf("shutting down")
				return nil
			}

			backoff = nextBackoff(backoff)
			continue
		}

		port, err := display.OpenPort(portPath)
		if err != nil {
			log.Printf("open display %s: %v", portPath, err)
			if !wait(ctx, backoff) {
				log.Printf("shutting down")
				return nil
			}
			backoff = nextBackoff(backoff)
			continue
		}

		log.Printf("display connected: %s", portPath)
		err = a.serveDisplay(ctx, port)
		if closeErr := port.Close(); closeErr != nil {
			log.Printf("close display port: %v", closeErr)
		}

		if ctx.Err() != nil {
			log.Printf("shutting down")
			return nil
		}

		log.Printf("display disconnected: %v", err)
		backoff = reconnectMinBackoff
		if !wait(ctx, backoff) {
			log.Printf("shutting down")
			return nil
		}
	}
}

func (a *App) runPreviewOnly() error {
	if a.previewPath == "" {
		a.previewPath = DefaultPreviewPath
	}

	log.Printf("writing preview to %s", a.previewPath)

	return a.renderOnce(nil)
}

func wait(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func nextBackoff(duration time.Duration) time.Duration {
	duration *= 2

	if duration > reconnectMaxBackoff {
		return reconnectMaxBackoff
	}

	if duration < reconnectMinBackoff {
		return reconnectMinBackoff
	}

	return duration
}

func (a *App) serveDisplay(ctx context.Context, port serial.Port) error {
	if err := a.renderOnce(port); err != nil {
		return err
	}

	timer := time.NewTicker(a.renderInterval)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
			if err := a.renderOnce(port); err != nil {
				return err
			}
		}
	}
}

func (a *App) renderOnce(port serial.Port) error {
	now := time.Now().UTC()

	if !a.hasSnapshot || now.Sub(a.lastCollect) >= a.collectInterval {
		a.snapshot = a.host.Collect(now)
		a.lastCollect = now
		a.hasSnapshot = true
	}

	snapshot := a.snapshot
	snapshot.CollectedAt = now

	frame, err := renderer.Render(snapshot)
	if err != nil {
		return fmt.Errorf("render: %w", err)
	}

	if a.previewPath != "" {
		if err := display.WritePNG(a.previewPath, frame); err != nil {
			return fmt.Errorf("write preview: %w", err)
		}
	}

	if port == nil {
		return nil
	}

	// return display.ShowFrame(port, frame)

	start := time.Now()
	err = display.ShowFrame(port, frame)
	log.Printf("show frame took %s", time.Since(start))
	return err
}
