package apiresponse

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type Response struct {
	Status int
	Body   []byte
}

type Error struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// Read закрывает тело HTTP-ответа и возвращает статус и содержимое для проверок.
func Read(t *testing.T, raw *http.Response) Response {
	t.Helper()
	defer raw.Body.Close()
	body, err := io.ReadAll(raw.Body)
	require.NoError(t, err, "Не удалось прочитать ответ API")
	return Response{Status: raw.StatusCode, Body: body}
}

// Decode проверяет статус и разбирает JSON-ответ в переданную модель.
func Decode(t *testing.T, response Response, status int, target any) {
	t.Helper()
	require.Equalf(t, status, response.Status, "Неожиданный HTTP-статус, ответ: %s", response.Body)
	require.NoErrorf(t, json.Unmarshal(response.Body, target), "Некорректный JSON: %s", response.Body)
}

// CheckError проверяет статус, код и сообщение ошибки API.
func CheckError(t *testing.T, response Response, status int, expected Error) {
	t.Helper()
	var result Error
	Decode(t, response, status, &result)
	require.Equalf(t, expected.Error, result.Error, "Неожиданный код ошибки: %s", response.Body)
	require.Equalf(t, expected.Message, result.Message, "Неожиданное сообщение об ошибке: %s", response.Body)
	t.Logf("Результат: HTTP %d, error=%q, message=%q", response.Status, result.Error, result.Message)
}
