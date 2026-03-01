package guardian

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type IGuardianTokenService interface {
	GenerateTokens(sub string) (*Tokens, error)
	VerifyToken(token string, tokenType TokenType) (*jwt.Token, error)
}

type GuardianTokenService struct {
	// jwt

	JWT_ACCESS_SECRET  *string
	JWT_REFRESH_SECRET *string
	JWT_ACCESS_EXPIRY  *float32 // in seconds
	JWT_REFRESH_EXPIRY *float32 // in seconds
	JWT_AUDIENCE       *string
	JWT_ISSUER         *string
}

func NewGuardianTokenService(g *GuardianTokenService) IGuardianTokenService {
	return g
}

type TokenType string

const (
	AccessTokenType  TokenType = "access"
	RefreshTokenType TokenType = "refresh"
)

type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (g *GuardianTokenService) GenerateTokens(sub string) (*Tokens, error) {
	claims := jwt.MapClaims{"sub": sub, "iat": time.Now().Unix()}

	if g.JWT_AUDIENCE != nil {
		claims["aud"] = *g.JWT_AUDIENCE
	}

	if g.JWT_ISSUER != nil {
		claims["iss"] = *g.JWT_ISSUER
	}

	claims["exp"] = time.Now().Add(time.Duration(*g.JWT_ACCESS_EXPIRY) * time.Minute).Unix()
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	claims["exp"] = time.Now().Add(time.Duration(*g.JWT_REFRESH_EXPIRY) * time.Minute).Unix()
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedAccessToken, _ := accessToken.SignedString([]byte(*g.JWT_ACCESS_SECRET))
	signedRefreshToken, _ := refreshToken.SignedString([]byte(*g.JWT_REFRESH_SECRET))

	return &Tokens{
		AccessToken:  signedAccessToken,
		RefreshToken: signedRefreshToken,
	}, nil
}

func (g *GuardianTokenService) VerifyToken(tokenString string, tokenType TokenType) (*jwt.Token, error) {
	var secret string

	switch tokenType {
	case AccessTokenType:
		secret = *g.JWT_ACCESS_SECRET
	case RefreshTokenType:
		secret = *g.JWT_REFRESH_SECRET
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		// Don't forget to validate the alg is what you expect:
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		// hmacSampleSecret is a []byte containing your secret, e.g. []byte("my_secret_key")
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	return token, nil
}
