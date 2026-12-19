package magiclink

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"discord-profile/auth-service/internal/ports"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

const TokenSize = 32

type MagicLink struct {
	TokenPepper string
}

func NewMagicLink(pepper string) *MagicLink {
	return &MagicLink{
		TokenPepper: pepper,
	}
}

func (ml *MagicLink) IssueToken() (ports.IssuedToken, error) {
	tokenBytes := make([]byte, TokenSize)
	if _, err := rand.Read(tokenBytes); err != nil {
		return ports.IssuedToken{}, fmt.Errorf("generate token: %w", err)
	}

	rawToken := base64.RawURLEncoding.EncodeToString(tokenBytes)
	tokenHash := ml.HashTokenBytes(tokenBytes)

	return ports.IssuedToken{
		RawToken:  rawToken,
		TokenHash: tokenHash,
	}, nil
}

func (ml *MagicLink) HashTokenBytes(tokenBytes []byte) string {
	mac := hmac.New(sha256.New, []byte(ml.TokenPepper))
	mac.Write(tokenBytes)
	return hex.EncodeToString(mac.Sum(nil))
}

func (ml *MagicLink) DecodeToken(rawToken string) ([]byte, error) {
	if rawToken == "" {
		return nil, fmt.Errorf("missing token")
	}

	tokenBytes, err := base64.RawURLEncoding.DecodeString(rawToken)
	if err != nil {
		return nil, fmt.Errorf("invalid token encoding")
	}

	if len(tokenBytes) != TokenSize {
		return nil, fmt.Errorf("invalid token size")
	}

	return tokenBytes, nil
}
