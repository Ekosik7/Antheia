package httpapi

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Ekosik7/Antheia/backend/internal/photos"
)

const photosPath = "/api/v1/photos"

func encodeTestImage(t *testing.T, format string) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 12, 8))
	for x := 0; x < 12; x++ {
		for y := 0; y < 8; y++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 20), G: uint8(y * 30), B: 90, A: 255})
		}
	}
	var buf bytes.Buffer
	var err error
	if format == "png" {
		err = png.Encode(&buf, img)
	} else {
		err = jpeg.Encode(&buf, img, nil)
	}
	if err != nil {
		t.Fatalf("encode %s: %v", format, err)
	}
	return buf.Bytes()
}

func hugePNG(t *testing.T) []byte {
	t.Helper()
	data := encodeTestImage(t, "png")
	binary.BigEndian.PutUint32(data[16:20], 7000)
	binary.BigEndian.PutUint32(data[20:24], 7000)
	binary.BigEndian.PutUint32(data[29:33], crc32.ChecksumIEEE(data[12:29]))
	return data
}

func grantConsent(t *testing.T, h http.Handler, guest string) {
	t.Helper()
	if rec := send(t, h, http.MethodPut, consentPath, guest, `{"photoProcessing":true}`); rec.Code != http.StatusOK {
		t.Fatalf("grant consent: status=%d", rec.Code)
	}
}

func upload(t *testing.T, h http.Handler, guest string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	return send(t, h, http.MethodPost, photosPath, guest, string(data))
}

type watchedBody struct {
	read bool
}

func (b *watchedBody) Read(p []byte) (int, error) {
	b.read = true
	return 0, nil
}

