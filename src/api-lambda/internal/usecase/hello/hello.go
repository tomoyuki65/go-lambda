package hello

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// インターフェース定義
type HelloUsecase interface {
	Exec(c *echo.Context) error
}

// 構造体定義
type helloUsecase struct{}

// コンストラクタ関数
func NewHelloUsecase() HelloUsecase {
	return &helloUsecase{}
}

// Execメソッド定義
func (u *helloUsecase) Exec(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"message": "Hello World !!",
	})
}
