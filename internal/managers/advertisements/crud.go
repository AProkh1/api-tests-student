package advertisements

import (
	"testing"

	client "api-tests-template/internal/client/http/advertisements"
	"api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/managers/apiresponse"
)

type Photo struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	SortOrder int    `json:"sort_order"`
}

type Advertisement struct {
	ID          string  `json:"id"`
	UserID      string  `json:"user_id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	Photos      []Photo `json:"photos"`
}

// Create отправляет данные объявления и возвращает ответ API.
func Create(t *testing.T, token string, fields map[string]string, photos ...models.PhotoFile) apiresponse.Response {
	t.Helper()
	return apiresponse.Read(t, client.HttpPostAdvertisement(t, token, fields, photos...))
}

// Get возвращает ответ API для объявления по идентификатору.
func Get(t *testing.T, token, id string) apiresponse.Response {
	t.Helper()
	return apiresponse.Read(t, client.HttpGetAdvertisement(t, token, id))
}

// Delete удаляет объявление и возвращает ответ API.
func Delete(t *testing.T, token, id string) apiresponse.Response {
	t.Helper()
	return apiresponse.Read(t, client.HttpDeleteAdvertisement(t, token, id))
}

// GetPhotos возвращает ответ API со списком фотографий.
func GetPhotos(t *testing.T, token, id string) apiresponse.Response {
	t.Helper()
	return apiresponse.Read(t, client.HttpGetPhotos(t, token, id))
}
