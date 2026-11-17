package favorites_test

import (
	"net/http"
	"testing"

	"api-tests-template/internal/managers/apiresponse"
	"api-tests-template/internal/managers/favorites"
	"api-tests-template/tests/fixtures"
)

func TestFavoriteInvalidID(t *testing.T) {
	user := fixtures.Setup(t)
	cases := []struct{ name, id, message string }{
		{"пустой", "", "invalid UUID length: 0"},
		{"неверный формат", "invalid-id", "invalid UUID length: 10"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Log("Шаг: добавляем объявление с некорректным идентификатором")
			response := favorites.Add(t, user.Token, tc.id)
			apiresponse.CheckError(t, response, http.StatusBadRequest,
				apiresponse.Error{Error: "invalid_request", Message: tc.message})
		})
	}
}
