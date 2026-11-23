package createAdvertisement

import (
	"fmt"
	"net/http"
	"testing"

	"api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/managers/apiresponse"
	"api-tests-template/tests/fixtures"
)

const invalidRequest = "invalid_request"

func TestCreateAdvertisementInvalidPhotos(t *testing.T) {
	user := fixtures.Setup(t)
	photo := fixtures.AdvertisementPhoto(t)
	const maxPhotos = 3
	tooMany := make([]models.PhotoFile, maxPhotos+1)
	for i := range tooMany {
		tooMany[i] = models.PhotoFile{Name: fmt.Sprintf("%d-%s", i+1, photo.Name), Data: photo.Data}
	}
	cases := []struct {
		name    string
		photos  []models.PhotoFile
		message string
	}{
		{name: "нет фотографий", message: "at least 1 photo is required"},
		{name: "неподдерживаемый формат BMP", photos: []models.PhotoFile{fixtures.ReadPhoto(t, "unsupported.bmp")}, message: `photo 1: file type not allowed: extension ".bmp"`},
		{name: "четыре фотографии", photos: tooMany, message: "maximum 3 photos allowed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Logf("Шаг: создаём объявление с некорректным набором фотографий: %s", tc.name)
			response := advertisements.Create(t, user.Token, fixtures.Fields(), tc.photos...)
			fixtures.CleanupCreatedAdvertisement(t, user.Token, response)
			apiresponse.CheckError(t, response, http.StatusBadRequest, apiresponse.Error{Error: invalidRequest, Message: tc.message})
		})
	}
}
