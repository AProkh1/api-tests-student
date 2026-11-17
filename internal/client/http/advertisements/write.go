package advertisements

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
)

// HttpPostAdvertisement отправляет multipart-запрос создания объявления.
func HttpPostAdvertisement(t *testing.T, token string, fields map[string]string, photo []byte) *http.Response {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for name, value := range fields {
		require.NoError(t, writer.WriteField(name, value), "Не удалось записать поле %s", name)
	}
	if photo != nil {
		part, err := writer.CreateFormFile("photos", "advertisement.jpg")
		require.NoError(t, err, "Не удалось создать поле фотографии")
		_, err = part.Write(photo)
		require.NoError(t, err, "Не удалось записать фотографию")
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
