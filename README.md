# V2Ray Tool

A desktop application for finding, analyzing, and managing V2Ray proxy configurations. Built with Go + Wails + Svelte.

## Features

- **Multi-source config fetching** — downloads configs from multiple public repositories (barry-far, mahdibland, yebekhe-PSG), collecting 2000+ servers
- **TCP availability check** — parallel TCP ping for all servers, filters out dead ones
- **Security scoring** — rates each server from 0 to 100 based on protocol (vless/trojan/vmess), TLS status, port, and transport type
- **Real-time TLS verification** — asynchronously validates TLS certificates and updates scores live
- **Country flags** — detects server location via IP2Location and displays country flags
- **Subscription export** — exports working configs as a base64 subscription link compatible with nekobox, v2rayN, Hiddify, and other clients. Supports filtering by top 100/500, security score, or TLS verification status
- **Auto-refresh** — automatically re-fetches configs on a configurable schedule (1h / 4h / 8h / 24h)
- **System tray** — runs in the background with a tray icon and show/quit menu
- **VPS setup** — connects to your VPS via SSH, installs V2Ray, generates a config and returns a ready-to-use vless:// link

## Tech Stack

- **Go** — backend logic, SSH, TCP checking, GeoIP, config generation
- **Wails v2** — bridges Go backend with web frontend
- **Svelte** — reactive UI
- **ip2location-go** — local GeoIP database
- **fyne.io/systray** — system tray support
- **golang.org/x/crypto/ssh** — VPS setup via SSH

## Getting Started

### Prerequisites

- Go 1.21+
- Node.js 18+
- Wails CLI: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- Download [IP2Location DB1.BIN](https://lite.ip2location.com/database/ip-country) and place it in the project root
- Place `v2ray.exe`, `geoip.dat`, `geosite.dat` in the project root (from [v2fly releases](https://github.com/v2fly/v2ray-core/releases))

### Run in dev mode
```bash
wails dev
```

### Build
```bash
wails build
```

## Project Structure
```
internal/
  fetcher/   — downloads configs from multiple sources
  parser/    — parses vmess/vless/trojan links
  checker/   — TCP ping, security scoring, TLS verification, GeoIP
  config/    — generates V2Ray JSON config
  vps/       — SSH connection and VPS setup
  tray/      — system tray
frontend/
  src/
    App.svelte — main UI
```

## Usage

1. Click **Find Servers** — the app fetches and checks all configs
2. Servers are sorted by latency. TLS-verified ones float to the top as verification completes
3. Click **Use** on any server to generate a `config.json` for v2ray
4. Use **Copy subscription link** to export configs to your preferred client (nekobox, v2rayN, etc.)
5. Use the **My VPS** tab to set up V2Ray on your own server via SSH
