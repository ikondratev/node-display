# node-display

Lightweight Linux hardware monitor for a 3.5" USB LCD display (480×320, Turing USB35INCHIPSV2).

![node-display dashboard](docs/preview.jpg)

## Features

- **CPU**: total and per-core utilization, model, topology, load averages (`/proc`)
- **Temperatures**: Linux `hwmon` sensors (`coretemp`, `iwlwifi`, `acpitz`)
- **Memory**: used/total and utilization bar (`/proc/meminfo`)
- **Display**: 480×320 landscape RGB565 over USB serial, optional PNG preview
- **Themes**: built-in background; override with the first `.png` in `./themes`

## Install

```bash
go install github.com/ikondratev/node-display/cmd/node-display@latest
```

Pin a release with a tag instead of `@latest`, for example `@v0.2.0`. The binary goes to `$(go env GOPATH)/bin`.

For a private repository, run once: `go env -w GOPRIVATE=github.com/ikondratev/*`.

## Usage

```bash
node-display                      # render to the USB display
node-display -preview frame.png   # also write every frame to a PNG
node-display -version
```

On Linux the user needs access to the serial port (`dialout` group). Without a display, one frame is written to `bin/hello.png`.

## Development

```bash
go run ./cmd/node-display
go test ./...
```
