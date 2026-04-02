package main

import (
	"backend/src/handler"
	"backend/src/shared"
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	lambda.Start(handle)
}

func handle(ctx context.Context, req events.LambdaFunctionURLRequest) (events.LambdaFunctionURLResponse, error) {
	reqCtx := shared.NewRequestContext(ctx, 
		req.RequestContext.HTTP.Method,
		req.RequestContext.HTTP.Path,
		req.Body,
	)
	output := handler.Router(reqCtx)

	return events.LambdaFunctionURLResponse{
		StatusCode: output.StatusCode,
		Body:       string(output.Body),
	}, nil
}
