package advertisementSearch

import (
	"strings"
	"testing"

	"api-tests-template/internal/assertions"
	advList "api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/utils"
	"api-tests-template/tests/fixtures"
)

func TestSearchByTitle(t *testing.T) {
	user := fixtures.Setup(t)
	fields := fixtures.Fields()
	fixtures.CreateAdvertisement(t, user.Token, fields, fixtures.AdvertisementPhoto(t))
	title := fields["title"]
	middle := title[4:12]
	cases := []struct{ name, search string }{
		{"полное название", title}, {"начало", title[:16]}, {"середина", middle},
		{"конец", title[len(title)-8:]}, {"нижний регистр", strings.ToLower(middle)},
		{"верхний регистр", strings.ToUpper(middle)}, {"смешанный регистр", utils.MixCase(middle)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Logf("Шаг: поиск по %q", tc.search)
			list := advList.GetAdvertisementsList(t, user.Token, tc.search)
			assertions.ContainsAdvertisementByTitle(t, list.Items, title)
			t.Logf("Результат: объявление %q найдено", title)
		})
	}
}
