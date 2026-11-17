package createAdvertisement

import (
	"net/http"
	"strings"
	"testing"

	"api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/apiresponse"
	"api-tests-template/tests/fixtures"
)

func TestCreateAdvertisementInvalidFields(t *testing.T) {
	user := fixtures.Setup(t)
	cases := []struct {
		name, field, value, message string
		omitPhoto                   bool
	}{
		{name: "нет названия", field: "title", message: "title is required"},
		{name: "нет описания", field: "description", message: "description is required"},
		{name: "отрицательная цена", field: "price", value: "-1", message: "price must be between 0 and 1000000 inclusive"},
		{name: "слишком длинное название", field: "title", value: strings.Repeat("a", 256), message: "title must not exceed 50 characters provided 256"},
		{name: "нет фотографии", omitPhoto: true, message: "at least 1 photo is required"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Logf("Шаг: отправляем некорректные данные: %s", tc.name)
			fields := fixtures.Fields()
			if tc.field != "" {
				fields[tc.field] = tc.value
			}
			photo := fixtures.Photo(t)
			if tc.omitPhoto {
				photo = nil
			}
			response := advertisements.Create(t, user.Token, fields, photo)
			fixtures.CleanupCreatedAdvertisement(t, user.Token, response)
			apiresponse.CheckError(t, response, http.StatusBadRequest, apiresponse.Error{Error: "invalid_request", Message: tc.message})
			t.Log("Результат: API отклонил запрос с ошибкой 400")
		})
	}
}
