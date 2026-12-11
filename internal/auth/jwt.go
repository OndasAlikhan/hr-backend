package auth

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

var ErrInvalidToken = errors.New("invalid token")

type Claims struct {
	Subject        string                         `json:"sub"`
	ResourceAccess map[string]resourceAccessEntry `json:"resource_access"`
	ExpiresAt      int64                          `json:"exp"`
}

type resourceAccessEntry struct {
	Roles []string `json:"roles"`
}

func (c Claims) RolesFor(clientID string) []string {
	if e, ok := c.ResourceAccess[clientID]; ok {
		return e.Roles
	}
	return nil
}

type parsedToken struct {
	header       map[string]any
	claims       Claims
	signingInput []byte
	signature    []byte
}

func parse(token string) (parsedToken, error) {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return parsedToken{}, ErrInvalidToken
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return parsedToken{}, ErrInvalidToken
	}
	var header map[string]any
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return parsedToken{}, ErrInvalidToken
	}

	claimsBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return parsedToken{}, ErrInvalidToken
	}
	var claims Claims
	if err := json.Unmarshal(claimsBytes, &claims); err != nil {
		return parsedToken{}, ErrInvalidToken
	}

	pt := parsedToken{header: header, claims: claims}
	if len(parts) >= 3 {
		pt.signingInput = []byte(parts[0] + "." + parts[1])
		sig, err := base64.RawURLEncoding.DecodeString(parts[2])
		if err != nil {
			return parsedToken{}, ErrInvalidToken
		}
		pt.signature = sig
	}
	return pt, nil
}
