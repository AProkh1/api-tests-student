package advertisements

import (
	"fmt"
	"net/http"
	"testing"

	"api-tests-template/internal/client/http/advertisements"
	"api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/managers/apiresponse"
)

// GetAdvertisementsList возвращает результаты поиска объявлений по названию.
func GetAdvertisementsList(t *testing.T, token, text string) models.AdvertisementsList {
	t.Helper()
	raw := apiresponse.Read(t, advertisements.HttpGetAdvertisements(t, token, text))
	var response models.AdvertisementsList
	apiresponse.Decode(t, raw, http.StatusOK, fmt.Sprintf("GET /advertisements с поиском по %q", text), &response)
	return response
}
