package jwt

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lestrrat-go/jwx/v4/jwk"
	"github.com/metal-stack/security"
)

type ExtendedClaims struct {
	Groups          []string          `json:"groups"`
	EMail           string            `json:"email"`
	Name            string            `json:"name"`
	FederatedClaims map[string]string `json:"federated_claims"`
}

// CreateToken creates a jwt token with the given claims, signed with the given private key and method.
// All given claims are merged into one claim set, later claims override earlier ones.
func CreateToken(method jwt.SigningMethod, privKey jwk.Key, cl any, privateClaims ...any) (string, error) {
	merged := jwt.MapClaims{}
	for _, c := range append([]any{cl}, privateClaims...) {
		raw, err := json.Marshal(c)
		if err != nil {
			return "", fmt.Errorf("unable to marshal claims: %w", err)
		}
		err = json.Unmarshal(raw, &merged)
		if err != nil {
			return "", fmt.Errorf("unable to merge claims: %w", err)
		}
	}
	return security.CreateToken(method, privKey, merged)
}

func GenerateToken(tenant string, grps []string, issuedAt, expiresAt time.Time) (string, error) {
	alg := jwt.SigningMethodRS256

	_, privateKey, err := security.CreateWebkeyPair(alg, "sig", 0)
	if err != nil {
		return "", err
	}

	cl := jwt.RegisteredClaims{
		Issuer:    "https://dex.test.metal-stack.io/dex",
		Subject:   "achim",
		Audience:  jwt.ClaimStrings{"theAudience"},
		ExpiresAt: jwt.NewNumericDate(expiresAt),
		IssuedAt:  jwt.NewNumericDate(issuedAt),
		NotBefore: nil,
	}

	fed := map[string]string{
		"connector_id": tenant + "_ldap_openldap",
		"user_id":      "cn=achim.admin,ou=People,dc=tenant,dc=de",
	}

	privateClaims := ExtendedClaims{
		Groups:          grps,
		EMail:           "achim.admin@tenant.de",
		Name:            "achim",
		FederatedClaims: fed,
	}

	return CreateToken(alg, privateKey, cl, privateClaims)
}

// DexTokenGenerator provides MustCreateTokenAndKeys as the dex-variant-impl of the security.TokenProvider to create tokens for testing.
type DexTokenGenerator struct {
	FederatedClaims map[string]string
}

// MustCreateTokenAndKeys creates a keyset and token, panics on error
func (d *DexTokenGenerator) MustCreateTokenAndKeys(cfg *security.TokenCfg) (token string, pubKey jwk.Key, privKey jwk.Key) {
	token, pubKey, privKey, err := d.CreateTokenAndKeys(cfg)
	if err != nil {
		panic(err)
	}
	return token, pubKey, privKey
}

// CreateTokenAndKeys creates a keyset and token
func (d *DexTokenGenerator) CreateTokenAndKeys(cfg *security.TokenCfg) (token string, pubKey jwk.Key, privKey jwk.Key, err error) {
	pubKey, privKey, err = security.CreateWebkeyPair(cfg.Alg, "sig", cfg.KeyBitlength)
	if err != nil {
		return "", nil, nil, err
	}

	cl := jwt.RegisteredClaims{
		Issuer:    cfg.IssuerUrl,
		Subject:   cfg.Subject,
		Audience:  cfg.Audience,
		ExpiresAt: jwt.NewNumericDate(cfg.ExpiresAt),
		NotBefore: jwt.NewNumericDate(cfg.IssuedAt),
		IssuedAt:  jwt.NewNumericDate(cfg.IssuedAt),
		ID:        cfg.Id,
	}

	pcl := ExtendedClaims{
		Name:            cfg.Name,
		EMail:           cfg.Email,
		Groups:          cfg.Roles,
		FederatedClaims: d.FederatedClaims,
	}

	token, err = CreateToken(cfg.Alg, privKey, cl, pcl)
	if err != nil {
		return "", nil, nil, err
	}

	return token, pubKey, privKey, nil
}
