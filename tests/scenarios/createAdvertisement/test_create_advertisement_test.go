package createAdvertisement

import (
	"crypto/sha256"
	"fmt"
	"io"
	"mime"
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
	photo := fixtures.AdvertisementPhoto(t)
	created := fixtures.CreateAdvertisement(t, user.Token, fields, photo)

	t.Log("Шаг: получаем объявление и проверяем все переданные поля")
	var got advertisements.Advertisement
	apiresponse.Decode(t, advertisements.Get(t, user.Token, created.ID), http.StatusOK,
		fmt.Sprintf("GET /advertisement?id=%s", created.ID), &got)
	require.Equal(t, created.ID, got.ID, "GET /advertisement вернул другой ID объявления")
	require.Equal(t, user.User.Id, got.UserID, "GET /advertisement вернул другого автора объявления")
	require.Equal(t, fields["title"], got.Title, "Сохранённое название объявления отличается от переданного")
	require.Equal(t, fields["description"], got.Description, "Сохранённое описание объявления отличается от переданного")
	price, err := strconv.ParseFloat(fields["price"], 64)
	require.NoError(t, err, "Не удалось разобрать цену %q из тестовых данных", fields["price"])
	quantity, err := strconv.Atoi(fields["quantity"])
	require.NoError(t, err, "Не удалось разобрать количество %q из тестовых данных", fields["quantity"])
	require.Equal(t, price, got.Price, "Сохранённая цена отличается от переданной")
	require.Equal(t, quantity, got.Quantity, "Сохранённое количество отличается от переданного")

	t.Log("Шаг: ищем объявление по полному названию")
	found := advertisements.GetAdvertisementsList(t, user.Token, fields["title"])
	foundID := false
	for _, item := range found.Items {
		if item.ID == created.ID && item.Title == fields["title"] {
			foundID = true
			break
		}
	}
	require.True(t, foundID, "GET /advertisements по названию %q не вернул объявление %s; получено: %+v",
		fields["title"], created.ID, found.Items)

	t.Log("Шаг: проверяем фотографию в API и доступность загруженного файла")
	var photos []advertisements.Photo
	apiresponse.Decode(t, advertisements.GetPhotos(t, user.Token, created.ID), http.StatusOK,
		fmt.Sprintf("GET /advertisements/%s/photos", created.ID), &photos)
	require.Len(t, photos, 1, "В списке фотографий объявления %s должен быть один файл", created.ID)
	require.NotEmpty(t, photos[0].ID, "У фотографии объявления %s отсутствует ID", created.ID)
	require.NotEmpty(t, photos[0].URL, "У фотографии %s отсутствует URL", photos[0].ID)
	require.Equal(t, 0, photos[0].SortOrder, "Порядковый номер первой фотографии %s должен быть 0", photos[0].ID)
	require.Len(t, got.Photos, 1, "В карточке объявления %s должен быть один файл", created.ID)
	require.Equal(t, photos[0].ID, got.Photos[0].ID, "ID фотографии в карточке объявления %s отличается от ID в списке фотографий", created.ID)
	baseURL, err := url.Parse(os.Getenv("API_URL"))
	require.NoError(t, err, "Не удалось разобрать API_URL для определения адреса фотографии %s", photos[0].ID)
	photoURL, err := url.Parse(photos[0].URL)
	require.NoError(t, err, "API вернул некорректный URL для фотографии %s", photos[0].ID)
	resolvedURL := baseURL.ResolveReference(photoURL).String()
	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Get(resolvedURL)
	require.NoError(t, err, "Не удалось скачать фотографию %s по её URL", photos[0].ID)
	defer response.Body.Close()
	require.Equal(t, http.StatusOK, response.StatusCode, "Хранилище вернуло ошибку при скачивании фотографии %s", photos[0].ID)
	contentType := response.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	require.NoError(t, err, "Не удалось разобрать Content-Type %q фотографии %s", contentType, photos[0].ID)
	require.Equal(t, "image/jpeg", mediaType, "Хранилище вернуло неверный тип фотографии %s", photos[0].ID)
	actualImage, err := io.ReadAll(response.Body)
	require.NoError(t, err, "Не удалось прочитать загруженную фотографию %s", photos[0].ID)
	require.Equal(t, sha256.Sum256(photo.Data), sha256.Sum256(actualImage), "Содержимое фотографии %s отличается от загруженного файла %q", photos[0].ID, photo.Name)
	t.Log("Результат: поля, поиск и фотография проверены")
}
