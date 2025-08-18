package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/ikawaha/amesh-bot/client"
)

func main() {
	var (
		debug     = flag.Bool("debug", false, "enable debug mode")
		staticImg = flag.Bool("static", false, "static image mode (no animation)")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] app-level-token slack-client-token\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nOptions:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nArguments:\n")
		fmt.Fprintf(os.Stderr, "  app-level-token    Slack app level token\n")
		fmt.Fprintf(os.Stderr, "  slack-client-token Slack bot token\n")
	}
	flag.Parse()

	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(1)
	}

	bot, err := client.New(flag.Arg(0), flag.Arg(1), *debug, !*staticImg)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("^C exits")

	if err = bot.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
