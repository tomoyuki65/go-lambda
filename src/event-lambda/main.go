package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

// イベントの構造体を定義
type Event struct {
	EventType string `json:"eventType"`
	Message   string `json:"message"`
}

func handler(ctx context.Context, event events.SQSEvent) error {
	// イベントのレコードをループ処理
	for _, record := range event.Records {
		// レコードのBodyをEvent構造体にデコード
		var e Event
		if err := json.Unmarshal([]byte(record.Body), &e); err != nil {
			return err
		}

		// イベントのメッセージをログ出力
		fmt.Println(e.Message)
	}
	return nil
}

func main() {
	lambda.Start(handler)
}
