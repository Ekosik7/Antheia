package ids

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func New() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("ids: generate: %w", err)
	}
	return hex.EncodeToString(b), nil
}
