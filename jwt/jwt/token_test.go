package jwt

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lestrrat-go/jwx/v4/jwk"
	"github.com/metal-stack/security"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateSimpleToken(t *testing.T) {

	alg := jwt.SigningMethodRS256

	publicKey, privateKey, err := security.CreateWebkeyPair(alg, "sig", 0)
	require.NoError(t, err, "error creating keypair")

	cl := jwt.RegisteredClaims{
		Subject:   "subject",
		Issuer:    "issuer",
		ExpiresAt: jwt.NewNumericDate(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
		NotBefore: jwt.NewNumericDate(time.Date(2016, 1, 1, 0, 0, 0, 0, time.UTC)),
		Audience:  jwt.ClaimStrings{"leela", "fry"},
	}

	token, err := CreateToken(alg, privateKey, cl)
	require.NoError(t, err, "error creating token")
	assert.NotEmpty(t, token)

	parsedClaims := &jwt.RegisteredClaims{}
	err = parseVerified(token, alg, publicKey, parsedClaims)
	require.NoError(t, err, "error parsing claims")
	require.Equal(t, "subject", parsedClaims.Subject)
	require.Equal(t, "issuer", parsedClaims.Issuer)
}

func TestGenerateFullToken(t *testing.T) {

	alg := jwt.SigningMethodRS256

	publicKey, privateKey, err := security.CreateWebkeyPair(alg, "sig", 0)
	require.NoError(t, err, "error creating keypair")

	cl := jwt.RegisteredClaims{
		Issuer:    "https://dex.test.metal-stack.io/dex",
		Subject:   "achim",
		Audience:  jwt.ClaimStrings{"cli-id1", "cli-id2"},
		ExpiresAt: jwt.NewNumericDate(time.Unix(1557410799, 0)),
		IssuedAt:  jwt.NewNumericDate(time.Unix(1557381999, 0)),
	}

	fed := map[string]string{
		"connector_id": "tenant_ldap_openldap",
		"user_id":      "cn=achim.admin,ou=People,dc=tenant,dc=de",
	}

	privateClaims := ExtendedClaims{
		Groups: []string{
			"k8s_kaas-admin",
			"k8s_kaas-edit",
			"k8s_kaas-view",
			"k8s_development__cluster-admin",
			"k8s_production__cluster-admin",
			"k8s_staging__cluster-admin",
		},
		EMail:           "achim.admin@tenant.de",
		Name:            "achim",
		FederatedClaims: fed,
	}

	token, err := CreateToken(alg, privateKey, cl, privateClaims)
	require.NoError(t, err, "error creating token")
	assert.NotEmpty(t, token)

	parsedClaims := &struct {
		jwt.RegisteredClaims
		ExtendedClaims
	}{}
	err = parseVerified(token, alg, publicKey, parsedClaims)
	require.NoError(t, err, "error parsing claims")
	extendedClaims := parsedClaims.ExtendedClaims
	assert.Equal(t, "achim", parsedClaims.Subject)
	assert.Equal(t, jwt.ClaimStrings{"cli-id1", "cli-id2"}, parsedClaims.Audience)
	assert.Equal(t, "achim.admin@tenant.de", extendedClaims.EMail)
	assert.Equal(t, "tenant_ldap_openldap", extendedClaims.FederatedClaims["connector_id"])
	assert.Equal(t, "cn=achim.admin,ou=People,dc=tenant,dc=de", extendedClaims.FederatedClaims["user_id"])
	assert.Len(t, extendedClaims.Groups, 6)
}

// parseVerified verifies the signature of the given token with the public key and decodes its claims.
// Time based claims are not validated, the test tokens are expired.
func parseVerified(token string, alg jwt.SigningMethod, publicKey jwk.Key, claims jwt.Claims) error {
	rawKey, err := jwk.Export[any](publicKey)
	if err != nil {
		return err
	}
	_, err = jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) {
		return rawKey, nil
	}, jwt.WithValidMethods([]string{alg.Alg()}), jwt.WithoutClaimsValidation())
	return err
}
