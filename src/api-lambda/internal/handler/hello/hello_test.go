//go:build unit

package hello

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	mock_hello "api-lambda/internal/usecase/hello/mock_hello"
)

func TestHelloHandler_Exec(t *testing.T) {
	//　echoのコンテキストを作成
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/hello", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	//　モックコントローラー作成
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// ユースケースのモック化
	mockUsecase := mock_hello.NewMockHelloUsecase(ctrl)

	// モックの期待値を設定
	mockUsecase.
		EXPECT().
		Exec(c).
		Return(nil).
		Times(1)

	// ハンドラーを作成
	handler := NewHelloHandler(mockUsecase)

	// テスト実行
	err := handler.Exec(c)

	// 検証
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
}
