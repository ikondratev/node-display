# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

## [0.4.0] - 2026-12-23

### Added
- Display reconnect loop: rediscover and reopen the USB LCD after unplug, power loss, or a failed serial write.
- Exponential backoff from 1s to 5s while the display is missing.

## [0.3.0] - 2026-12-23

### Added
- Network metrics collector: active interface, link status, IPv4, and RX/TX throughput from `/proc/net/dev` and `/proc/net/route`.
- Dashboard network section with interface name, IPv4 address, and RX/TX rates.

## [0.2.0] - 2026-12-22

### Added
- Memory metrics collector (`/proc/meminfo`: total, available, used, utilization) and segmented RAM utilization bar.
- Five-zone dashboard layout (Header, CPU, Temperatures, Memory, Network) with a high-contrast palette.
- Linux `hwmon` temperature collector: `coretemp` (`PKG`, `CORE*`), `iwlwifi` (`WiFi`), `acpitz` (`ACPI*`).
- Built-in background theme embedded in the binary; override with the first PNG in `./themes`.
- Install via `go install github.com/ikondratev/node-display/cmd/node-display@<tag>`.

### Changed
- PNG preview is written only with `-preview` while a display is connected; the preview directory is created automatically.

## [0.1.0] - 2026-12-22

### Added
- Project structure, `model.Gauge` with explicit availability states, and `model.Snapshot` (`DIS-0001`).
- USB LCD discovery, serial transport (RGB565 landscape), and PNG preview rendering (`DIS-0002`).
- Live CPU collector (`/proc/stat`, `/proc/cpuinfo`, `/proc/loadavg`), `gomono` text, live status indicator (`DIS-0003`).
