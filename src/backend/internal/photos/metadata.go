package photos

import (
	"bytes"
	"encoding/binary"
	"errors"
)

var errBadStructure = errors.New("photos: unexpected file structure")

var pngSignature = []byte("\x89PNG\r\n\x1a\n")

var keptPNGChunks = map[string]bool{
	"IHDR": true, "PLTE": true, "IDAT": true, "IEND": true,
	"tRNS": true, "gAMA": true, "cHRM": true, "sRGB": true, "iCCP": true, "sBIT": true,
}

func StripMetadata(data []byte, format string) ([]byte, error) {
	switch format {
	case "jpeg":
		return stripJPEG(data)
	case "png":
		return stripPNG(data)
	}
	return nil, errBadStructure
}

func stripPNG(data []byte) ([]byte, error) {
	if !bytes.HasPrefix(data, pngSignature) {
		return nil, errBadStructure
	}
	out := make([]byte, 0, len(data))
	out = append(out, pngSignature...)
	pos := len(pngSignature)
	for {
		if pos+8 > len(data) {
			return nil, errBadStructure
		}
		length := int(binary.BigEndian.Uint32(data[pos : pos+4]))
		end := pos + 12 + length
		if length < 0 || end > len(data) || end < pos {
			return nil, errBadStructure
		}
		kind := string(data[pos+4 : pos+8])
		if keptPNGChunks[kind] {
			out = append(out, data[pos:end]...)
		}
		pos = end
		if kind == "IEND" {
			return out, nil
		}
	}
}

func keepJPEGSegment(marker byte, payload []byte) bool {
	switch {
	case marker == 0xFE:
		return false
	case marker == 0xE0:
		return bytes.HasPrefix(payload, []byte("JFIF\x00"))
	case marker == 0xE2:
		return bytes.HasPrefix(payload, []byte("ICC_PROFILE\x00"))
	case marker == 0xEE:
		return bytes.HasPrefix(payload, []byte("Adobe"))
	case marker >= 0xE1 && marker <= 0xEF:
		return false
	}
	return true
}

func stripJPEG(data []byte) ([]byte, error) {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return nil, errBadStructure
	}
	out := make([]byte, 0, len(data))
	out = append(out, 0xFF, 0xD8)
	pos := 2
	for {
		if pos >= len(data) || data[pos] != 0xFF {
			return nil, errBadStructure
		}
		for pos < len(data) && data[pos] == 0xFF {
			pos++
		}
		if pos >= len(data) {
			return nil, errBadStructure
		}
		marker := data[pos]
		pos++

		switch {
		case marker == 0xD9:
			return append(out, 0xFF, 0xD9), nil
		case marker == 0x01 || (marker >= 0xD0 && marker <= 0xD7):
			out = append(out, 0xFF, marker)
			continue
		case marker == 0x00 || marker == 0xD8:
			return nil, errBadStructure
		}

		if pos+2 > len(data) {
			return nil, errBadStructure
		}
		length := int(binary.BigEndian.Uint16(data[pos : pos+2]))
		end := pos + length
		if length < 2 || end > len(data) {
			return nil, errBadStructure
		}
		if keepJPEGSegment(marker, data[pos+2:end]) {
			out = append(out, 0xFF, marker)
			out = append(out, data[pos:end]...)
		}
		pos = end

		if marker == 0xDA {
			scanEnd, err := endOfScan(data, pos)
			if err != nil {
				return nil, err
			}
			out = append(out, data[pos:scanEnd]...)
			pos = scanEnd
		}
	}
}

func endOfScan(data []byte, pos int) (int, error) {
	for i := pos; i+1 < len(data); i++ {
		if data[i] != 0xFF {
			continue
		}
		next := data[i+1]
		if next == 0x00 || next == 0xFF || (next >= 0xD0 && next <= 0xD7) {
			continue
		}
		return i, nil
	}
	return 0, errBadStructure
}
