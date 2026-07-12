package hello

import (
	"github.com/labstack/echo/v5"

	"api-lambda/internal/usecase/hello"
)

// インターフェース定義
type HelloHandler interface {
	Exec(c *echo.Context) error
}

// 構造体定義
type helloHandler struct {
	usecase hello.HelloUsecase
}

// コンストラクタ関数
func NewHelloHandler(
	usecase hello.HelloUsecase,
) HelloHandler {
	return &helloHandler{
		usecase: usecase,
	}
}

// Execメソッド定義
func (h *helloHandler) Exec(c *echo.Context) error {
	return h.usecase.Exec(c)
}
