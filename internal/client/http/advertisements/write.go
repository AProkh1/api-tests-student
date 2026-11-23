package advertisements

import (
	"bytes"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
	"api-tests-template/internal/managers/advertisements/models"
)

// HttpPostAdvertisement отправляет multipart-запрос создания объявления.
func HttpPostAdvertisement(t *testing.T, token string, fields map[string]string, photos ...models.PhotoFile) *http.Response {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for name, value := range fields {
		require.NoError(t, writer.WriteField(name, value), "Не удалось записать поле %s", name)
	}
	for _, photo := range photos {
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{
			"name": "photos", "filename": photo.Name,
		}))
		header.Set("Content-Type", http.DetectContentType(photo.Data))
		part, err := writer.CreatePart(header)
		require.NoError(t, err, "Не удалось создать часть для файла %q", photo.Name)
		_, err = part.Write(photo.Data)
		require.NoError(t, err, "Не удалось записать файл %q в multipart-запрос", photo.Name)
	}
	require.NoError(t, writer.Close(), "Не удалось завершить multipart-запрос")
	return apiRunner.GetRunner().Auth(token).Create().Post(path.AdvertisementPath).
		ContentType(writer.FormDataContentType()).Body(body.String()).Expect(t).End().Response
}

// HttpGetAdvertisement получает объявление по идентификатору.
func HttpGetAdvertisement(t *testing.T, token, id string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Get(path.AdvertisementPath).
		Query("id", id).Expect(t).End().Response
}

// HttpDeleteAdvertisement удаляет объявление по идентификатору.
func HttpDeleteAdvertisement(t *testing.T, token, id string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Delete(path.AdvertisementPath).
		Query("id", id).Expect(t).End().Response
}

// HttpGetPhotos получает фотографии объявления.
func HttpGetPhotos(t *testing.T, token, id string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Get(path.AdvertisementsPath + "/" + id + "/photos").
		Expect(t).End().Response
}
