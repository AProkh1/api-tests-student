package auth

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"api-tests-template/internal/constants/path"
	authModels "api-tests-template/internal/managers/auth/models"

	apiRunner "api-tests-template/internal/helpers/api-runner"
)

// HttpPostAuthLogin выполняет POST-запрос для авторизации пользователя
func HttpPostAuthLogin(t *testing.T, request authModels.LoginRequest) *http.Response {
	t.Helper()
	client := &http.Client{Timeout: 15 * time.Second, Transport: loginTransport{t: t}}
	return apiRunner.GetRunner().Create().EnableNetworking(client).Post(path.AuthLoginPath).
		ContentType("application/json").
		JSON(request).
		Expect(t).
		Status(http.StatusOK).
		End().Response
}

type loginTransport struct {
	t *testing.T
}

// RoundTrip повторяет вход один раз, если соединение оборвалось до HTTP-ответа.
func (transport loginTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	payload, err := io.ReadAll(request.Body)
	_ = request.Body.Close()
	if err != nil {
		return nil, err
	}

	first := request.Clone(request.Context())
	first.Body = io.NopCloser(bytes.NewReader(payload))
	response, err := http.DefaultTransport.RoundTrip(first)
	if !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return response, err
	}

	transport.t.Log("Авторизация: соединение оборвалось до HTTP-ответа, повторяем запрос")
	retry := request.Clone(request.Context())
	retry.Body = io.NopCloser(bytes.NewReader(payload))
	return http.DefaultTransport.RoundTrip(retry)
}
