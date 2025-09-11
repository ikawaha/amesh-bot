# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Slack bot written in Go that provides Tokyo rain radar images from Tokyo Amesh (http://tokyo-ame.jwa.or.jp/). The bot listens for slash commands and returns the latest rain radar composite image or animated GIF. It supports both static PNG images and animated GIF modes.

## Commands

### Build and Run
```bash
go build -o amesh-bot .
./amesh-bot <app-level-token> <slack-client-token>

# With options
./amesh-bot -debug <app-level-token> <slack-client-token>
./amesh-bot -static <app-level-token> <slack-client-token>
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

- **main.go**: Entry point that parses command-line flags (-debug, -static) and initializes the bot with tokens
- **client/bot.go**: Main bot implementation using Slack's Socket Mode API with version tracking
- **client/handler.go**: Event handlers for slash commands with branching logic for different modes
- **client/amesh.go**: Rain radar image fetching and composition using the otiai10/amesh library
- **client/context.go**: Context management for version tracking of both bot and amesh library

### Bot Functionality

The bot supports two operation modes:
1. **Animation mode** (default): Returns animated GIF showing 40 minutes of radar history
2. **Static mode** (-static flag): Returns single PNG image of current conditions

When invoked via `/amesh` slash command:
- Posts initial acknowledgment message to channel
- Fetches latest rain radar data using otiai10/amesh library
- Generates either PNG (static) or GIF (animation) composite image
- Posts image as reply in thread of initial message using ThreadTimestamp
- Special `/amesh version` command returns bot and library version info in thread

### Image Processing

Uses the otiai10/amesh library which handles:
- Fetching from Tokyo Amesh service endpoints
- Merging terrain maps, rain mesh data, and location labels
- Image encoding to PNG or animated GIF formats
- Time-based data retrieval with 5-minute intervals

### Key Dependencies

- `github.com/otiai10/amesh v1.4.0`: Core library for Tokyo Amesh data fetching and image processing
- `github.com/slack-go/slack v0.17.3`: Slack API client with Socket Mode support
- Standard Go libraries: `image/png`, `image/gif`, `bytes` for image handling

### External Requirements

- Internet access to fetch images from Tokyo Amesh service
- Slack app with Socket Mode enabled and proper OAuth scopes
- Two tokens required: app-level token and bot token

## Development Notes

- Uses Go 1.24.5
- No test files present in codebase
- Linting configured with golangci-lint using standard rules
- Built for Linux/amd64 in release configuration
- Version information extracted from build metadata and dependency versions
- Error handling includes Japanese error messages for user-facing responses

### Threading Implementation

All bot responses are organized using Slack threads:
- Initial slash command triggers a parent message with the command text
- All subsequent responses (images, errors, version info) are posted as thread replies
- Functions accept `threadTimestamp` parameter to maintain thread continuity
- Uses `slack.MsgOptionTS()` for text messages and `ThreadTimestamp` field for file uploads