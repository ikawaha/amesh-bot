package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/ikawaha/amesh-bot/client"
)

const (
	envSlackAppToken = "SLACK_APP_TOKEN"
	envSlackBotToken = "SLACK_BOT_TOKEN"
)

func resolveTokens(args []string, getenv func(string) string) (appToken, botToken string, err error) {
	switch len(args) {
	case 2:
		appToken, botToken = args[0], args[1]
	case 0:
		appToken, botToken = getenv(envSlackAppToken), getenv(envSlackBotToken)
	default:
		return "", "", errors.New("expected 2 positional arguments or none when using environment variables")
	}
	if appToken == "" || botToken == "" {
		return "", "", fmt.Errorf("both app-level token (%s) and bot token (%s) are required", envSlackAppToken, envSlackBotToken)
	}
	return appToken, botToken, nil
}

func main() {
	var (
		debug     = flag.Bool("debug", false, "enable debug mode")
		staticImg = flag.Bool("static", false, "static image mode (no animation)")
	)
	flag.Usage = func() {
		_, _ = fmt.Fprintf(os.Stderr, "Usage: %s [options] [app-level-token slack-client-token]\n", os.Args[0])
		_, _ = fmt.Fprintf(os.Stderr, "\nOptions:\n")
		flag.PrintDefaults()
		_, _ = fmt.Fprintf(os.Stderr, "\nArguments:\n")
		_, _ = fmt.Fprintf(os.Stderr, "  app-level-token    Slack app level token (or set %s)\n", envSlackAppToken)
		_, _ = fmt.Fprintf(os.Stderr, "  slack-client-token Slack bot token (or set %s)\n", envSlackBotToken)
		_, _ = fmt.Fprintf(os.Stderr, "\nEnvironment Variables:\n")
		_, _ = fmt.Fprintf(os.Stderr, "  %s    Slack app level token (used when arguments are omitted)\n", envSlackAppToken)
		_, _ = fmt.Fprintf(os.Stderr, "  %s    Slack bot token (used when arguments are omitted)\n", envSlackBotToken)
	}
	flag.Parse()

	appToken, botToken, err := resolveTokens(flag.Args(), os.Getenv)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error: %v\n\n", err)
		flag.Usage()
		os.Exit(1)
	}

	bot, err := client.New(appToken, botToken, *debug, !*staticImg)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("^C exits")

	if err = bot.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
