package photos

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
)

func testImage(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 20), G: uint8(y * 20), B: 120, A: 255})
		}
	}
	return img
}

func makeJPEG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, testImage(10, 10), nil); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return buf.Bytes()
}

func makePNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, testImage(10, 10)); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func padTo(data []byte, size int) []byte {
	out := make([]byte, size)
	copy(out, data)
	return out
}

func TestValidateAcceptsJPEG(t *testing.T) {
	data := makeJPEG(t)
	info, err := Validate(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("valid jpeg rejected: %v", err)
	}
	if info.Format != "jpeg" || info.Width != 10 || info.Height != 10 || info.Size != int64(len(data)) {
		t.Fatalf("info = %+v", info)
	}
}

func TestValidateAcceptsPNG(t *testing.T) {
	info, err := Validate(bytes.NewReader(makePNG(t)))
	if err != nil {
		t.Fatalf("valid png rejected: %v", err)
	}
	if info.Format != "png" || info.Width != 10 || info.Height != 10 {
		t.Fatalf("info = %+v", info)
	}
}

func TestValidateRejectsUnsupportedTypes(t *testing.T) {
	var gifData bytes.Buffer
	if err := gif.Encode(&gifData, testImage(10, 10), nil); err != nil {
		t.Fatalf("encode gif: %v", err)
	}

	cases := map[string][]byte{
		"gif":               gifData.Bytes(),
		"text named as jpg": []byte("this is not an image, only a renamed text file"),
		"pdf":               []byte("%PDF-1.4\n1 0 obj\n"),
		"empty":             {},
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Validate(bytes.NewReader(data)); !errors.Is(err, ErrUnsupportedType) {
				t.Fatalf("err = %v, want ErrUnsupportedType", err)
			}
		})
	}
}

type countingReader struct {
	read int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0xFF
	}
	c.read += int64(len(p))
	return len(p), nil
}

func TestValidateRejectsTooLargeFile(t *testing.T) {
	jpg := makeJPEG(t)

	if _, err := Validate(bytes.NewReader(padTo(jpg, MaxFileSize+1))); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("one byte over limit: err = %v, want ErrFileTooLarge", err)
	}

	info, err := Validate(bytes.NewReader(padTo(jpg, MaxFileSize)))
	if err != nil {
		t.Fatalf("file of exactly MaxFileSize rejected: %v", err)
	}
	if info.Size != int64(len(jpg)) {
		t.Fatalf("size = %d, want %d: padding after the end of the image must be dropped", info.Size, len(jpg))
	}

	endless := &countingReader{}
	if _, err := Validate(endless); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("endless stream: err = %v, want ErrFileTooLarge", err)
	}
	if endless.read > 2*MaxFileSize {
		t.Fatalf("validator read %d bytes from an endless stream", endless.read)
	}
}

func TestValidateRejectsCorruptImage(t *testing.T) {
	jpg := makeJPEG(t)
	pngData := makePNG(t)

	cases := map[string][]byte{
		"truncated jpeg":       jpg[:len(jpg)/2],
		"jpeg header only":     jpg[:4],
		"jpeg magic + garbage": append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{0x42}, 200)...),
		"truncated png":        pngData[:len(pngData)/2],
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Validate(bytes.NewReader(data)); !errors.Is(err, ErrCorruptImage) {
				t.Fatalf("err = %v, want ErrCorruptImage", err)
			}
		})
	}
}

func withPNGSize(t *testing.T, w, h uint32) []byte {
	t.Helper()
	data := append([]byte(nil), makePNG(t)...)
	binary.BigEndian.PutUint32(data[16:20], w)
	binary.BigEndian.PutUint32(data[20:24], h)
	binary.BigEndian.PutUint32(data[29:33], crc32.ChecksumIEEE(data[12:29]))
	return data
}

func TestValidateRejectsHugeDimensions(t *testing.T) {
	cases := map[string][]byte{
		"7000x7000": withPNGSize(t, 7000, 7000),
		"wide":      withPNGSize(t, MaxDimension+1, 10),
		"tall":      withPNGSize(t, 10, MaxDimension+1),
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Validate(bytes.NewReader(data)); !errors.Is(err, ErrDimensionsTooLarge) {
				t.Fatalf("err = %v, want ErrDimensionsTooLarge", err)
			}
		})
	}
}
