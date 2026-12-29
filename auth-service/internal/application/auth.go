package application

import (
	"discord-profile/auth-service/internal/ports"
	"fmt"
	"log"
	"time"

	"github.com/golang-jwt/jwt"
)

type Auth struct {
	Repo      ports.Repository
	MagicLink ports.MagicLinkProducer
	JWTKey    string
}

func NewAuthService(repo ports.Repository, link ports.MagicLinkProducer, jwtKey string) *Auth {
	return &Auth{
		Repo:      repo,
		MagicLink: link,
		JWTKey:    jwtKey,
	}
}

func (auth *Auth) DoLogin(payload ports.LoginPayload) (ports.LoginResponse, error) {
	log.Println("auth: received login request for user: ", payload.Username)

	// Check if user already exists in the database
	dbUser, err := auth.Repo.GetUserByDiscordID(payload.ID)

	// Error performing database lookup
	if err != nil {
		log.Println("Error checking for existing user: ", err)
		result := ports.LoginResponse{
			Error:   true,
			Success: false,
			Message: "error checking for existing user",
			URL:     "",
		}
		return result, err
	}

	// User is not in the database, so we can't log them in
	if dbUser == nil {
		result := ports.LoginResponse{
			Error:   false,
			Success: false,
			Message: "user does not exist",
			URL:     "",
		}
		return result, nil
	}

	// Prepare token for magic link
	token, err := auth.MagicLink.IssueToken()
	if err != nil {
		log.Println("Error issuing token: ", err)
		result := ports.LoginResponse{
			Error:   true,
			Success: false,
			Message: "error issuing token",
			URL:     "",
		}
		return result, err
	}

	expiry := time.Now().Add(15 * time.Minute)

	// Insert magic link into database, replacing any existing magic links for this user
	_, err = auth.Repo.ReplaceMagicLinkForUser(ports.MagicLink{
		DiscordUserID: payload.ID,
		TokenHash:     token.TokenHash,
		ExpiresAt:     expiry,
	})

	if err != nil {
		log.Println("Error inserting magic link: ", err)
		result := ports.LoginResponse{
			Error:   true,
			Success: false,
			Message: "error inserting magic link",
			URL:     "",
		}
		return result, err
	}

	result := ports.LoginResponse{
		Error:   false,
		Success: true,
		Message: "login successful",
		URL:     "http://localhost:5173/auth/callback" + "?token=" + token.RawToken,
	}

	return result, nil

}

func (auth *Auth) DoSignup(payload ports.SignupPayload) (ports.SignupResponse, error) {
	log.Println("auth: received signup request for user: ", payload.Username)

	// Check if user already exists in the database
	dbUser, err := auth.Repo.GetUserByDiscordID(payload.ID)

	if err != nil {
		log.Println("Error checking for existing user: ", err)
		return ports.SignupResponse{}, err
	}

	// If user already exists, return response indicating that
	if dbUser != nil {
		log.Println("User already exists with discord ID: ", payload.ID)
		result := ports.SignupResponse{
			AlreadyExists: true,
			Message:       "User already exists",
		}
		return result, nil
	}

	userID, err := auth.Repo.InsertDiscordUser(ports.DiscordUser{
		DiscordUserID: payload.ID,
	})

	if err != nil {
		log.Println("Error inserting new user: ", err)
		result := ports.SignupResponse{
			AlreadyExists: false,
			Message:       "Error inserting new user",
		}
		return result, err
	}

	log.Println("Successfully inserted new user with ID: ", userID)
	result := ports.SignupResponse{
		AlreadyExists: false,
		Message:       "User created successfully",
	}
	return result, nil

}

func (auth *Auth) DoLoginTokenCheck(payload ports.TokenCheckPayload) (ports.TokenCheckResponse, error) {

	decodedTokenBytes, err := auth.MagicLink.DecodeToken(payload.Token)
	if err != nil {
		log.Println("Error decoding token: ", err)
		result := ports.TokenCheckResponse{
			Message: "invalid token",
		}
		return result, err
	}

	hashedToken := auth.MagicLink.HashTokenBytes(decodedTokenBytes)
	log.Println("auth: received token check request for token: ", payload.Token)

	userID, err := auth.Repo.ConsumeMagicLink(hashedToken)

	if err != nil {
		log.Println("Error consuming magic link: ", err)
		result := ports.TokenCheckResponse{
			Message: "error consuming magic link",
		}
		return result, err
	}

	if userID == "" {
		log.Println("Invalid or expired token: ", payload.Token)
		result := ports.TokenCheckResponse{
			Message: "invalid or expired token",
		}
		return result, err
	}

	jwt, err := auth.issueJWTForUser(userID)
	if err != nil {
		log.Println("Error issuing JWT: ", err)
		result := ports.TokenCheckResponse{
			Message: "error issuing JWT",
		}
		return result, err
	}

	log.Println("Successfully consumed magic link for user ID: ", userID)
	result := ports.TokenCheckResponse{
		UserID:  userID,
		JWT:     jwt,
		Message: "valid token",
	}
	return result, err
}

func (auth *Auth) DoJWTValidation(payload ports.JWTValidationPayload) (ports.JWTValidationResponse, error) {
	key := []byte(auth.JWTKey)

	token, err := jwt.Parse(payload.Token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}

		if token.Method != jwt.SigningMethodHS256 {
			return nil, jwt.ErrSignatureInvalid
		}
		return key, nil
	})

	if err != nil {
		log.Println("Error parsing JWT: ", err)
		result := ports.JWTValidationResponse{
			UserID:  "",
			Message: "invalid token",
			Valid:   false,
		}
		return result, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userID, ok := claims["sub"].(string)
		if !ok {
			log.Println("JWT does not contain valid 'sub' claim")

			result := ports.JWTValidationResponse{
				UserID:  "",
				Message: "invalid token claims",
				Valid:   false,
			}
			return result, fmt.Errorf("token is invalid")
		}

		iss, ok := claims["iss"].(string)
		if !ok || iss != "auth-service" {
			log.Println("JWT does not contain valid 'iss' claim")
			result := ports.JWTValidationResponse{

				UserID:  "",
				Message: "invalid token claims",
				Valid:   false,
			}
			return result, fmt.Errorf("token is invalid")
		}

		expiryUnix, ok := claims["exp"].(float64)
		if !ok {
			log.Println("JWT does not contain valid 'exp' claim")
			result := ports.JWTValidationResponse{
				UserID:  "",
				Message: "invalid token claims",
				Valid:   false,
			}
			return result, fmt.Errorf("token is invalid")
		}

		expiryTime := time.Unix(int64(expiryUnix), 0)
		if time.Now().After(expiryTime) {
			log.Println("JWT token has expired")
			result := ports.JWTValidationResponse{
				UserID:  "",
				Message: "token expired",
				Valid:   false,
			}
			return result, fmt.Errorf("token expired")
		}

		log.Println("Valid JWT token for user ID: ", userID)
		result := ports.JWTValidationResponse{
			UserID:  userID,
			Message: "token valid",
			Valid:   true,
		}
		return result, nil
	} else {
		log.Println("Invalid JWT token")
		result := ports.JWTValidationResponse{
			UserID:  "",
			Message: "invalid token",
			Valid:   false,
		}
		return result, fmt.Errorf("token is invalid")
	}
}

func (auth *Auth) issueJWTForUser(userID string) (string, error) {

	key := []byte(auth.JWTKey)
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
		"iss": "auth-service",
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return t.SignedString(key)

}