func TestPhotoUploadRequiresConsent(t *testing.T) {
	h := newTestRouter()

	body := &watchedBody{}
	req := httptest.NewRequest(http.MethodPost, photosPath, body)
	req.Header.Set(guestHeader, guestA)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || decodeError(t, rec).Code != "consent_required" {
		t.Fatalf("no consent: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if body.read {
		t.Fatal("photo body was read before consent was checked")
	}

	grantConsent(t, h, guestA)
	send(t, h, http.MethodPut, consentPath, guestA, `{"photoProcessing":false}`)
	if rec := upload(t, h, guestA, encodeTestImage(t, "jpeg")); rec.Code != http.StatusForbidden {
		t.Fatalf("withdrawn consent: status=%d", rec.Code)
	}
}

func TestPhotoUploadConsentIsPerGuest(t *testing.T) {
	h := newTestRouter()
	grantConsent(t, h, guestA)

	if rec := upload(t, h, guestB, encodeTestImage(t, "jpeg")); rec.Code != http.StatusForbidden {
		t.Fatalf("guest B used guest A consent: status=%d", rec.Code)
	}
}

func TestPhotoUploadAcceptsJPEGAndPNG(t *testing.T) {
	h := newTestRouter()
	grantConsent(t, h, guestA)
	before := time.Now().UTC().Add(-time.Second)

	for _, format := range []string{"jpeg", "png"} {
		data := encodeTestImage(t, format)
		rec := upload(t, h, guestA, data)
		if rec.Code != http.StatusCreated {
			t.Fatalf("%s: status=%d body=%s", format, rec.Code, rec.Body.String())
		}
		raw := rec.Body.String()
		var p photos.Photo
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if p.ID == "" || p.Format != format || p.Width != 12 || p.Height != 8 || p.Size != int64(len(data)) || p.CreatedAt.Before(before) {
			t.Fatalf("%s: photo = %+v", format, p)
		}
		if strings.Contains(raw, "data") || strings.Contains(raw, "Data") {
			t.Fatalf("response must not contain photo bytes: %s", raw)
		}
	}
}

func TestPhotoUploadRejectsInvalidFiles(t *testing.T) {
	jpg := encodeTestImage(t, "jpeg")
	big := make([]byte, photos.MaxFileSize+1)
	copy(big, jpg)

	cases := []struct {
		name   string
		data   []byte
		status int
		code   string
	}{
		{"text file", []byte("hello, I am not a photo"), http.StatusUnsupportedMediaType, "unsupported_type"},
		{"empty", nil, http.StatusUnsupportedMediaType, "unsupported_type"},
		{"truncated jpeg", jpg[:len(jpg)/2], http.StatusBadRequest, "corrupt_image"},
		{"huge dimensions", hugePNG(t), http.StatusBadRequest, "dimensions_too_large"},
		{"over 3 MB", big, http.StatusRequestEntityTooLarge, "file_too_large"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newTestRouter()
			grantConsent(t, h, guestA)
			rec := upload(t, h, guestA, tc.data)
			if rec.Code != tc.status || decodeError(t, rec).Code != tc.code {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestPhotoUploadLimitPerGuest(t *testing.T) {
	h := newTestRouter()
	grantConsent(t, h, guestA)
	grantConsent(t, h, guestB)
	data := encodeTestImage(t, "jpeg")

	for i := 0; i < photos.MaxPhotosPerOwner; i++ {
		if rec := upload(t, h, guestA, data); rec.Code != http.StatusCreated {
			t.Fatalf("upload %d: status=%d", i, rec.Code)
		}
	}
	rec := upload(t, h, guestA, data)
	if rec.Code != http.StatusConflict || decodeError(t, rec).Code != "photo_limit_reached" {
		t.Fatalf("over limit: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := upload(t, h, guestB, data); rec.Code != http.StatusCreated {
		t.Fatalf("limit must be per guest: status=%d", rec.Code)
	}
}

func TestPhotoUploadIsProtected(t *testing.T) {
	h := newTestRouter()
	data := encodeTestImage(t, "jpeg")

	if rec := upload(t, h, "", data); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no guest: status=%d", rec.Code)
	}
	if rec := upload(t, h, "cccccccccccccccccccccccccccccccc", data); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unknown guest: status=%d", rec.Code)
	}
	rec := send(t, h, http.MethodPut, photosPath, guestA, "")
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, POST" {
		t.Fatalf("PUT: status=%d Allow=%q", rec.Code, rec.Header().Get("Allow"))
	}
	rec = send(t, h, http.MethodPut, photosPath+"/x", guestA, "")
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "DELETE, GET" {
		t.Fatalf("PUT item: status=%d Allow=%q", rec.Code, rec.Header().Get("Allow"))
	}
}

func uploadOK(t *testing.T, h http.Handler, guest string) photos.Photo {
	t.Helper()
	rec := upload(t, h, guest, encodeTestImage(t, "jpeg"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var p photos.Photo
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return p
}

func samePhoto(a, b photos.Photo) bool {
	return a.ID == b.ID && a.Format == b.Format && a.Width == b.Width && a.Height == b.Height && a.Size == b.Size && a.CreatedAt.Equal(b.CreatedAt) && a.Data == nil && b.Data == nil
}

func listPhotos(t *testing.T, h http.Handler, guest string) []photos.Photo {
	t.Helper()
	rec := send(t, h, http.MethodGet, photosPath, guest, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "data") {
		t.Fatalf("list must not contain photo bytes: %s", rec.Body.String())
	}
	var out struct {
		Photos []photos.Photo `json:"photos"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.Photos == nil {
		t.Fatalf("decode list: %v body=%s", err, rec.Body.String())
	}
	return out.Photos
}

func TestPhotoListAndGet(t *testing.T) {
	h := newTestRouter()
	grantConsent(t, h, guestA)

	if list := listPhotos(t, h, guestA); len(list) != 0 {
		t.Fatalf("new guest list = %+v", list)
	}
	p := uploadOK(t, h, guestA)
	list := listPhotos(t, h, guestA)
	if len(list) != 1 || !samePhoto(list[0], p) {
		t.Fatalf("list = %+v, want %+v", list, p)
	}

	rec := send(t, h, http.MethodGet, photosPath+"/"+p.ID, guestA, "")
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "data") {
		t.Fatalf("get: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got photos.Photo
	json.Unmarshal(rec.Body.Bytes(), &got)
	if !samePhoto(got, p) {
		t.Fatalf("get = %+v, want %+v", got, p)
	}
}

func TestPhotoDelete(t *testing.T) {
	h := newTestRouter()
	grantConsent(t, h, guestA)
	p := uploadOK(t, h, guestA)

	rec := send(t, h, http.MethodDelete, photosPath+"/"+p.ID, guestA, "")
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("delete: status=%d body=%s", rec.Code, rec.Body.String())
	}
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		rec := send(t, h, method, photosPath+"/"+p.ID, guestA, "")
		if rec.Code != http.StatusNotFound || decodeError(t, rec).Code != "photo_not_found" {
			t.Fatalf("%s after delete: status=%d body=%s", method, rec.Code, rec.Body.String())
		}
	}
	if list := listPhotos(t, h, guestA); len(list) != 0 {
		t.Fatalf("list after delete = %+v", list)
	}
}

func TestPhotoDeleteFreesGuestLimit(t *testing.T) {
	h := newTestRouter()
	grantConsent(t, h, guestA)
	var last photos.Photo
	for i := 0; i < photos.MaxPhotosPerOwner; i++ {
		last = uploadOK(t, h, guestA)
	}
	send(t, h, http.MethodDelete, photosPath+"/"+last.ID, guestA, "")
	uploadOK(t, h, guestA)
}

func TestPhotoAccessIsPerGuest(t *testing.T) {
	h := newTestRouter()
	grantConsent(t, h, guestA)
	p := uploadOK(t, h, guestA)

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		other := send(t, h, method, photosPath+"/"+p.ID, guestB, "")
		missing := send(t, h, method, photosPath+"/"+strings.Repeat("0", 32), guestB, "")
		if other.Code != http.StatusNotFound || other.Body.String() != missing.Body.String() {
			t.Fatalf("%s by other guest: status=%d body=%s", method, other.Code, other.Body.String())
		}
	}
	if list := listPhotos(t, h, guestB); len(list) != 0 {
		t.Fatalf("guest B sees guest A photos: %+v", list)
	}
	if rec := send(t, h, http.MethodGet, photosPath+"/"+p.ID, guestA, ""); rec.Code != http.StatusOK {
		t.Fatalf("owner photo gone after other guest attempts: status=%d", rec.Code)
	}
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		if rec := send(t, h, method, photosPath+"/"+p.ID, "", ""); rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s without guest: status=%d", method, rec.Code)
		}
	}
}

func TestPhotoUploadStoresFileWithoutMetadata(t *testing.T) {
	original, err := os.ReadFile("../photos/testdata/exif.jpg")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	deps := testDeps()
	h := NewRouter(deps)
	grantConsent(t, h, guestA)

	rec := upload(t, h, guestA, original)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var p photos.Photo
	json.Unmarshal(rec.Body.Bytes(), &p)
	stored, found, _ := deps.Photos.Get(context.Background(), guestA, p.ID)
	if !found {
		t.Fatal("photo not stored")
	}
	for _, secret := range []string{"Exif\x00\x00", "SecretPhoneMaker", "xmp-secret-location", "comment-secret"} {
		if bytes.Contains(stored.Data, []byte(secret)) {
			t.Fatalf("stored photo still contains %q", secret)
		}
	}
	if p.Size != int64(len(stored.Data)) || p.Size >= int64(len(original)) {
		t.Fatalf("size=%d stored=%d original=%d", p.Size, len(stored.Data), len(original))
	}
}
