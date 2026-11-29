package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"nexusai/api/internal/store"
)

func GenerateKey() (raw, prefix, hash string, err error) {
	var b [24]byte
	if _, err = rand.Read(b[:]); err != nil {
		return "", "", "", err
	}
	raw = "nx_" + hex.EncodeToString(b[:])
	h := sha256.Sum256([]byte(raw))
	hash = hex.EncodeToString(h[:])
	prefix = raw[:8]
	return raw, prefix, hash, nil
}

func HashOf(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}

// Validate returns key record or error. Revoked keys rejected. Never log raw key.
func Validate(s *store.Memory, raw string) (store.APIKey, error) {
	if raw == "" {
		return store.APIKey{}, errors.New("missing api key")
	}
	// Allow "Bearer " prefix.
	raw = strings.TrimPrefix(raw, "Bearer ")
	h := HashOf(raw)
	for _, k := range s.Keys {
		if k.Hash == h {
			if k.Revoked {
				return store.APIKey{}, errors.New("revoked key")
			}
			return k, nil
		}
	}
	return store.APIKey{}, errors.New("invalid key")
}
