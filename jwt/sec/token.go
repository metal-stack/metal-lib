package sec

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/golang-jwt/jwt/v5"
	"github.com/metal-stack/metal-lib/auth"
	"github.com/metal-stack/metal-lib/jwt/grp"
	"github.com/metal-stack/security"
)

var signatureAlgorithms = []string{
	jwt.SigningMethodRS256.Alg(),
	jwt.SigningMethodRS384.Alg(),
	jwt.SigningMethodRS512.Alg(),
	jwt.SigningMethodES256.Alg(),
	jwt.SigningMethodES384.Alg(),
	jwt.SigningMethodES512.Alg(),
	jwt.SigningMethodPS256.Alg(),
	jwt.SigningMethodPS384.Alg(),
	jwt.SigningMethodPS512.Alg(),
	jwt.SigningMethodEdDSA.Alg(),
}

// parseUnverified decodes the claims of the given jwt token into claims without verifying its signature.
// Only tokens signed with one of the supported signatureAlgorithms are accepted.
func parseUnverified(token string, claims any) error {
	parser := jwt.NewParser()
	webToken, parts, err := parser.ParseUnverified(token, jwt.MapClaims{})
	if err != nil {
		return fmt.Errorf("error parsing token: %w", err)
	}
	if !slices.Contains(signatureAlgorithms, webToken.Method.Alg()) {
		return fmt.Errorf("error parsing token: unsupported signature algorithm %q", webToken.Method.Alg())
	}

	payload, err := parser.DecodeSegment(parts[1])
	if err != nil {
		return fmt.Errorf("error parsing token claims: %w", err)
	}
	err = json.Unmarshal(payload, claims)
	if err != nil {
		return fmt.Errorf("error parsing token claims: %w", err)
	}
	return nil
}

// ParseTokenUnvalidated extracts information from the given jwt token without validating it
func (p *Plugin) ParseTokenUnvalidated(token string) (*security.User, *security.Claims, error) {

	parsedClaims := &security.Claims{}
	err := parseUnverified(token, parsedClaims)
	if err != nil {
		return nil, nil, err
	}

	user, err := p.ExtractUserProcessGroups(parsedClaims)
	if err != nil {
		return nil, nil, fmt.Errorf("error extracting user: %w", err)
	}

	return user, parsedClaims, nil
}

// ParseTokenUnvalidated extracts information from the given jwt token without validating it.
// FederatedClaims are optional and
// ResourceAccess are constructed from Roles and Groups claims.
func ParseTokenUnvalidatedUnfiltered(token string) (*security.User, *auth.Claims, error) {

	parsedClaims := &auth.Claims{}
	err := parseUnverified(token, parsedClaims)
	if err != nil {
		return nil, nil, err
	}

	// check federated claims
	tenant := ""
	var res []security.ResourceAccess
	if parsedClaims.FederatedClaims != nil {
		// "old" token with groups-claim
		cid := parsedClaims.FederatedClaims["connector_id"]
		if cid != "" {
			tenant, _, err = grp.ParseConnectorId(cid)
			if err == nil {
				for _, g := range parsedClaims.Groups {
					res = append(res, security.ResourceAccess(g))
				}
			}
		}
	} else {
		// "new" token, add roles claims
		for _, g := range parsedClaims.Roles {
			res = append(res, security.ResourceAccess(g))
		}
	}

	user := &security.User{
		Issuer:  parsedClaims.Issuer,
		Subject: parsedClaims.Subject,
		Name:    parsedClaims.Username(),
		EMail:   parsedClaims.EMail,
		Groups:  res,
		Tenant:  tenant,
	}

	if err != nil {
		return nil, nil, fmt.Errorf("error extracting user: %w", err)
	}

	return user, parsedClaims, nil
}
