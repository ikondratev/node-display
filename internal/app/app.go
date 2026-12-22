package app

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.bug.st/serial"

	"github.com/ikondratev/node-display/internal/collector"
	"github.com/ikondratev/node-display/internal/display"
	"github.com/ikondratev/node-display/internal/model"
	"github.com/ikondratev/node-display/internal/renderer"
)

const (
	collectInterval    = time.Second
	renderInterval     = renderer.BlinkPeriod
	DefaultPreviewPath = "bin/hello.png"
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
	portPath, err := display.FindDisplayPort()
	if err != nil {
		log.Printf("display not used: %v", err)
		if a.previewPath == "" {
			a.previewPath = DefaultPreviewPath
		}
		log.Printf("writing preview to %s", a.previewPath)
		return a.renderOnce(nil)
	}

	port, err := display.OpenPort(portPath)
	if err != nil {
		return fmt.Errorf("open display %s: %w", portPath, err)
	}
	defer func() {
		if err := port.Close(); err != nil {
			log.Printf("close display port: %v", err)
		}
	}()

	if err := a.renderOnce(port); err != nil {
		return fmt.Errorf("first frame: %w", err)
	}

	ticker := time.NewTicker(a.renderInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Printf("shutting down")
			return nil
		case <-ticker.C:
			if err := a.renderOnce(port); err != nil {
				log.Printf("render frame: %v", err)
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

	return display.ShowFrame(port, frame)
}
