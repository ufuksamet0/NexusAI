package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Minimal JWT (HS256) for local OIDC-light when JWT_SECRET set.
// Claims: {sub, role, exp}. Full OIDC discovery (JWKS) queued —
// this provides verified RBAC without external IdP, never faked as OIDC.

type Claims struct {
	Sub  string `json:"sub"`
	Role string `json:"role"`
	Exp  int64  `json:"exp"`
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func IssueJWT(secret, sub, role string, ttl time.Duration) (string, error) {
	if secret == "" {
		return "", errors.New("jwt disabled")
	}
	h, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	c, _ := json.Marshal(Claims{sub, role, time.Now().Add(ttl).Unix()})
	unsigned := b64(h) + "." + b64(c)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsigned))
	return unsigned + "." + b64(mac.Sum(nil)), nil
}

func ValidateJWT(secret, raw string) (Claims, error) {
	var c Claims
	parts := strings.Split(raw, ".")
	if len(parts) != 3 || secret == "" {
		return c, errors.New("invalid jwt")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	var sig []byte
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(sig, mac.Sum(nil)) {
		return c, errors.New("bad signature")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(payload, &c); err != nil {
		return c, err
	}
	if time.Now().Unix() > c.Exp {
		return c, errors.New("expired")
	}
	return c, nil
}

func RoleScopes(role string) []string {
	switch role {
	case "owner", "admin":
		return []string{"gateway", "manage"}
	case "member":
		return []string{"gateway"}
	default:
		return []string{}
	}
}
