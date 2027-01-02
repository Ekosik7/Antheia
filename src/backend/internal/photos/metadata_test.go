package photos

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

var fixtureSecrets = map[string][]string{
	"exif.jpg":             {"Exif\x00\x00", "SecretPhoneMaker", "SecretPhoneModel", "xmp-secret-location", "comment-secret"},
	"exif_progressive.jpg": {"Exif\x00\x00", "SecretPhoneMaker", "SecretPhoneModel", "xmp-secret-location", "comment-secret"},
	"exif.png":             {"eXIf", "SecretPhoneMaker", "tEXt", "Secret Person", "iTXt", "Almaty secret street"},
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return data
}

func decodeAny(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return img
}

func samePixels(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			r1, g1, b1, a1 := a.At(x, y).RGBA()
			r2, g2, b2, a2 := b.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 || a1 != a2 {
				return false
			}
		}
	}
	return true
}

func TestLoadRemovesMetadataFromRealFiles(t *testing.T) {
	for name, secrets := range fixtureSecrets {
		t.Run(name, func(t *testing.T) {
			original := readFixture(t, name)
			for _, s := range secrets {
				if !bytes.Contains(original, []byte(s)) {
					t.Fatalf("fixture lacks %q, the test would prove nothing", s)
				}
			}

			clean, info, err := Load(bytes.NewReader(original))
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			for _, s := range secrets {
				if bytes.Contains(clean, []byte(s)) {
					t.Fatalf("metadata %q survived", s)
				}
			}
			colorProfile := "ICC_PROFILE\x00"
			if info.Format == "png" {
				colorProfile = "iCCP"
			}
			if !bytes.Contains(clean, []byte(colorProfile)) {
				t.Fatal("color profile was removed")
			}
			if info.Width != 32 || info.Height != 24 || info.Size != int64(len(clean)) || len(clean) >= len(original) {
				t.Fatalf("info = %+v, clean %d bytes, original %d bytes", info, len(clean), len(original))
			}
			if !samePixels(decodeAny(t, original), decodeAny(t, clean)) {
				t.Fatal("pixels changed")
			}
			again, err := StripMetadata(clean, info.Format)
			if err != nil || !bytes.Equal(again, clean) {
				t.Fatalf("second pass changed the file: err=%v", err)
			}
		})
	}
}

func TestStripKeepsCleanFilesUnchanged(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	var j, p bytes.Buffer
	jpeg.Encode(&j, img, nil)
	png.Encode(&p, img)

	for format, data := range map[string][]byte{"jpeg": j.Bytes(), "png": p.Bytes()} {
		clean, err := StripMetadata(data, format)
		if err != nil || !bytes.Equal(clean, data) {
			t.Fatalf("%s: clean file changed, err=%v", format, err)
		}
	}
}

func TestStripDropsDataAfterTheImage(t *testing.T) {
	for name, format := range map[string]string{"exif.jpg": "jpeg", "exif.png": "png"} {
		data := append(readFixture(t, name), []byte("hidden-after-end")...)
		clean, err := StripMetadata(data, format)
		if err != nil || bytes.Contains(clean, []byte("hidden-after-end")) {
			t.Fatalf("%s: trailing data kept, err=%v", name, err)
		}
	}
}

func TestStripRejectsBrokenStructure(t *testing.T) {
	jpg := readFixture(t, "exif.jpg")
	pngData := readFixture(t, "exif.png")
	cases := []struct {
		name   string
		format string
		data   []byte
	}{
		{"jpeg without start marker", "jpeg", jpg[2:]},
		{"jpeg cut inside a segment", "jpeg", jpg[:30]},
		{"jpeg segment longer than file", "jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE1, 0xFF, 0xFF, 1, 2}},
		{"jpeg segment length below 2", "jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE1, 0x00, 0x01}},
		{"jpeg scan without end", "jpeg", jpg[:len(jpg)-2]},
		{"png without signature", "png", pngData[8:]},
		{"png chunk longer than file", "png", append(append([]byte{}, pngSignature...), 0x7F, 0xFF, 0xFF, 0xFF, 'I', 'H', 'D', 'R')},
		{"png without IEND", "png", pngData[:len(pngData)-12]},
		{"unknown format", "gif", jpg},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := StripMetadata(tc.data, tc.format); !errors.Is(err, errBadStructure) {
				t.Fatalf("err = %v, want errBadStructure", err)
			}
		})
	}
}

func TestStripSurvivesDamagedFiles(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for name, format := range map[string]string{"exif.jpg": "jpeg", "exif_progressive.jpg": "jpeg", "exif.png": "png"} {
		original := readFixture(t, name)
		for i := 0; i < 3000; i++ {
			data := append([]byte{}, original...)
			for n := rng.Intn(4) + 1; n > 0; n-- {
				data[rng.Intn(len(data))] = byte(rng.Intn(256))
			}
			if rng.Intn(3) == 0 {
				data = data[:rng.Intn(len(data))]
			}
			StripMetadata(data, format)
		}
	}
}

func FuzzStripMetadata(f *testing.F) {
	for name := range fixtureSecrets {
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data, filepath.Ext(name) == ".png")
	}
	f.Fuzz(func(t *testing.T, data []byte, isPNG bool) {
		format := "jpeg"
		if isPNG {
			format = "png"
		}
		clean, err := StripMetadata(data, format)
		if err == nil && len(clean) > len(data)+2 {
			t.Fatalf("output %d bytes grew beyond input %d", len(clean), len(data))
		}
	})
}
