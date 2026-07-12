package router

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	handlerHello "api-lambda/internal/handler/hello"
	usecaseHello "api-lambda/internal/usecase/hello"
)

func NewRouter() *echo.Echo {
	e := echo.New()

	// 共通ミドルウェア設定
	e.Use(middleware.RequestID())
	e.Use(middleware.Recover())
	e.Use(middleware.RequestLogger())

	/*****************
	 * ルーティング定義
	 *****************/

	// グループ定義「/api/v1」
	apiV1 := e.Group("/api/v1")

	// GET /api/v1/hello
	helloUsecase := usecaseHello.NewHelloUsecase()
	helloHandler := handlerHello.NewHelloHandler(helloUsecase)
	apiV1.GET("/hello", helloHandler.Exec)

	return e
}
