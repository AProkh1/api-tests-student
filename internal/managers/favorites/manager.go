package favorites

import (
	"testing"

	client "api-tests-template/internal/client/http/favorites"
	"api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/apiresponse"
)

type Item struct {
	Advertisement advertisements.Advertisement `json:"advertisement"`
}

type List struct {
	Items []Item `json:"items"`
}

// ListByTitle возвращает ответ API со списком избранного по названию.
func ListByTitle(t *testing.T, token, title string) apiresponse.Response {
	t.Helper()
	return apiresponse.Read(t, client.HttpGetFavorites(t, token, title))
}

// Add добавляет объявление в избранное и возвращает ответ API.
func Add(t *testing.T, token, id string) apiresponse.Response {
	t.Helper()
	return apiresponse.Read(t, client.HttpPostFavorite(t, token, id))
}

// Delete удаляет объявление из избранного и возвращает ответ API.
func Delete(t *testing.T, token, id string) apiresponse.Response {
	t.Helper()
	return apiresponse.Read(t, client.HttpDeleteFavorite(t, token, id))
}
