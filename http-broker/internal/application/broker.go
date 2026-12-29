package application

import (
	"discord-profile/http-broker/internal/ports"
	"fmt"
	"log"
)

type Broker struct {
	Auth     ports.AuthProvider
	Userdata ports.UserdataProvider
}

func NewBroker(auth ports.AuthProvider, user ports.UserdataProvider) *Broker {
	return &Broker{
		Auth:     auth,
		Userdata: user,
	}
}

func (b *Broker) CheckJWTValidity(jwt string) (ports.JWTValidationResponse, error) {
	response, err := b.Auth.CheckJWTValidity(jwt)
	if err != nil {
		return ports.JWTValidationResponse{
			Valid:   false,
			UserID:  "",
			Message: "",
		}, err
	}

	return ports.JWTValidationResponse{
		Valid:   response.Valid,
		UserID:  response.UserID,
		Message: response.Message,
	}, err
}
func (b *Broker) ValidateMagicLink(magiclink string) (ports.ValidateMagicLinkResponse, error) {
	response, err := b.Auth.ValidateMagicLink(magiclink)
	if err != nil {
		return ports.ValidateMagicLinkResponse{
			UserID:  "",
			Message: "",
			JWT:     "",
		}, err
	}

	return ports.ValidateMagicLinkResponse{
		UserID:  response.UserID,
		Message: response.Message,
		JWT:     response.JWT,
	}, nil
}
func (b *Broker) GetMyProfile(jwt string) (ports.GetProfileResponse, error) {

	jwtResponse, err := b.Auth.CheckJWTValidity(jwt)
	if err != nil {
		log.Println("While validating user token, ", err)
		return ports.GetProfileResponse{}, err
	}

	if !jwtResponse.Valid {
		log.Println("While validating user token, ", err)
		return ports.GetProfileResponse{}, fmt.Errorf("JWT is invalid")
	}

	profileResponse, err := b.Userdata.GetMyProfile(jwtResponse.UserID)
	if err != nil {
		log.Println("While validating user token, ", err)
		return ports.GetProfileResponse{}, err
	}
	if profileResponse.Error {
		return ports.GetProfileResponse{}, fmt.Errorf("Failed to get profile")
	}

	return ports.GetProfileResponse{
		Error:       false,
		UserID:      profileResponse.UserID,
		Username:    profileResponse.Username,
		DiscordNick: profileResponse.DiscordNick,
		Location:    profileResponse.Location,
		AboutMe:     profileResponse.AboutMe,
		UpdatedAt:   profileResponse.UpdatedAt,
	}, nil
}
