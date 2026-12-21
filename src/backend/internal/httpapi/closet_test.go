package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Ekosik7/Antheia/backend/internal/closet"
)

const itemsPath = "/api/v1/closet/items"

func send(t *testing.T, h http.Handler, method, path, guest, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if guest != "" {
		req.Header.Set(guestHeader, guest)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeItem(t *testing.T, rec *httptest.ResponseRecorder) closet.Item {
	t.Helper()
	var it closet.Item
	if err := json.NewDecoder(rec.Body).Decode(&it); err != nil {
		t.Fatalf("decode item: %v", err)
	}
	return it
}

func decodeItems(t *testing.T, rec *httptest.ResponseRecorder) []closet.Item {
	t.Helper()
	var body struct {
		Items []closet.Item `json:"items"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode items: %v", err)
	}
	return body.Items
}

func TestClosetEmptyListIsArray(t *testing.T) {
	rec := send(t, newTestRouter(), http.MethodGet, itemsPath, guestA, "")

	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"items":[]}` {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestClosetFullLifecycle(t *testing.T) {
	h := newTestRouter()

	rec := send(t, h, http.MethodPost, itemsPath, guestA, `{"category":"Top","colors":["Navy"],"size":"M","style":"casual"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: status=%d body=%s", rec.Code, rec.Body.String())
	}
	created := decodeItem(t, rec)
	if created.ID == "" || created.Category != "top" || created.Colors[0] != "navy" {
		t.Fatalf("created item = %+v", created)
	}
	itemPath := itemsPath + "/" + created.ID

	if got := decodeItem(t, send(t, h, http.MethodGet, itemPath, guestA, "")); got.ID != created.ID {
		t.Fatalf("get returned %+v", got)
	}

	rec = send(t, h, http.MethodPut, itemPath, guestA, `{"id":"spoofed","category":"top","colors":["black"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if updated := decodeItem(t, rec); updated.ID != created.ID || updated.Colors[0] != "black" || updated.Size != "" {
		t.Fatalf("update must replace the item and keep its id, got %+v", updated)
	}

	items := decodeItems(t, send(t, h, http.MethodGet, itemsPath, guestA, ""))
	if len(items) != 1 || items[0].Colors[0] != "black" {
		t.Fatalf("list after update = %+v", items)
	}

	if rec := send(t, h, http.MethodDelete, itemPath, guestA, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: status=%d", rec.Code)
	}
	if rec := send(t, h, http.MethodGet, itemPath, guestA, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete: status=%d", rec.Code)
	}
}

func TestClosetCreateRejectsInvalidItem(t *testing.T) {
	h := newTestRouter()

	rec := send(t, h, http.MethodPost, itemsPath, guestA, `{"category":"hat","colors":[]}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	e := decodeError(t, rec)
	if e.Code != "validation_failed" || e.Fields["category"] == "" || e.Fields["colors"] == "" {
		t.Fatalf("error = %+v", e)
	}

	if rec := send(t, h, http.MethodPost, itemsPath, guestA, `not json`); decodeError(t, rec).Code != "invalid_json" {
		t.Fatalf("invalid json: status=%d", rec.Code)
	}

	if items := decodeItems(t, send(t, h, http.MethodGet, itemsPath, guestA, "")); len(items) != 0 {
		t.Fatalf("invalid items must not be saved, got %+v", items)
	}
}

func TestClosetUnknownItemReturnsNotFound(t *testing.T) {
	h := newTestRouter()
	path := itemsPath + "/does-not-exist"

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		rec := send(t, h, method, path, guestA, "")
		if rec.Code != http.StatusNotFound || decodeError(t, rec).Code != "item_not_found" {
			t.Fatalf("%s: status=%d", method, rec.Code)
		}
	}
	rec := send(t, h, http.MethodPut, path, guestA, `{"category":"top","colors":["red"]}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("PUT: status=%d", rec.Code)
	}
}

func TestClosetGuestsCannotTouchEachOthersItems(t *testing.T) {
	h := newTestRouter()
	created := decodeItem(t, send(t, h, http.MethodPost, itemsPath, guestA, `{"category":"dress","colors":["red"]}`))
	itemPath := itemsPath + "/" + created.ID

	if items := decodeItems(t, send(t, h, http.MethodGet, itemsPath, guestB, "")); len(items) != 0 {
		t.Fatalf("guest B sees guest A items: %+v", items)
	}
	if rec := send(t, h, http.MethodGet, itemPath, guestB, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("guest B GET: status=%d", rec.Code)
	}
	if rec := send(t, h, http.MethodPut, itemPath, guestB, `{"category":"top","colors":["blue"]}`); rec.Code != http.StatusNotFound {
		t.Fatalf("guest B PUT: status=%d", rec.Code)
	}
	if rec := send(t, h, http.MethodDelete, itemPath, guestB, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("guest B DELETE: status=%d", rec.Code)
	}
	if got := decodeItem(t, send(t, h, http.MethodGet, itemPath, guestA, "")); got.Colors[0] != "red" {
		t.Fatalf("guest A item changed: %+v", got)
	}
}

func TestClosetRequiresGuestAndAllowedMethod(t *testing.T) {
	h := newTestRouter()

	if rec := send(t, h, http.MethodGet, itemsPath, "", ""); decodeError(t, rec).Code != "missing_guest_id" {
		t.Fatalf("missing guest: status=%d", rec.Code)
	}
	rec := send(t, h, http.MethodDelete, itemsPath, guestA, "")
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, POST" {
		t.Fatalf("status=%d Allow=%q", rec.Code, rec.Header().Get("Allow"))
	}
}
