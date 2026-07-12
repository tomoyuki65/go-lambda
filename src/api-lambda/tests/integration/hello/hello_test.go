//go:build integration

package hello

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"

	handlerHello "api-lambda/internal/handler/hello"
	usecaseHello "api-lambda/internal/usecase/hello"
)

func TestHelloEndpoint(t *testing.T) {
	// ルーター設定
	e := echo.New()
	apiV1 := e.Group("/api/v1")
	helloUsecase := usecaseHello.NewHelloUsecase()
	helloHandler := handlerHello.NewHelloHandler(helloUsecase)
	apiV1.GET("/hello", helloHandler.Exec)

	// リクエスト設定
	req := httptest.NewRequest(http.MethodGet, "/api/v1/hello", nil)
	rec := httptest.NewRecorder()

	// テスト実行
	e.ServeHTTP(rec, req)

	// 検証
	assert.Equal(t, http.StatusOK, rec.Code)

	expectedBody := `{"message":"Hello World !!"}`
	assert.JSONEq(t, expectedBody, rec.Body.String())
}
