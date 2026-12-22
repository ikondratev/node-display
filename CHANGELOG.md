
---

### `CHANGELOG.md`

```markdown
# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

### Added
- Five-zone dashboard layout (Header, CPU, Temperatures, Memory, Network) with updated high-contrast palette.
- Linux `hwmon` temperature collector supporting `coretemp` (`PKG`, `CORE*`), `iwlwifi` (`WiFi`), and `acpitz` (`ACPI*`).
- Custom PNG background support via `internal/themes/`.

## [0.1.0] - 2026-12-22

### Added
- Initial project structure, `model.Gauge` with explicit availability states (`unknown`, `ok`, `unavailable`, `stale`), and `model.Snapshot` (`DIS-0001`).
- USB LCD discovery, serial transport (RGB565 landscape), and local PNG preview rendering (`DIS-0002`).
- Live CPU metrics collector (`/proc/stat`, `/proc/cpuinfo`, `/proc/loadavg`), `gomono` text rendering, and live status indicator (`DIS-0003`).