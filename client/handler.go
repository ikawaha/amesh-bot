package client

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

func newSlashCommandAmeshHandlerFunc(ctx context.Context, animationMode bool) socketmode.SocketmodeHandlerFunc {
	return func(event *socketmode.Event, client *socketmode.Client) {
		ev, ok := event.Data.(slack.SlashCommand)
		if !ok {
			client.Debugf("skipped command: %v", event)
		}
		client.Ack(*event.Request)
		_, timestamp, err := client.PostMessage(ev.ChannelID, slack.MsgOptionText(ev.Command, false))
		if err != nil {
			client.Debugf("failed to post message: %v", err)
			return
		}
		// テキストパラメータに応じて処理を分岐
		if ev.Text == "version" {
			ack(ctx, client, ev.ChannelID, timestamp)
			return
		}
		if animationMode {
			postAmeshAnimationResult(ctx, client, ev.ChannelID, timestamp)
			return
		}
		postAmeshResult(ctx, client, ev.ChannelID, timestamp)
	}
}

func defaultHandler(event *socketmode.Event, client *socketmode.Client) {
	// fmt.Fprintf(os.Stderr, "Unexpected event type received: %s\n", evt.Type)
	client.Debugf("skip event: %v", event.Type)
}

func postAmeshResult(ctx context.Context, client *socketmode.Client, channel string, threadTimestamp string) {
	result, err := GetAmeshImage()
	if err != nil {
		log.Printf("create amesh image error, %v", err)
		msg := fmt.Sprintf("雨雲レーダーの取得に失敗しました: %q", err)
		if _, _, err := client.PostMessage(channel, slack.MsgOptionText(msg, false), slack.MsgOptionTS(threadTimestamp)); err != nil {
			log.Printf("post message failed: %v", err)
		}
		return
	}
	if _, err = client.UploadFileV2Context(ctx, slack.UploadFileV2Parameters{
		FileSize:        result.Image.Len(),
		Reader:          result.Image,
		Filename:        "amesh_" + time.Now().Format("20060102150405") + ".png",
		Title:           "TOKYO Amesh",
		Channel:         channel,
		AltTxt:          "雨雲レーダー画像",
		InitialComment:  result.Time.Format(time.RFC3339),
		ThreadTimestamp: threadTimestamp,
	}); err != nil {
		log.Printf("upload amesh image error, %v", err)
	}
}

func postAmeshAnimationResult(ctx context.Context, client *socketmode.Client, channel string, threadTimestamp string) {
	result, err := GetAmeshAnimationGif()
	if err != nil {
		log.Printf("create amesh animation error, %v", err)
		msg := fmt.Sprintf("failed to create amesh animation: %q", err)
		if _, _, err := client.PostMessage(channel, slack.MsgOptionText(msg, false), slack.MsgOptionTS(threadTimestamp)); err != nil {
			log.Printf("post message failed: %v", err)
		}
		return
	}
	if _, err = client.UploadFileV2Context(ctx, slack.UploadFileV2Parameters{
		FileSize:        result.Image.Len(),
		Reader:          result.Image,
		Filename:        "amesh_" + time.Now().Format("20060102150405") + ".gif",
		Title:           "TOKYO Amesh",
		Channel:         channel,
		AltTxt:          "雨雲レーダーアニメーション",
		InitialComment:  result.StartTime.Format(time.RFC3339) + " - " + result.EndTime.Format(time.RFC3339),
		ThreadTimestamp: threadTimestamp,
	}); err != nil {
		log.Printf("upload amesh animation error, %v", err)
	}
}

func ack(ctx context.Context, client *socketmode.Client, channel string, threadTimestamp string) {
	bver := BotVersionFromContext(ctx)
	aver := AmeshVersionFromContext(ctx)
	msg := fmt.Sprintf("TOKYO Amesh\n(bot: %s / amesh: %s)", bver, aver)
	if _, _, err := client.PostMessage(channel, slack.MsgOptionText(msg, false), slack.MsgOptionTS(threadTimestamp)); err != nil {
		log.Printf("ack failed: %v", err)
	}
}
