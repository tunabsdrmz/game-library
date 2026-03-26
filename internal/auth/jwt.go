package auth

import (
	"fmt"
	"game-library/internal/config"
	"slices"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	tokenIssuer = "game-library"
	tokenAud    = "users"

	TokenKindAccess  = "access"
	TokenKindRefresh = "refresh"
)

var tokenAudience = jwt.ClaimStrings{tokenAud}

// JwtAuthenticator is the signed payload for both access and refresh tokens.
// Refresh tokens use TokenKindRefresh and omit Role (see refreshClaims).
type JwtAuthenticator struct {
	TokenKind string `json:"token_kind"`
	UserID    string `json:"user_id"`
	Role      string `json:"role,omitempty"`
	jwt.RegisteredClaims
}

func (a *JwtAuthenticator) GenerateToken(claims JwtAuthenticator) (string, error) {
	return signClaims(claims)
}

func signClaims(claims JwtAuthenticator) (string, error) {
	if config.App.JwtSecret == "" {
		return "", fmt.Errorf("jwt secret is not configured")
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims)
	return token.SignedString([]byte(config.App.JwtSecret))
}

func accessClaims(userID, role string) JwtAuthenticator {
	now := time.Now()
	return JwtAuthenticator{
		TokenKind: TokenKindAccess,
		UserID:    userID,
		Role:      role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    tokenIssuer,
			Subject:   userID,
			Audience:  tokenAudience,
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
}

func refreshClaims(userID string) JwtAuthenticator {
	now := time.Now()
	return JwtAuthenticator{
		TokenKind: TokenKindRefresh,
		UserID:    userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    tokenIssuer,
			Subject:   userID,
			Audience:  tokenAudience,
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
}

// IssueTokenPair builds access (short) and refresh (long) JWTs. Call this from handlers after you know userID and role.
func IssueTokenPair(userID, role string) (accessToken, refreshToken string, err error) {
	accessToken, err = signClaims(accessClaims(userID, role))
	if err != nil {
		return "", "", err
	}
	refreshToken, err = signClaims(refreshClaims(userID))
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

func parseToken(tokenString string) (*JwtAuthenticator, error) {
	if config.App.JwtSecret == "" {
		return nil, fmt.Errorf("jwt secret is not configured")
	}
	claims := &JwtAuthenticator{}
	t, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(config.App.JwtSecret), nil
	})
	if err != nil {
		return nil, err
	}
	if !t.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}

func validateIssuerAndAudience(c *JwtAuthenticator) error {
	if c.Issuer != tokenIssuer {
		return fmt.Errorf("invalid issuer")
	}
	if !slices.Contains([]string(c.Audience), tokenAud) {
		return fmt.Errorf("invalid audience")
	}
	return nil
}

// ValidateAccessToken parses and checks that the token is an access token.
func ValidateAccessToken(tokenString string) (*JwtAuthenticator, error) {
	c, err := parseToken(tokenString)
	if err != nil {
		return nil, err
	}
	if err := validateIssuerAndAudience(c); err != nil {
		return nil, err
	}
	if c.TokenKind != TokenKindAccess {
		return nil, fmt.Errorf("not an access token")
	}
	if c.UserID == "" {
		return nil, fmt.Errorf("missing user id")
	}
	return c, nil
}

// ValidateRefreshToken parses and checks that the token is a refresh token.
func ValidateRefreshToken(tokenString string) (*JwtAuthenticator, error) {
	c, err := parseToken(tokenString)
	if err != nil {
		return nil, err
	}
	if err := validateIssuerAndAudience(c); err != nil {
		return nil, err
	}
	if c.TokenKind != TokenKindRefresh {
		return nil, fmt.Errorf("not a refresh token")
	}
	if c.UserID == "" {
		return nil, fmt.Errorf("missing user id")
	}
	return c, nil
}
