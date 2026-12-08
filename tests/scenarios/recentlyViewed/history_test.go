package recentlyviewed_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	history "api-tests-template/internal/client/http/recentlyviewed"
	"api-tests-template/internal/managers/advertisements"
	"api-tests-template/tests"
	"api-tests-template/tests/fixtures"
)

func TestLastFiveViews(t *testing.T) {
	owner := fixtures.Setup(t)
	viewer := newViewer(t)
	expectHistory(t, viewer)
	var ids []string
	for i := 0; i < 6; i++ {
		id := publish(t, owner.Token)
		record(t, viewer, id)
		ids = append(ids, id)
		expectHistory(t, viewer, ids[max(0, len(ids)-5):]...)
	}
}

func TestRepeatedViewRefreshesRecency(t *testing.T) {
	owner := fixtures.Setup(t)
	viewer := newViewer(t)
	var ids []string
	for i := 0; i < 5; i++ {
		id := publish(t, owner.Token)
		record(t, viewer, id)
		ids = append(ids, id)
	}
	expectHistory(t, viewer, ids...)
	record(t, viewer, ids[0])
	expectHistory(t, viewer, ids...)

	sixth := publish(t, owner.Token)
	record(t, viewer, sixth)
	// Повтор A обновил время просмотра: шестая запись вытесняет B.
	expectHistory(t, viewer, ids[0], ids[2], ids[3], ids[4], sixth)
}

func TestDeletedAdIsOmitted(t *testing.T) {
	owner := fixtures.Setup(t)
	viewer := newViewer(t)
	kept := fixtures.CreateAdvertisement(t, owner.Token, fixtures.Fields(), fixtures.AdvertisementPhoto(t))
	removed, markDeleted := fixtures.CreateTrackedAdvertisement(t, owner.Token, fixtures.Fields(), fixtures.AdvertisementPhoto(t))
	record(t, viewer, kept.ID)
	record(t, viewer, removed.ID)
	expectHistory(t, viewer, kept.ID, removed.ID)

	deleted := advertisements.Delete(t, owner.Token, removed.ID)
	require.Equal(t, http.StatusNoContent, deleted.Status, "DELETE /advertisement")
	markDeleted()
	remaining := expectHistory(t, viewer, kept.ID)
	require.Equal(t, kept.Title, remaining[0].Title)
	require.Equal(t, kept.Price, remaining[0].Price)
	require.Equal(t, kept.Quantity, remaining[0].Quantity)
}

func TestClearHistory(t *testing.T) {
	owner := fixtures.Setup(t)
	first, second := newViewer(t), newViewer(t)
	a, b, control := publish(t, owner.Token), publish(t, owner.Token), publish(t, owner.Token)
	record(t, first, a)
	record(t, first, b)
	record(t, second, control)
	expectHistory(t, first, a, b)
	expectHistory(t, second, control)

	noContent(t, history.Clear(t, first))
	expectHistory(t, first)
	expectHistory(t, second, control)
	record(t, first, a)
	expectHistory(t, first, a)
}

func TestHistoryRequiresLogin(t *testing.T) {
	tests.SetupSuite()
	t.Run("GET", func(t *testing.T) { expectError(t, history.List(t, ""), http.StatusUnauthorized) })
	t.Run("POST", func(t *testing.T) {
		expectError(t, history.Record(t, "", map[string]string{"advertisement_id": fixtures.MissingID}), http.StatusUnauthorized)
	})
	t.Run("DELETE", func(t *testing.T) { expectError(t, history.Clear(t, ""), http.StatusUnauthorized) })
}

func TestInvalidViewKeepsHistory(t *testing.T) {
	owner := fixtures.Setup(t)
	viewer := newViewer(t)
	control := publish(t, owner.Token)
	record(t, viewer, control)
	expectHistory(t, viewer, control)
	for _, tc := range []struct {
		name   string
		fields map[string]string
		status int
	}{
		{"missing_field", map[string]string{}, http.StatusBadRequest},
		{"invalid_uuid", map[string]string{"advertisement_id": "not-a-uuid"}, http.StatusBadRequest},
		{"unknown_ad", map[string]string{"advertisement_id": fixtures.MissingID}, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expectError(t, history.Record(t, viewer, tc.fields), tc.status)
			expectHistory(t, viewer, control)
		})
	}
}
