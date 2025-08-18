# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Slack bot written in Go that provides Tokyo rain radar images from Tokyo Amesh (http://tokyo-ame.jwa.or.jp/). The bot listens for mentions or slash commands and returns the latest rain radar composite image.

## Commands

### Build and Run
```bash
go build -o amesh-bot .
./amesh-bot <app-level-token> <slack-client-token>
```

### Linting
```bash
golangci-lint run
```

### Dependencies
```bash
go mod download
go mod tidy
```

### Release Build
Uses GoReleaser configuration (`.goreleaser.yml`):
```bash
goreleaser build --snapshot --clean
```

## Architecture

### Core Components

- **main.go**: Entry point that initializes the bot with tokens and starts the event loop
- **client/bot.go**: Main bot implementation using Slack's Socket Mode API
- **client/handler.go**: Event handlers for Slack messages and slash commands
- **client/amesh.go**: Rain radar image fetching and composition from Tokyo Amesh
- **client/context.go**: Context management for version tracking

### Bot Functionality

When mentioned or invoked via slash command, the bot:
1. Fetches the latest rain radar data from Tokyo Amesh
2. Composes three layers: terrain map, rain mesh data, and location labels
3. Generates a PNG composite image
4. Posts the image to Slack with appropriate metadata

### Image Composition

The bot fetches and combines three image layers from Tokyo Amesh:
- **Terrain map** (`/map/map000.jpg`): Base geographical layer
- **Rain mesh** (`/mesh/000/YYYYMMDDHHMM.gif`): Current precipitation data
- **Location labels** (`/map/msk000.png`): City names and prefecture boundaries

### Key Dependencies

- `github.com/slack-go/slack`: Slack API client with Socket Mode support
- Standard Go libraries: `image`, `net/http`, `time` for image processing and HTTP requests

### External Requirements

- Internet access to fetch images from Tokyo Amesh (http://tokyo-ame.jwa.or.jp/)
- Slack app with Socket Mode enabled and proper OAuth scopes

## Development Notes

- Uses Go 1.24.5
- No test files present in codebase
- Linting configured with golangci-lint using moderate complexity rules
- Built for Linux/amd64 in release configuration
- Rain data updates every 5 minutes, timestamps are rounded to 5-minute intervals