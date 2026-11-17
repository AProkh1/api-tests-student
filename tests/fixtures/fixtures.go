package fixtures

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/apiresponse"
	"api-tests-template/internal/managers/auth"
	authModels "api-tests-template/internal/managers/auth/models"
	"api-tests-template/internal/utils"
	base "api-tests-template/tests"
)

//go:embed testdata/advertisement.jpg
var photo []byte

const (
	Description  = "Описание тестового объявления"
	Price        = "1234.50"
	Quantity     = "3"
	InvalidToken = "invalid_token"
	MissingID    = "00000000-0000-4000-8000-000000000000"
)

// Setup загружает настройки и авторизует основного пользователя.
func Setup(t *testing.T) authModels.LoginOkResponse {
	t.Helper()
	base.SetupSuite()
	t.Log("Подготовка: авторизация основного пользователя")
	return auth.Login(t, os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))
}

// SecondUser авторизует другого пользователя для проверки чужих объявлений.
func SecondUser(t *testing.T, firstID string) authModels.LoginOkResponse {
	t.Helper()
	t.Log("Подготовка: авторизация второго пользователя")
	second := auth.Login(t, os.Getenv("TEST_SECOND_LOGIN"), os.Getenv("TEST_SECOND_PASSWORD"))
	require.NotEqual(t, firstID, second.User.Id, "Для избранного нужны два разных пользователя")
	return second
}

// Fields создаёт уникальные данные корректного объявления.
func Fields() map[string]string {
	return map[string]string{"title": "ApiTest " + utils.RandomString(20), "description": Description, "price": Price, "quantity": Quantity}
}

// Photo возвращает тестовое JPEG-изображение для загрузки.
func Photo(t *testing.T) []byte {
	t.Helper()
	require.NotEmpty(t, photo, "Тестовая фотография пуста")
	return photo
}

// CreateAdvertisement создаёт объявление и регистрирует его удаление даже при падении теста.
func CreateAdvertisement(t *testing.T, token string, fields map[string]string) advertisements.Advertisement {
	t.Helper()
	ad, _ := CreateTrackedAdvertisement(t, token, fields)
	return ad
}

// CreateTrackedAdvertisement создаёт объявление и возвращает функцию отметки его удаления.
func CreateTrackedAdvertisement(t *testing.T, token string, fields map[string]string) (advertisements.Advertisement, func()) {
	t.Helper()
	t.Logf("Подготовка: создаём объявление %q", fields["title"])
	response := advertisements.Create(t, token, fields, Photo(t))
	markDeleted := CleanupCreatedAdvertisement(t, token, response)
	var ad advertisements.Advertisement
	apiresponse.Decode(t, response, http.StatusCreated, &ad)
	require.NotEmpty(t, ad.ID, "API не вернул идентификатор созданного объявления")
	return ad, markDeleted
}

// CleanupCreatedAdvertisement регистрирует очистку, если API создал объявление.
func CleanupCreatedAdvertisement(t *testing.T, token string, response apiresponse.Response) func() {
	t.Helper()
	if response.Status != http.StatusCreated {
		return func() {}
	}
	var ad advertisements.Advertisement
	require.NoError(t, json.Unmarshal(response.Body, &ad), "Невозможно определить ID созданного объявления для очистки")
	require.NotEmpty(t, ad.ID, "API не вернул ID созданного объявления для очистки")
	deletedAlready := false
	t.Cleanup(func() {
		if deletedAlready {
			return
		}
		t.Logf("Очистка: удаляем объявление %s", ad.ID)
		const attempts = 5
		for attempt := 1; attempt <= attempts; attempt++ {
			deleted := advertisements.Delete(t, token, ad.ID)
			if deleted.Status == http.StatusNoContent || deleted.Status == http.StatusNotFound {
				return
			}
			// Сервер может вернуть 403 при повторном удалении уже отсутствующего объявления.
			if deleted.Status == http.StatusForbidden && advertisements.Get(t, token, ad.ID).Status == http.StatusNotFound {
				return
			}
			if deleted.Status < http.StatusInternalServerError || attempt == attempts {
				t.Errorf("Не удалось удалить тестовое объявление %s: HTTP %d, %s", ad.ID, deleted.Status, deleted.Body)
				return
			}
			t.Logf("Очистка: сервер вернул HTTP %d, повторяем попытку %d/%d", deleted.Status, attempt, attempts)
			time.Sleep(time.Second)
		}
	})
	return func() { deletedAlready = true }
}

// CheckUnauthorized проверяет стандартный ответ об отсутствии или недействительности токена.
func CheckUnauthorized(t *testing.T, response apiresponse.Response, token string) {
	t.Helper()
	message := "Authorization header required"
	if token != "" {
		message = "Invalid or expired token"
	}
	apiresponse.CheckError(t, response, http.StatusUnauthorized, apiresponse.Error{Error: "unauthorized", Message: message})
}
