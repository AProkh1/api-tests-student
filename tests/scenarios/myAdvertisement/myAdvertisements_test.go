package myAdvertisement

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"

	"api-tests-template/internal/managers/myAdvertisements"
	"api-tests-template/tests/fixtures"
)

func TestGetMyAdvertisements(t *testing.T) {
	user := fixtures.Setup(t)
	ad := fixtures.CreateAdvertisement(t, user.Token, fixtures.Fields())
	t.Log("Шаг: получаем собственные объявления")
	body := myAdvertisements.GetMyAdvertisements(t, user.Token, http.StatusOK, 50)
	var found bool
	for _, item := range gjson.Get(body, "items").Array() {
		if item.Get("id").String() != ad.ID {
			continue
		}
		found = true
		require.Equal(t, user.User.Id, item.Get("user_id").String(), "user_id не совпадает")
		require.Equal(t, ad.Title, item.Get("title").String())
		require.NotEmpty(t, item.Get("created_at").String())
		require.NotEmpty(t, item.Get("updated_at").String())
		require.NotEmpty(t, item.Get("description").String())
		require.NotEmpty(t, item.Get("photos").Array())
		break
	}
	require.Truef(t, found, "Созданное объявление %s отсутствует в списке", ad.ID)
}

func TestGetMyAdvertisementsIncorrectToken(t *testing.T) {
	fixtures.Setup(t)
	t.Log("Шаг: запрашиваем собственные объявления с недействительным токеном")
	body := myAdvertisements.GetMyAdvertisements(t, fixtures.InvalidToken, http.StatusUnauthorized, 50)
	require.Equal(t, "unauthorized", gjson.Get(body, "error").String())
	require.Equal(t, "Invalid or expired token", gjson.Get(body, "message").String())
}
