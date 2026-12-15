package auth

import (
	"discord-profile/auth-service/data"
	"discord-profile/auth-service/magiclink"
	"fmt"
	"log"
	"time"

	"github.com/golang-jwt/jwt"
)

type AuthProvider interface {
	DoLogin(payload LoginPayload) (LoginResponse, error)
	DoSignup(payload SignupPayload) (SignupResponse, error)
	DoLoginTokenCheck(payload TokenCheckPayload) (TokenCheckResponse, error)
	DoJWTValidation(payload JWTValidationPayload) (JWTValidationResponse, error)
}

type Auth struct {
	Repo        data.Repository
	TokenPepper string
	JWTKey      string
}

func NewAuthService(repo data.Repository, pepper string, jwtKey string) *Auth {
	return &Auth{
		Repo:        repo,
		TokenPepper: pepper,
		JWTKey:      jwtKey,
	}
}

type LoginPayload struct {
	Username string
	ID       string
	Token    string
	Nickname string
}

type LoginResponse struct {
	Success bool
	Error   bool
	URL     string
	Message string
}

type SignupPayload struct {
	Username string
	ID       string
	Token    string
	Nickname string
}

type SignupResponse struct {
	AlreadyExists bool
	Message       string
}

type TokenCheckPayload struct {
	Token string
}

type TokenCheckResponse struct {
	UserID  string
	Message string
	JWT     string
}

type JWTValidationPayload struct {
	Token string
}

type JWTValidationResponse struct {
	Valid   bool
	UserID  string
	Message string
}

func (auth *Auth) DoLogin(payload LoginPayload) (LoginResponse, error) {
	log.Println("auth: received login request for user: ", payload.Username)

	// Check if user already exists in the database
	dbUser, err := auth.Repo.GetUserByDiscordID(payload.ID)

	// Error performing database lookup
	if err != nil {
		log.Println("Error checking for existing user: ", err)
		result := LoginResponse{
			Error:   true,
			Success: false,
			Message: "error checking for existing user",
			URL:     "",
		}
		return result, err
	}

	// User is not in the database, so we can't log them in
	if dbUser == nil {
		result := LoginResponse{
			Error:   false,
			Success: false,
			Message: "user does not exist",
			URL:     "",
		}
		return result, nil
	}

	// Prepare token for magic link
	token, err := magiclink.IssueToken(auth.TokenPepper)
	if err != nil {
		log.Println("Error issuing token: ", err)
		result := LoginResponse{
			Error:   true,
			Success: false,
			Message: "error issuing token",
			URL:     "",
		}
		return result, err
	}

	expiry := time.Now().Add(15 * time.Minute)

	// Insert magic link into database, replacing any existing magic links for this user
	_, err = auth.Repo.ReplaceMagicLinkForUser(data.MagicLink{
		DiscordUserID: payload.ID,
		TokenHash:     token.TokenHash,
		ExpiresAt:     expiry,
	})

	if err != nil {
		log.Println("Error inserting magic link: ", err)
		result := LoginResponse{
			Error:   true,
			Success: false,
			Message: "error inserting magic link",
			URL:     "",
		}
		return result, err
	}

	result := LoginResponse{
		Error:   false,
		Success: true,
		Message: "login successful",
		URL:     "http://localhost:5173/auth/callback" + "?token=" + token.RawToken,
	}

	return result, nil

}

func (auth *Auth) DoSignup(payload SignupPayload) (SignupResponse, error) {
	log.Println("auth: received signup request for user: ", payload.Username)

	// Check if user already exists in the database
	dbUser, err := auth.Repo.GetUserByDiscordID(payload.ID)

	if err != nil {
		log.Println("Error checking for existing user: ", err)
		return SignupResponse{}, err
	}

	// If user already exists, return response indicating that
	if dbUser != nil {
		log.Println("User already exists with discord ID: ", payload.ID)
		result := SignupResponse{
			AlreadyExists: true,
			Message:       "User already exists",
		}
		return result, nil
	}

	userID, err := auth.Repo.InsertDiscordUser(data.DiscordUser{
		DiscordUserID: payload.ID,
	})

	if err != nil {
		log.Println("Error inserting new user: ", err)
		result := SignupResponse{
			AlreadyExists: false,
			Message:       "Error inserting new user",
		}
		return result, err
	}

	log.Println("Successfully inserted new user with ID: ", userID)
	result := SignupResponse{
		AlreadyExists: false,
		Message:       "User created successfully",
	}
	return result, nil

}

func (auth *Auth) DoLoginTokenCheck(payload TokenCheckPayload) (TokenCheckResponse, error) {

	decodedTokenBytes, err := magiclink.DecodeToken(payload.Token)
	if err != nil {
		log.Println("Error decoding token: ", err)
		result := TokenCheckResponse{
			Message: "invalid token",
		}
		return result, err
	}

	hashedToken := magiclink.HashTokenBytes(decodedTokenBytes, auth.TokenPepper)
	log.Println("auth: received token check request for token: ", payload.Token)

	userID, err := auth.Repo.ConsumeMagicLink(hashedToken)

	if err != nil {
		log.Println("Error consuming magic link: ", err)
		result := TokenCheckResponse{
			Message: "error consuming magic link",
		}
		return result, err
	}

	if userID == "" {
		log.Println("Invalid or expired token: ", payload.Token)
		result := TokenCheckResponse{
			Message: "invalid or expired token",
		}
		return result, err
	}

	jwt, err := auth.issueJWTForUser(userID)
	if err != nil {
		log.Println("Error issuing JWT: ", err)
		result := TokenCheckResponse{
			Message: "error issuing JWT",
		}
		return result, err
	}

	log.Println("Successfully consumed magic link for user ID: ", userID)
	result := TokenCheckResponse{
		UserID:  userID,
		JWT:     jwt,
		Message: "valid token",
	}
	return result, err
}

func (auth *Auth) DoJWTValidation(payload JWTValidationPayload) (JWTValidationResponse, error) {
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
		result := JWTValidationResponse{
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

			result := JWTValidationResponse{
				UserID:  "",
				Message: "invalid token claims",
				Valid:   false,
			}
			return result, fmt.Errorf("token is invalid")
		}

		iss, ok := claims["iss"].(string)
		if !ok || iss != "auth-service" {
			log.Println("JWT does not contain valid 'iss' claim")
			result := JWTValidationResponse{

				UserID:  "",
				Message: "invalid token claims",
				Valid:   false,
			}
			return result, fmt.Errorf("token is invalid")
		}

		expiryUnix, ok := claims["exp"].(float64)
		if !ok {
			log.Println("JWT does not contain valid 'exp' claim")
			result := JWTValidationResponse{
				UserID:  "",
				Message: "invalid token claims",
				Valid:   false,
			}
			return result, fmt.Errorf("token is invalid")
		}

		expiryTime := time.Unix(int64(expiryUnix), 0)
		if time.Now().After(expiryTime) {
			log.Println("JWT token has expired")
			result := JWTValidationResponse{
				UserID:  "",
				Message: "token expired",
				Valid:   false,
			}
			return result, fmt.Errorf("token expired")
		}

		log.Println("Valid JWT token for user ID: ", userID)
		result := JWTValidationResponse{
			UserID:  userID,
			Message: "token valid",
			Valid:   true,
		}
		return result, nil
	} else {
		log.Println("Invalid JWT token")
		result := JWTValidationResponse{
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
