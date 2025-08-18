package client

import (
	"context"
)

const (
	develVersion = "devel"
)

type botVersionCtxKey struct{}

func WithBotVersion(ctx context.Context, v string) context.Context {
	return context.WithValue(ctx, botVersionCtxKey{}, v)
}

func BotVersionFromContext(ctx context.Context) string {
	v, ok := ctx.Value(botVersionCtxKey{}).(string)
	if !ok {
		return develVersion
	}
	return v
}

type ameshVersionCtxKey struct{}

func WithAmeshVersion(ctx context.Context, v string) context.Context {
	return context.WithValue(ctx, ameshVersionCtxKey{}, v)
}

func AmeshVersionFromContext(ctx context.Context) string {
	v, ok := ctx.Value(ameshVersionCtxKey{}).(string)
	if !ok {
		return "unknown"
	}
	return v
}
