package favorites_test

import (
	"testing"

	"api-tests-template/internal/managers/apiresponse"
	"api-tests-template/internal/managers/favorites"
	base "api-tests-template/tests"
	"api-tests-template/tests/fixtures"
)

func TestFavoritesUnauthorized(t *testing.T) {
	base.SetupSuite()
	for _, token := range []string{"", fixtures.InvalidToken} {
		t.Run("token="+token, func(t *testing.T) {
			operations := []struct {
				name string
				call func() apiresponse.Response
			}{
				{"список", func() apiresponse.Response { return favorites.ListByTitle(t, token, "") }},
				{"добавление", func() apiresponse.Response { return favorites.Add(t, token, fixtures.MissingID) }},
				{"удаление", func() apiresponse.Response { return favorites.Delete(t, token, fixtures.MissingID) }},
			}
			for _, operation := range operations {
				t.Run(operation.name, func(t *testing.T) {
					t.Logf("Шаг: %s избранного без корректной авторизации", operation.name)
					fixtures.CheckUnauthorized(t, operation.call(), token)
				})
			}
		})
	}
}
