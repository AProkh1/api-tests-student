package favorites_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/favorites"
	"api-tests-template/tests/fixtures"
)

func TestFavoriteLifecycle(t *testing.T) {
	owner := fixtures.Setup(t)
	user := fixtures.SecondUser(t, owner.User.Id)
	fields := fixtures.Fields()
	ad, markDeleted := fixtures.CreateTrackedAdvertisement(t, owner.Token, fields, fixtures.AdvertisementPhoto(t))

	t.Log("Шаг: добавляем чужое объявление в избранное")
	added := favorites.Add(t, user.Token, ad.ID)
	require.Equalf(t, http.StatusCreated, added.Status, "Не удалось добавить в избранное: %s", added.Body)
	containsAdvertisement(t, user.Token, fields["title"], ad.ID, true)

	t.Log("Шаг: удаляем объявление из избранного")
	removed := favorites.Delete(t, user.Token, ad.ID)
	require.Equalf(t, http.StatusNoContent, removed.Status, "Не удалось удалить из избранного: %s", removed.Body)
	containsAdvertisement(t, user.Token, fields["title"], ad.ID, false)

	t.Log("Шаг: повторно добавляем и удаляем само объявление")
	added = favorites.Add(t, user.Token, ad.ID)
	require.Equalf(t, http.StatusCreated, added.Status, "Не удалось повторно добавить в избранное: %s", added.Body)
	containsAdvertisement(t, user.Token, fields["title"], ad.ID, true)
	deleted := advertisements.Delete(t, owner.Token, ad.ID)
	require.Equalf(t, http.StatusNoContent, deleted.Status, "Не удалось удалить объявление: %s", deleted.Body)
	markDeleted()
	containsAdvertisement(t, user.Token, fields["title"], ad.ID, false)
	t.Log("Результат: все состояния избранного проверены")
}
