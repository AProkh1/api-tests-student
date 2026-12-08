package recentlyviewed

import (
	"net/http"
	"testing"

	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
)

func List(t *testing.T, token string) *http.Response {
	t.Helper()
	return apiRunner.GetRunner().Auth(token).Create().Get(path.RecentlyViewedPath).Expect(t).End().Response
}

func Record(t *testing.T, token string, fields map[string]string) *http.Response {
	t.Helper()
	return apiRunner.GetRunner().Auth(token).Create().Post(path.RecentlyViewedPath).
		ContentType("application/json").JSON(fields).Expect(t).End().Response
}

func Clear(t *testing.T, token string) *http.Response {
	t.Helper()
	return apiRunner.GetRunner().Auth(token).Create().Delete(path.RecentlyViewedPath).Expect(t).End().Response
}
