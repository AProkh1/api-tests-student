package favorites

import (
	"net/http"
	"testing"

	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
)

// HttpGetFavorites получает избранное с фильтром по названию.
func HttpGetFavorites(t *testing.T, token, search string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Get(path.FavoritesPath).
		Query("search", search).Query("page_size", "50").Expect(t).End().Response
}

// HttpPostFavorite добавляет объявление в избранное.
func HttpPostFavorite(t *testing.T, token, id string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Post(path.FavoritesPath).
		ContentType("application/json").JSON(map[string]string{"advertisement_id": id}).Expect(t).End().Response
}

// HttpDeleteFavorite удаляет объявление из избранного.
func HttpDeleteFavorite(t *testing.T, token, id string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Delete(path.FavoritesPath + "/" + id).
		Expect(t).End().Response
}
