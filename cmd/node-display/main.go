package main

import (
	"log"

	"github.com/ikondratev/node-display/internal/display"
	"github.com/ikondratev/node-display/internal/renderer"
)

func main() {
	frame := renderer.NewFrame()
	if err := display.WritePNG("bin/hello.png", frame); err != nil {
		log.Fatal(err)
	}

	port, err := display.FindDisplayPort()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("display port: %s", port)

	portHandle, err := display.OpenPort(port)
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		if err := portHandle.Close(); err != nil {
			log.Printf("close display port: %v", err)
		}
	}()

	if err := display.ShowFrame(portHandle, frame); err != nil {
		log.Fatal(err)
	}

	log.Printf("frame sent")
}
