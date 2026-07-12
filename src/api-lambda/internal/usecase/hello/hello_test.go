//go:build unit

package hello

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

func TestHelloUsecase_Exec(t *testing.T) {
	//　echoのコンテキストを作成
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/hello", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	// ユースケースのインスタンスを作成
	usecase := NewHelloUsecase()

	// テスト実行
	err := usecase.Exec(c)

	// 検証
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var actual map[string]string
	err = json.Unmarshal(rec.Body.Bytes(), &actual)
	assert.NoError(t, err)

	expected := map[string]string{
		"message": "Hello World !!",
	}

	assert.Equal(t, expected, actual)
}
