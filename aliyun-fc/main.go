package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/aliyun/fc-runtime-go-sdk/events"
	"github.com/aliyun/fc-runtime-go-sdk/fc"
)

func main() {
	if _, ok := os.LookupEnv("FC_RUNTIME_API"); !ok {
		log.Fatal("runs on aliyun fc runtime only")
	}

	fc.Start(func(ctx context.Context, event events.HTTPTriggerEvent) (*events.HTTPTriggerResponse, error) {
		return &events.HTTPTriggerResponse{
			StatusCode: http.StatusOK,
			Body:       *event.TriggerContext.Http.SourceIp,
		}, nil
	})
}
