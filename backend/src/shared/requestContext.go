package shared

import (
	"context"
	"log/slog"
	"os"
)

type RequestContext struct {
	Context context.Context
	Logger  *slog.Logger
	Method  string
	Path    string
	Body    string
}

func NewRequestContext(ctx context.Context, httpMethod, path string, body string) *RequestContext {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	return &RequestContext{
		Context: ctx,
		Logger:  logger,
		Method:  httpMethod,
		Path:    path,
		Body:    body,
	}
}
