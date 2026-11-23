package favorites_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/managers/apiresponse"
	"api-tests-template/internal/managers/favorites"
	"api-tests-template/tests/fixtures"
)

func TestFavoriteDuplicate(t *testing.T) {
	owner := fixtures.Setup(t)
	user := fixtures.SecondUser(t, owner.User.Id)
	fields := fixtures.Fields()
	ad := fixtures.CreateAdvertisement(t, owner.Token, fields, fixtures.AdvertisementPhoto(t))
	t.Log("Подготовка: добавляем чужое объявление в избранное")
	response := favorites.Add(t, user.Token, ad.ID)
	require.Equalf(t, http.StatusCreated, response.Status, "Не удалось добавить в избранное: %s", response.Body)
	t.Log("Шаг: повторно добавляем то же объявление")
	apiresponse.CheckError(t, favorites.Add(t, user.Token, ad.ID), http.StatusConflict,
		apiresponse.Error{Error: "already_exists", Message: "Advertisement is already in favorites"})
	containsAdvertisement(t, user.Token, fields["title"], ad.ID, true)
}
