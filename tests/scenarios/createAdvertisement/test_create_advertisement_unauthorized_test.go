package createAdvertisement

import (
	"testing"

	"api-tests-template/internal/managers/advertisements"
	base "api-tests-template/tests"
	"api-tests-template/tests/fixtures"
)

func TestCreateAdvertisementUnauthorized(t *testing.T) {
	base.SetupSuite()
	for _, token := range []string{"", fixtures.InvalidToken} {
		t.Run("token="+token, func(t *testing.T) {
			t.Log("Шаг: создаём объявление без корректной авторизации")
			response := advertisements.Create(t, token, fixtures.Fields(), fixtures.Photo(t))
			fixtures.CheckUnauthorized(t, response, token)
			t.Log("Результат: получена ошибка 401")
		})
	}
}
