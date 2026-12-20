package application

import (
	"discord-profile/http-broker/internal/ports"
	"fmt"
	"log"
	"time"
)

// Tells us what the app can actually do
type BrokerService interface {
	CheckJWTValidity(string) (JWTValidationResponse, error)
	ValidateMagicLink(string) (ValidateMagicLinkResponse, error)
	GetMyProfile(string) (GetProfileResponse, error)
}

type Broker struct {
	Auth     ports.AuthProvider
	Userdata ports.UserdataProvider
}

type JWTValidationResponse struct {
	Valid   bool
	UserID  string
	Message string
}

type ValidateMagicLinkResponse struct {
	UserID  string
	Message string
	JWT     string
}

type GetProfileResponse struct {
	Error       bool
	UserID      string
	Username    string
	DiscordNick string
	Location    string
	AboutMe     string
	UpdatedAt   time.Time
}

func NewBroker(auth ports.AuthProvider, user ports.UserdataProvider) *Broker {
	return &Broker{
		Auth:     auth,
		Userdata: user,
	}
}

func (b *Broker) CheckJWTValidity(jwt string) (JWTValidationResponse, error) {
	response, err := b.Auth.CheckJWTValidity(jwt)
	if err != nil {
		return JWTValidationResponse{
			Valid:   false,
			UserID:  "",
			Message: "",
		}, err
	}

	return JWTValidationResponse{
		Valid:   response.Valid,
		UserID:  response.UserID,
		Message: response.Message,
	}, err
}
func (b *Broker) ValidateMagicLink(magiclink string) (ValidateMagicLinkResponse, error) {
	response, err := b.Auth.ValidateMagicLink(magiclink)
	if err != nil {
		return ValidateMagicLinkResponse{
			UserID:  "",
			Message: "",
			JWT:     "",
		}, err
	}

	return ValidateMagicLinkResponse{
		UserID:  response.UserID,
		Message: response.Message,
		JWT:     response.JWT,
	}, nil
}
func (b *Broker) GetMyProfile(jwt string) (GetProfileResponse, error) {

	jwtResponse, err := b.Auth.CheckJWTValidity(jwt)
	if err != nil {
		log.Println("While validating user token, ", err)
		return GetProfileResponse{}, err
	}

	if !jwtResponse.Valid {
		log.Println("While validating user token, ", err)
		return GetProfileResponse{}, fmt.Errorf("JWT is invalid")
	}

	profileResponse, err := b.Userdata.GetMyProfile(jwtResponse.UserID)
	if err != nil {
		log.Println("While validating user token, ", err)
		return GetProfileResponse{}, err
	}
	if profileResponse.Error {
		return GetProfileResponse{}, fmt.Errorf("Failed to get profile")
	}

	return GetProfileResponse{
		Error:       false,
		UserID:      profileResponse.UserID,
		Username:    profileResponse.Username,
		DiscordNick: profileResponse.DiscordNick,
		Location:    profileResponse.Location,
		AboutMe:     profileResponse.AboutMe,
		UpdatedAt:   profileResponse.UpdatedAt,
	}, nil
}
