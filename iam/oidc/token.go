package main

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type OIDCTokenGenerator struct {
	issuer     string
	audience   string
	privateKey *rsa.PrivateKey
}

type OIDCClaims struct {
	jwt.RegisteredClaims
	Email            string         `json:"email,omitempty"`
	EmailVerified    bool           `json:"email_verified,omitempty"`
	Name             string         `json:"name,omitempty"`
	Subject          string         `json:"sub"`
	Azp              string         `json:"azp,omitempty"`
	AdditionalClaims map[string]any `json:"-"`
}

func NewOIDCTokenGenerator(issuer, audience string) (*OIDCTokenGenerator, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, fmt.Errorf("failed to generate RSA key: %w", err)
	}

	return &OIDCTokenGenerator{
		issuer:     issuer,
		audience:   audience,
		privateKey: privateKey,
	}, nil
}

func (g *OIDCTokenGenerator) GenerateToken(subject string, additionalClaims map[string]any) (string, error) {
	now := time.Now()
	claims := OIDCClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    g.issuer,
			Subject:   subject,
			Audience:  jwt.ClaimStrings{g.audience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			NotBefore: jwt.NewNumericDate(now),
			ID:        generateJTI(),
		},
		Subject:          subject,
		AdditionalClaims: additionalClaims,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	tokenString, err := token.SignedString(g.privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

func (g *OIDCTokenGenerator) GetPublicKeyJWK() (map[string]any, error) {
	publicKey := &g.privateKey.PublicKey

	nBytes := publicKey.N.Bytes()
	eBytes := make([]byte, 4)
	eVal := publicKey.E
	for i := 3; i >= 0 && eVal > 0; i-- {
		eBytes[i] = byte(eVal & 0xff)
		eVal >>= 8
	}

	eBytes = trimLeadingZeros(eBytes)

	jwk := map[string]any{
		"kty": "RSA",
		"use": "sig",
		"alg": "RS256",
		"n":   base64.RawURLEncoding.EncodeToString(nBytes),
		"e":   base64.RawURLEncoding.EncodeToString(eBytes),
		"kid": "1",
	}

	return jwk, nil
}

func (c OIDCClaims) MarshalJSON() ([]byte, error) {
	type Alias OIDCClaims
	aux := struct {
		Alias
	}{
		Alias: (Alias)(c),
	}

	data, err := json.Marshal(aux)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	maps.Copy(result, c.AdditionalClaims)

	return json.Marshal(result)
}

func generateJTI() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func trimLeadingZeros(bytes []byte) []byte {
	for i, b := range bytes {
		if b != 0 {
			return bytes[i:]
		}
	}
	return []byte{0}
}
