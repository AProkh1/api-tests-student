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
	photo := fixtures.AdvertisementPhoto(t)
	const (
		titleRequired   = "title is required"
		nonNumericValue = "abc"
	)
	cases := []struct {
		name, field, value, message string
		omit                        bool
	}{
		{name: "нет названия", field: "title", omit: true, message: titleRequired},
		{name: "пустое название", field: "title", message: titleRequired},
		{name: "нет описания", field: "description", omit: true, message: "description is required"},
		{name: "отрицательная цена", field: "price", value: "-1", message: "price must be between 0 and 1000000 inclusive"},
		{name: "строковая цена", field: "price", value: nonNumericValue, message: "cannot convert string value " + nonNumericValue + " to float"},
		{name: "отрицательное количество", field: "quantity", value: "-1", message: "quantity must be between 1 and 100 inclusive"},
		{name: "строковое количество", field: "quantity", value: nonNumericValue, message: "cannot convert string value to int"},
		{name: "слишком длинное название", field: "title", value: strings.Repeat("a", 256), message: "title must not exceed 50 characters provided 256"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Logf("Шаг: отправляем некорректные данные: %s", tc.name)
			fields := fixtures.Fields()
			if tc.omit {
				delete(fields, tc.field)
			} else {
				fields[tc.field] = tc.value
			}
			response := advertisements.Create(t, user.Token, fields, photo)
			fixtures.CleanupCreatedAdvertisement(t, user.Token, response)
			apiresponse.CheckError(t, response, http.StatusBadRequest, apiresponse.Error{Error: invalidRequest, Message: tc.message})
		})
	}
}
