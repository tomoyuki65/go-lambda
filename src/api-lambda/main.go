package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	"github.com/labstack/echo/v5"

	"api-lambda/internal/router"
)

func main() {
	// コンテキスト設定
	ctx := context.Background()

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

	// OSの終了シグナル(SIGINT/SIGTERM)を受け取ったらサーバーを正常終了するためのコンテキストを生成
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Echoサーバーの起動設定
	sc := echo.StartConfig{
		Address:         fmt.Sprintf(":%s", port),
		GracefulTimeout: 5 * time.Second, // 終了シグナル受信後、リクエスト完了を待つ最大時間
	}

	// ローカルサーバー起動
	e.Logger.Info("start api-lambda server")

	if err := sc.Start(ctx, e); err != nil {
		e.Logger.Error("failed to start api-lambda server", "error", err)
	}
}
