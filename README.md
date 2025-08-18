# Tiny Tokyo Amesh Bot

A tiny Slack bot that provides Tokyo rainfall radar images using the [Tokyo Amesh](http://tokyo-ame.jwa.or.jp/) service. Built with the [otiai10/amesh](https://github.com/otiai10/amesh) library for reliable data fetching and image processing.

## Usage

### Command Line Options

```bash
# Default mode (animation)
./amesh-bot <app-level-token> <slack-client-token>

# Show help
./amesh-bot -h
```

### Slack Commands

Once the bot is running in your Slack workspace:

- `/amesh` - Get the latest rainfall radar (format depends on startup mode)
- `/amesh version` - Display bot and library version information
