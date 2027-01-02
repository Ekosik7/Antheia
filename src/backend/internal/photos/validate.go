package photos

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
)

const (
	MaxFileSize  = 3 << 20
	MaxDimension = 6000
)

var (
	ErrFileTooLarge       = errors.New("photos: file is too large")
	ErrUnsupportedType    = errors.New("photos: unsupported file type")
	ErrDimensionsTooLarge = errors.New("photos: image dimensions are too large")
	ErrCorruptImage       = errors.New("photos: image cannot be decoded")
)

type Info struct {
	Format string
	Width  int
	Height int
	Size   int64
}

type codec struct {
	name         string
	decodeConfig func(io.Reader) (image.Config, error)
	decode       func(io.Reader) (image.Image, error)
}

var codecs = map[string]codec{
	"image/jpeg": {name: "jpeg", decodeConfig: jpeg.DecodeConfig, decode: jpeg.Decode},
	"image/png":  {name: "png", decodeConfig: png.DecodeConfig, decode: png.Decode},
}

func Validate(r io.Reader) (Info, error) {
	_, info, err := Load(r)
	return info, err
}

func Load(r io.Reader) ([]byte, Info, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxFileSize+1))
	if err != nil {
		return nil, Info{}, fmt.Errorf("photos: read: %w", err)
	}
	if len(data) > MaxFileSize {
		return nil, Info{}, ErrFileTooLarge
	}

	c, ok := codecs[http.DetectContentType(data)]
	if !ok {
		return nil, Info{}, ErrUnsupportedType
	}

	cfg, err := c.decodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, Info{}, ErrCorruptImage
	}
	if cfg.Width > MaxDimension || cfg.Height > MaxDimension {
		return nil, Info{}, ErrDimensionsTooLarge
	}

	clean, err := StripMetadata(data, c.name)
	if err != nil {
		return nil, Info{}, ErrCorruptImage
	}
	if _, err := c.decode(bytes.NewReader(clean)); err != nil {
		return nil, Info{}, ErrCorruptImage
	}

	return clean, Info{Format: c.name, Width: cfg.Width, Height: cfg.Height, Size: int64(len(clean))}, nil
}
