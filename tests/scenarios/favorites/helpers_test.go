package favorites_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/managers/apiresponse"
	"api-tests-template/internal/managers/favorites"
)

// containsAdvertisement проверяет присутствие конкретного объявления в отфильтрованном списке.
func containsAdvertisement(t *testing.T, token, title, id string, expected bool) {
	t.Helper()
	var list favorites.List
	apiresponse.Decode(t, favorites.ListByTitle(t, token, title), http.StatusOK, "GET /favorites", &list)
	found := false
	for _, item := range list.Items {
		if item.Advertisement.ID == id {
			found = true
			break
		}
	}
	require.Equalf(t, expected, found, "Неверное состояние избранного для объявления %s: %+v", id, list.Items)
	t.Logf("Результат: объявление %s присутствует в избранном: %t", id, found)
}
