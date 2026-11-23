package favorites_test

import (
	"net/http"
	"testing"

	"api-tests-template/internal/managers/apiresponse"
	"api-tests-template/internal/managers/favorites"
	"api-tests-template/tests/fixtures"
)

func TestFavoriteOwnAdvertisement(t *testing.T) {
	owner := fixtures.Setup(t)
	ad := fixtures.CreateAdvertisement(t, owner.Token, fixtures.Fields(), fixtures.AdvertisementPhoto(t))
	t.Log("Шаг: добавляем собственное объявление в избранное")
	apiresponse.CheckError(t, favorites.Add(t, owner.Token, ad.ID), http.StatusForbidden,
		apiresponse.Error{Error: "forbidden", Message: "Cannot add own advertisement to favorites"})
}
