package auth

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"sync"
	"time"
)

type Validator interface {
	Validate(ctx context.Context, token string) (Claims, error)
}

// DemoValidator imitates a successful Keycloak check and returns the claims
// parsed from the token without verifying its signature. For the demo
// environment with test data only.
type DemoValidator struct{}

func (DemoValidator) Validate(_ context.Context, token string) (Claims, error) {
	pt, err := parse(token)
	if err != nil {
		return Claims{}, err
	}
	return pt.claims, nil
}

// ProductionValidator verifies the access token signature against Keycloak
// JWKS keys and checks expiration before returning the claims.
type ProductionValidator struct {
	jwksURL string
	client  *http.Client

	mu   sync.RWMutex
	keys map[string]*rsa.PublicKey
}

func NewProductionValidator(jwksURL string) *ProductionValidator {
	return &ProductionValidator{
		jwksURL: jwksURL,
		client:  &http.Client{Timeout: 5 * time.Second},
		keys:    map[string]*rsa.PublicKey{},
	}
}

func (v *ProductionValidator) Validate(ctx context.Context, token string) (Claims, error) {
	pt, err := parse(token)
	if err != nil {
		return Claims{}, err
	}
	if len(pt.signature) == 0 {
		return Claims{}, ErrInvalidToken
	}
	if alg, _ := pt.header["alg"].(string); alg != "RS256" {
		return Claims{}, ErrInvalidToken
	}
	kid, _ := pt.header["kid"].(string)

	key, err := v.key(ctx, kid)
	if err != nil {
		return Claims{}, err
	}

	hashed := sha256.Sum256(pt.signingInput)
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, hashed[:], pt.signature); err != nil {
		return Claims{}, ErrInvalidToken
	}
	if pt.claims.ExpiresAt != 0 && time.Now().Unix() >= pt.claims.ExpiresAt {
		return Claims{}, ErrInvalidToken
	}
	return pt.claims, nil
}

func (v *ProductionValidator) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	v.mu.RLock()
	key := v.keys[kid]
	v.mu.RUnlock()
	if key != nil {
		return key, nil
	}
	if err := v.refresh(ctx); err != nil {
		return nil, err
	}
	v.mu.RLock()
	key = v.keys[kid]
	v.mu.RUnlock()
	if key == nil {
		return nil, ErrInvalidToken
	}
	return key, nil
}

type jwksResponse struct {
	Keys []struct {
		Kid string `json:"kid"`
		Kty string `json:"kty"`
		N   string `json:"n"`
		E   string `json:"e"`
	} `json:"keys"`
}

func (v *ProductionValidator) refresh(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return err
	}
	resp, err := v.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ErrInvalidToken
	}

	var body jwksResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return err
	}

	keys := map[string]*rsa.PublicKey{}
	for _, k := range body.Keys {
		if k.Kty != "RSA" {
			continue
		}
		nBytes, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			continue
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{
			N: new(big.Int).SetBytes(nBytes),
			E: int(new(big.Int).SetBytes(eBytes).Int64()),
		}
	}

	v.mu.Lock()
	v.keys = keys
	v.mu.Unlock()
	return nil
}
