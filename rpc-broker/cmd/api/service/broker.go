package broker

import (
	"discord-profile/rpc-broker/cmd/api/auth"
	"discord-profile/rpc-broker/cmd/api/userdata"
	"log"
)

type BrokerService interface {
	Login(username, id, token, nickname string) (LoginResult, error)
	Signup(username, id, token, nickname string) (SignupResult, error)
}

type Broker struct {
	Auth     auth.AuthGateway
	Userdata userdata.UserdataGateway
}

type LoginResult struct {
	Success        bool
	Error          bool
	URL            string
	Message        string
	ProfileExists  bool
	ProfileCreated bool
}

type SignupResult struct {
	AlreadyExists  bool
	Message        string
	ProfileExists  bool
	ProfileCreated bool
}

func NewBroker(auth auth.AuthGateway, userdata userdata.UserdataGateway) *Broker {
	return &Broker{
		Auth:     auth,
		Userdata: userdata,
	}
}

func (b *Broker) Login(username, id, token, nickname string) (LoginResult, error) {
	log.Println("broker: received login request for user:", username)

	loginRequest := auth.LoginRequest{
		Username: username,
		ID:       id,
		Token:    token,
		Nickname: nickname,
	}

	loginResponse, err := b.Auth.Login(loginRequest)
	if err != nil {
		log.Println("error while requesting login:", err)
		return LoginResult{}, err
	}

	// Handle profile existence check
	createProfilePayload := userdata.NewProfileRequest{
		Username: username,
		ID:       id,
		Nickname: nickname,
	}

	profileResponse, err := b.Userdata.NewProfile(createProfilePayload)

	if err != nil {
		return LoginResult{}, err
	}

	result := LoginResult{
		Success:        loginResponse.Success,
		Error:          loginResponse.Error,
		URL:            loginResponse.URL,
		Message:        loginResponse.Message,
		ProfileExists:  profileResponse.ProfileExists,
		ProfileCreated: profileResponse.Created,
	}

	return result, nil
}

func (b *Broker) Signup(username, id, token, nickname string) (SignupResult, error) {
	log.Println("broker: received signup request for user: ", username)

	// Handle signup action
	signupResponse, err := b.Auth.Signup(auth.SignupRequest{
		Username: username,
		ID:       id,
		Token:    token,
		Nickname: nickname,
	})
	if err != nil {
		log.Println("error while requesting signup: ", err)
		return SignupResult{}, err
	}
	// Handle profile existence check
	createProfilePayload := userdata.NewProfileRequest{
		Username: username,
		ID:       id,
		Nickname: nickname,
	}

	profileResponse, err := b.Userdata.NewProfile(createProfilePayload)
	if err != nil {
		return SignupResult{}, err
	}

	result := SignupResult{
		AlreadyExists:  signupResponse.AlreadyExists,
		Message:        signupResponse.Message,
		ProfileExists:  profileResponse.ProfileExists,
		ProfileCreated: profileResponse.Created,
	}

	return result, nil
}
