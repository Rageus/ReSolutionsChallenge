package main

import (
	"backend/src/database"
	"backend/src/handler"
	"backend/src/shared"
	"context"
	"net/http"

	"github.com/go-playground/validator/v10"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/guregu/dynamo/v2"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

var appCtx *shared.AppContext

func init() {
	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		panic(err.Error())
	}

	db := dynamo.New(cfg)

	appCtx = &shared.AppContext{
		Context:     ctx,
		DataBase:    dynamo.New(cfg),
		ConfigTable: db.Table(database.ConfigTable),
		Validator:   validator.New(validator.WithRequiredStructEnabled()),
	}
}

func main() {
	lambda.Start(handle)
}

func handle(ctx context.Context, req events.LambdaFunctionURLRequest) (events.LambdaFunctionURLResponse, error) {
	if req.RequestContext.HTTP.Method == http.MethodOptions {
		return events.LambdaFunctionURLResponse{
			StatusCode: http.StatusNoContent,
			Headers:    handler.CorsHeaders(),
		}, nil
	}

	reqCtx := shared.NewRequestContext(ctx,
		req.RequestContext.HTTP.Method,
		req.RequestContext.HTTP.Path,
		req.Body,
		appCtx,
	)
	output := handler.Router(reqCtx)

	return events.LambdaFunctionURLResponse{
		StatusCode: output.StatusCode,
		Body:       output.Body,
		Headers:    handler.CorsHeaders(),
	}, nil
}
