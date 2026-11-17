package createAdvertisement

import (
	"crypto/sha256"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/apiresponse"
	"api-tests-template/tests/fixtures"
)

func TestCreateAdvertisement(t *testing.T) {
	user := fixtures.Setup(t)
	fields := fixtures.Fields()
	created := fixtures.CreateAdvertisement(t, user.Token, fields)

	t.Log("Шаг: получаем объявление и проверяем все переданные поля")
	var got advertisements.Advertisement
	apiresponse.Decode(t, advertisements.Get(t, user.Token, created.ID), http.StatusOK, &got)
	require.Equal(t, created.ID, got.ID)
	require.Equal(t, user.User.Id, got.UserID)
	require.Equal(t, fields["title"], got.Title)
	require.Equal(t, fields["description"], got.Description)
	price, err := strconv.ParseFloat(fields["price"], 64)
	require.NoError(t, err)
	quantity, err := strconv.Atoi(fields["quantity"])
	require.NoError(t, err)
	require.Equal(t, price, got.Price)
	require.Equal(t, quantity, got.Quantity)

	t.Log("Шаг: ищем объявление по полному названию")
	found := advertisements.GetAdvertisementsList(t, user.Token, fields["title"])
	foundID := false
	for _, item := range found.Items {
		if item.ID == created.ID && item.Title == fields["title"] {
			foundID = true
			break
		}
	}
	require.True(t, foundID, "Созданное объявление не найдено по полному названию")

	t.Log("Шаг: проверяем фотографию в API и доступность загруженного файла")
	var photos []advertisements.Photo
	apiresponse.Decode(t, advertisements.GetPhotos(t, user.Token, created.ID), http.StatusOK, &photos)
	require.Len(t, photos, 1)
	require.NotEmpty(t, photos[0].ID)
	require.NotEmpty(t, photos[0].URL)
	require.Equal(t, 0, photos[0].SortOrder)
	require.Len(t, got.Photos, 1)
	require.Equal(t, photos[0].ID, got.Photos[0].ID)
	baseURL, err := url.Parse(os.Getenv("API_URL"))
	require.NoError(t, err)
	photoURL, err := url.Parse(photos[0].URL)
	require.NoError(t, err)
	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Get(baseURL.ResolveReference(photoURL).String())
	require.NoError(t, err, "Загруженная фотография недоступна")
	defer response.Body.Close()
	require.Equal(t, http.StatusOK, response.StatusCode, "Фотография недоступна по URL %s", photoURL)
	require.Contains(t, response.Header.Get("Content-Type"), "image/")
	actualImage, err := io.ReadAll(response.Body)
	require.NoError(t, err, "Не удалось прочитать загруженную фотографию")
	require.Equal(t, sha256.Sum256(fixtures.Photo(t)), sha256.Sum256(actualImage), "Получена другая фотография")
	t.Log("Результат: поля, поиск и фотография проверены")
}
