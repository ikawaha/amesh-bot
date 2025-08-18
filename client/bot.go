package client

import (
	"context"
	"fmt"
	debugpkg "runtime/debug"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

type Bot struct {
	client        *socketmode.Client
	id            string
	animationMode bool
}

type Versions struct {
	Bot string
}

func New(appToken, botToken string, debug bool, animationMode bool) (*Bot, error) {
	c := slack.New(
		botToken,
		slack.OptionAppLevelToken(appToken),
		slack.OptionDebug(debug),
	)
	resp, err := c.AuthTest()
	if err != nil {
		return nil, fmt.Errorf("slack-client-token is invalid: %w", err)
	}
	bot := socketmode.New(c, socketmode.OptionDebug(debug))
	return &Bot{
		client:        bot,
		id:            fmt.Sprintf("<@%v>", resp.UserID),
		animationMode: animationMode,
	}, nil
}

func (bot Bot) Run(ctx context.Context) error {
	v := bot.version()
	ctx = WithBotVersion(ctx, v.bot)
	ctx = WithAmeshVersion(ctx, v.amesh)
	h := socketmode.NewSocketmodeHandler(bot.client)
	h.Handle(socketmode.EventTypeSlashCommand, newSlashCommandAmeshHandlerFunc(ctx, bot.animationMode))
	h.HandleDefault(defaultHandler)

	return h.RunEventLoopContext(ctx)
}

type version struct {
	bot   string
	amesh string
}

func (bot Bot) version() version {
	ret := version{
		bot:   develVersion,
		amesh: "unknown",
	}
	info, ok := debugpkg.ReadBuildInfo()
	if ok {
		ret.bot = info.Main.Version
		for _, dep := range info.Deps {
			if dep.Path == "github.com/otiai10/amesh" {
				ret.amesh = dep.Version
				break
			}
		}
	}
	return ret
}
