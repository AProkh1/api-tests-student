package favorites_test

import (
	"net/http"
	"testing"

	"api-tests-template/internal/managers/apiresponse"
	"api-tests-template/internal/managers/favorites"
	"api-tests-template/tests/fixtures"
)

func TestFavoriteMissingAdvertisement(t *testing.T) {
	user := fixtures.Setup(t)
	t.Run("добавление", func(t *testing.T) {
		t.Log("Шаг: добавляем несуществующее объявление")
		apiresponse.CheckError(t, favorites.Add(t, user.Token, fixtures.MissingID), http.StatusNotFound,
			apiresponse.Error{Error: "not_found", Message: "Advertisement not found"})
	})
	t.Run("удаление", func(t *testing.T) {
		t.Log("Шаг: удаляем несуществующее объявление из избранного")
		apiresponse.CheckError(t, favorites.Delete(t, user.Token, fixtures.MissingID), http.StatusNotFound,
			apiresponse.Error{Error: "not_found", Message: "Favorite entry not found"})
	})
}
