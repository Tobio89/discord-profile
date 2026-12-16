package broker

import (
	"discord-profile/rpc-broker/internal/ports"
	"log"
)

type BrokerService interface {
	Login(username, id, token, nickname string) (LoginResult, error)
	Signup(username, id, token, nickname string) (SignupResult, error)
}

type Broker struct {
	Auth     ports.AuthGateway
	Userdata ports.UserdataGateway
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

func NewBroker(auth ports.AuthGateway, userdata ports.UserdataGateway) *Broker {
	return &Broker{
		Auth:     auth,
		Userdata: userdata,
	}
}

func (b *Broker) Login(username, id, token, nickname string) (LoginResult, error) {
	log.Println("broker: received login request for user:", username)

	loginRequest := ports.LoginRequest{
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

	if !loginResponse.Success || loginResponse.Error {
		log.Println("login failed")
		return LoginResult{
			Success: loginResponse.Success,
			Error:   loginResponse.Error,
			URL:     loginResponse.URL,
			Message: loginResponse.Message,
		}, nil
	}

	// Handle profile existence check
	createProfilePayload := ports.NewProfileRequest{
		Username: username,
		ID:       id,
		Nickname: nickname,
	}

	profileResponse, err := b.Userdata.SyncProfile(createProfilePayload)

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
	signupResponse, err := b.Auth.Signup(ports.SignupRequest{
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
	createProfilePayload := ports.NewProfileRequest{
		Username: username,
		ID:       id,
		Nickname: nickname,
	}

	profileResponse, err := b.Userdata.SyncProfile(createProfilePayload)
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
