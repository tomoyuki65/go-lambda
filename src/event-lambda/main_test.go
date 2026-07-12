//go:build unit

package main

import (
	"context"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func TestHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		event   events.SQSEvent
		wantErr bool
	}{
		{
			name: "正常なメッセージを処理できる",
			event: events.SQSEvent{
				Records: []events.SQSMessage{
					{
						Body: `{
							"eventType": "LogOutput",
							"message": "Hello World !!"
						}`,
					},
				},
			},
			wantErr: false,
		},
		{
			name: "複数のメッセージを処理できる",
			event: events.SQSEvent{
				Records: []events.SQSMessage{
					{
						Body: `{
							"eventType": "LogOutput",
							"message": "first message"
						}`,
					},
					{
						Body: `{
							"eventType": "LogOutput",
							"message": "second message"
						}`,
					},
				},
			},
			wantErr: false,
		},
		{
			name: "レコードが空でもエラーにならない",
			event: events.SQSEvent{
				Records: []events.SQSMessage{},
			},
			wantErr: false,
		},
		{
			name: "不正なJSONの場合はエラーを返す",
			event: events.SQSEvent{
				Records: []events.SQSMessage{
					{
						Body: `{"eventType":`,
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := handler(context.Background(), tt.event)

			if tt.wantErr && err == nil {
				t.Fatal("handler() error = nil, want error")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("handler() error = %v, want nil", err)
			}
		})
	}
}
