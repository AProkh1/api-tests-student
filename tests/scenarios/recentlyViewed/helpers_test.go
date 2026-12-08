package recentlyviewed_test

import (
	"encoding/json"
	"mime"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	history "api-tests-template/internal/client/http/recentlyviewed"
	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
	"api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/apiresponse"
	"api-tests-template/internal/utils"
	"api-tests-template/tests/fixtures"
)

// Новый читатель получает пустую историю. Очистка его списка не затрагивает учебный аккаунт.
func newViewer(t *testing.T) string {
	t.Helper()
	raw := apiRunner.GetRunner().Create().Post(path.AuthRegisterPath).
		ContentType("application/json").JSON(map[string]string{
		"email":      "qa-history-" + utils.RandomString(24) + "@example.com",
		"first_name": "Тест",
		"password":   "Qa9-" + utils.RandomString(24),
	}).Expect(t).End().Response
	resp := apiresponse.Read(t, raw)
	require.Equal(t, http.StatusCreated, resp.Status, "регистрация тестового читателя")
	var session struct{ Token string }
	require.NoError(t, json.Unmarshal(resp.Body, &session))
	require.NotEmpty(t, session.Token, "нет токена тестового читателя")
	return session.Token
}

func publish(t *testing.T, ownerToken string) string {
	t.Helper()
	return fixtures.CreateAdvertisement(t, ownerToken, fixtures.Fields(), fixtures.AdvertisementPhoto(t)).ID
}

func noContent(t *testing.T, raw *http.Response) {
	t.Helper()
	resp := apiresponse.Read(t, raw)
	require.Equal(t, http.StatusNoContent, resp.Status)
	require.Empty(t, resp.Body, "ответ 204 содержит тело")
}

func record(t *testing.T, token, id string) {
	t.Helper()
	noContent(t, history.Record(t, token, map[string]string{"advertisement_id": id}))
}

func expectHistory(t *testing.T, token string, want ...string) []advertisements.Advertisement {
	t.Helper()
	raw := history.List(t, token)
	contentType := raw.Header.Get("Content-Type")
	resp := apiresponse.Read(t, raw)
	var list *struct {
		Items []advertisements.Advertisement `json:"items"`
	}
	apiresponse.Decode(t, resp, http.StatusOK, "GET /recently-viewed", &list)
	mediaType, _, err := mime.ParseMediaType(contentType)
	require.NoError(t, err)
	require.Equal(t, "application/json", mediaType)
	require.NotNil(t, list, "GET должен вернуть JSON-объект")
	ids := make([]string, 0, len(list.Items))
	for _, item := range list.Items {
		ids = append(ids, item.ID)
	}
	require.ElementsMatch(t, want, ids, "состав истории с учётом количества записей")
	return list.Items
}

func expectError(t *testing.T, raw *http.Response, status int) {
	t.Helper()
	var result apiresponse.Error
	apiresponse.Decode(t, apiresponse.Read(t, raw), status, "ошибка /recently-viewed", &result)
	require.NotEmpty(t, result.Error)
}
