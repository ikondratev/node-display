# node-display

Lightweight Linux hardware monitor for a 3.5" USB LCD display (480×320, Turing USB35INCHIPSV2).

## Features

- **CPU**: total and per-core utilization (`/proc/stat`), model and topology (`/proc/cpuinfo`), load averages (`/proc/loadavg`)
- **Temperatures**: Linux `hwmon` sensors (`coretemp` package & cores, `iwlwifi`, `acpitz`)
- **Display**: 480×320 landscape RGB565 output over USB serial, plus local PNG preview (`bin/hello.png`)
- **Themes**: optional PNG background from `internal/themes/` (first `.png` alphabetically; falls back to solid navy)

## Quick Start

```bash
go run ./cmd/node-display