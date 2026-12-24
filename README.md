# Tiny Tokyo Amesh Bot

A tiny Slack bot that provides Tokyo rainfall radar images using the [Tokyo Amesh](http://tokyo-ame.jwa.or.jp/) service. Built with the [otiai10/amesh](https://github.com/otiai10/amesh) library for reliable data fetching and image processing.

## Usage

### Command Line Options

```bash
# Build
go build -o amesh-bot .

# Default mode (animation) with CLI arguments
./amesh-bot <app-level-token> <slack-client-token>

# Or pass tokens via environment variables (recommended to avoid exposing tokens in process listings)
SLACK_APP_TOKEN=<app-level-token> SLACK_BOT_TOKEN=<slack-client-token> ./amesh-bot

# Show help
./amesh-bot -h
```

When positional arguments are provided, they take precedence over `SLACK_APP_TOKEN` and `SLACK_BOT_TOKEN`.

### Slack Commands

Once the bot is running in your Slack workspace:

- `/amesh` - Get the latest rainfall radar (format depends on startup mode)
- `/amesh version` - Display bot and library version information
