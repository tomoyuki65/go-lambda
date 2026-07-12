package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"

	"api-lambda/internal/router"
)

func main() {
	// ルーターの初期化
	e := router.NewRouter()

	// AWS Lambda環境の場合
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		echoLambda := httpadapter.NewV2(e)
		lambda.Start(echoLambda.ProxyWithContext)
		return
	}

	// ポート番号の取得
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// ローカル環境の場合
	if err := e.Start(fmt.Sprintf(":%s", port)); err != nil {
		slog.Error("failed to start server", "error", err)
	}
}
