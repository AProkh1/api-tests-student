package auth

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/constants/path"
	"api-tests-template/internal/managers/auth/models"
)

func TestHttpPostAuthLoginRetriesClosedConnection(t *testing.T) {
	credentials := models.LoginRequest{Email: "test@example.com", Password: "fake-test-password"}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got models.LoginRequest
		err := json.NewDecoder(r.Body).Decode(&got)
		if err != nil || got != credentials || r.Method != http.MethodPost || r.URL.Path != path.AuthLoginPath {
			t.Error("Ожидался POST /auth/login с исходными данными для входа")
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		if requests.Add(1) == 1 {
			connection, _, err := http.NewResponseController(w).Hijack()
			if err != nil {
				t.Errorf("Не удалось оборвать тестовое соединение: %v", err)
				return
			}
			_ = connection.Close()
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"token":"test-token"}`)
	}))
	defer server.Close()
	t.Setenv("API_URL", server.URL)

	response := HttpPostAuthLogin(t, credentials)
	defer response.Body.Close()
	require.EqualValues(t, 2, requests.Load(), "При обрыве соединения ожидается один повтор входа")
	require.Equal(t, http.StatusOK, response.StatusCode, "Повторный вход должен завершиться успешно")
}
