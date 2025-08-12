package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	// print all envs
	if _, ok := os.LookupEnv("AWS_LAMBDA_FUNCTION_NAME"); !ok {
		log.Fatal("runs on aws lambda only")
	}

	lambda.Start(func(ctx context.Context, event events.APIGatewayV2HTTPRequest) (*events.APIGatewayV2HTTPResponse, error) {
		return &events.APIGatewayV2HTTPResponse{
			StatusCode: http.StatusOK,
			Body:       event.RequestContext.HTTP.SourceIP,
		}, nil
	})
}
