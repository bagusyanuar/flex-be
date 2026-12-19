package jwt

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken  = errors.New("invalid or expired token")
	ErrInvalidKey    = errors.New("invalid RSA key")
	ErrTokenExpired  = errors.New("token has expired")
	ErrInvalidMethod = errors.New("unexpected signing method")
)

// Claims represents the JWT payload.
type Claims struct {
	UserID         string `json:"user_id,omitempty"`
	Email          string `json:"email,omitempty"`
	Name           string `json:"name,omitempty"`
	Role           string `json:"role,omitempty"`
	RoleID         string `json:"role_id,omitempty"`
	OrganizationID string `json:"organization_id,omitempty"`
	BrandID        string `json:"brand_id,omitempty"`
	OutletID       string `json:"outlet_id,omitempty"`
	ShiftID        string `json:"shift_id,omitempty"`
	jwt.RegisteredClaims
}

// TokenPayload carries claims to be embedded into newly issued JWT tokens.
type TokenPayload struct {
	UserID         string
	Email          string
	Name           string
	Role           string
	RoleID         string
	OrganizationID string
	BrandID        string
	OutletID       string
	ShiftID        string
	Duration       time.Duration
}

// JWK represents a single JSON Web Key entry for RSA public key distribution.
type JWK struct {
	Kty string `json:"kty"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// JWKS represents a JSON Web Key Set payload served at /.well-known/jwks.json.
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// Manager handles RSA RS256 token creation, validation, and JWKS export.
type Manager struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	issuer     string
	audience   string
	keyID      string
}

// NewRSAManager creates a new RS256 JWT Manager with a deterministic Key ID (kid).
func NewRSAManager(privateKey *rsa.PrivateKey, publicKey *rsa.PublicKey, issuer, audience string) *Manager {
	return &Manager{
		privateKey: privateKey,
		publicKey:  publicKey,
		issuer:     issuer,
		audience:   audience,
		keyID:      computeKeyID(publicKey),
	}
}

// KeyID returns the deterministic key identifier embedded in JWT headers and JWKS.
func (m *Manager) KeyID() string {
	return m.keyID
}

// JWKS returns the public JSON Web Key Set for external services.
func (m *Manager) JWKS() JWKS {
	if m.publicKey == nil {
		return JWKS{Keys: []JWK{}}
	}

	n := base64.RawURLEncoding.EncodeToString(m.publicKey.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(m.publicKey.E)).Bytes())

	return JWKS{
		Keys: []JWK{
			{
				Kty: "RSA",
				Use: "sig",
				Alg: "RS256",
				Kid: m.keyID,
				N:   n,
				E:   e,
			},
		},
	}
}

// GenerateToken issues a signed RS256 JWT token based on the provided payload and duration.
func (m *Manager) GenerateToken(p TokenPayload) (string, error) {
	if m.privateKey == nil {
		return "", errors.New("rsa private key is required to sign tokens")
	}

	now := time.Now()
	claims := Claims{
		UserID:         p.UserID,
		Email:          p.Email,
		Name:           p.Name,
		Role:           p.Role,
		RoleID:         p.RoleID,
		OrganizationID: p.OrganizationID,
		BrandID:        p.BrandID,
		OutletID:       p.OutletID,
		ShiftID:        p.ShiftID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Audience:  jwt.ClaimStrings{m.audience},
			Subject:   p.UserID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(p.Duration)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	if m.keyID != "" {
		token.Header["kid"] = m.keyID
	}
	return token.SignedString(m.privateKey)
}

// ParseToken validates and extracts claims from an RS256 token string.
func (m *Manager) ParseToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("%w: %v", ErrInvalidMethod, t.Header["alg"])
		}
		return m.publicKey, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrInvalidToken
	}

	if !token.Valid {
		return nil, ErrInvalidToken
	}

	if claims.UserID == "" {
		claims.UserID = claims.Subject
	}

	return claims, nil
}

// GenerateRSAKeyPair creates a new RSA keypair of the given bit size (e.g. 2048).
func GenerateRSAKeyPair(bits int) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, nil, err
	}
	return privKey, &privKey.PublicKey, nil
}

// ParsePrivateKeyFromPEM parses an RSA private key from PEM bytes (PKCS#1 or PKCS#8).
func ParsePrivateKeyFromPEM(pemBytes []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, ErrInvalidKey
	}

	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}

	parsedKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err == nil {
		if rsaKey, ok := parsedKey.(*rsa.PrivateKey); ok {
			return rsaKey, nil
		}
	}

	return nil, ErrInvalidKey
}

// ParsePublicKeyFromPEM parses an RSA public key from PEM bytes (PKIX or PKCS#1).
func ParsePublicKeyFromPEM(pemBytes []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, ErrInvalidKey
	}

	parsedKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err == nil {
		if rsaKey, ok := parsedKey.(*rsa.PublicKey); ok {
			return rsaKey, nil
		}
	}

	if key, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
		return key, nil
	}

	return nil, ErrInvalidKey
}

func computeKeyID(pub *rsa.PublicKey) string {
	if pub == nil {
		return ""
	}
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(der)
	return base64.RawURLEncoding.EncodeToString(sum[:8])
}
