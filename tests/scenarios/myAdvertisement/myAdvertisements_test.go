package myAdvertisement

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"

	"api-tests-template/internal/managers/myAdvertisements"
	base "api-tests-template/tests"
	"api-tests-template/tests/fixtures"
)

func TestGetMyAdvertisements(t *testing.T) {
	user := fixtures.Setup(t)
	ad := fixtures.CreateAdvertisement(t, user.Token, fixtures.Fields(), fixtures.AdvertisementPhoto(t))
	t.Log("Шаг: получаем собственные объявления")
	body := myAdvertisements.GetMyAdvertisements(t, user.Token, http.StatusOK, 50)
	var found bool
	for _, item := range gjson.Get(body, "items").Array() {
		if item.Get("id").String() != ad.ID {
			continue
		}
		found = true
		require.Equal(t, user.User.Id, item.Get("user_id").String(), "user_id не совпадает")
		require.Equal(t, ad.Title, item.Get("title").String(), "Название объявления не совпадает")
		require.NotEmpty(t, item.Get("created_at").String(), "Отсутствует дата создания объявления")
		require.NotEmpty(t, item.Get("updated_at").String(), "Отсутствует дата обновления объявления")
		require.NotEmpty(t, item.Get("description").String(), "Отсутствует описание объявления")
		require.NotEmpty(t, item.Get("photos").Array(), "Отсутствуют фотографии объявления")
		break
	}
	require.Truef(t, found, "Созданное объявление %s отсутствует в списке", ad.ID)
	t.Logf("Результат: объявление %s найдено в списке собственных", ad.ID)
}

func TestGetMyAdvertisementsIncorrectToken(t *testing.T) {
	base.SetupSuite()
	t.Log("Шаг: запрашиваем собственные объявления с недействительным токеном")
	body := myAdvertisements.GetMyAdvertisements(t, fixtures.InvalidToken, http.StatusUnauthorized, 50)
	require.Equal(t, "unauthorized", gjson.Get(body, "error").String(), "Неверный код ошибки GET /my/advertisements")
	require.Equal(t, "Invalid or expired token", gjson.Get(body, "message").String(), "Неверное сообщение ошибки GET /my/advertisements")
	t.Log("Результат: GET /my/advertisements вернул HTTP 401")
}
