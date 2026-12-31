package application

import (
	"discord-profile/rpc-broker/internal/ports"
	"log"
)

type Broker struct {
	Auth     ports.AuthGateway
	Userdata ports.UserdataGateway
}

func NewBroker(auth ports.AuthGateway, userdata ports.UserdataGateway) *Broker {
	return &Broker{
		Auth:     auth,
		Userdata: userdata,
	}
}

func (b *Broker) Login(username, id, token, nickname, avatarURL string) (ports.LoginResult, error) {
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
		return ports.LoginResult{}, err
	}

	if !loginResponse.Success || loginResponse.Error {
		log.Println("login failed")
		return ports.LoginResult{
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
		return ports.LoginResult{}, err
	}

	// Sync the user's avatar
	avatarResponse, err := b.Userdata.SyncAvatar(id, avatarURL)

	if err != nil {
		// TODO: extend this result with an avatar status field
		return ports.LoginResult{}, err
	}

	result := ports.LoginResult{
		Success:        loginResponse.Success,
		Error:          loginResponse.Error,
		URL:            loginResponse.URL,
		Message:        loginResponse.Message,
		ProfileExists:  profileResponse.ProfileExists,
		ProfileCreated: profileResponse.Created,
		AvatarUpdated:  avatarResponse.Updated,
	}

	return result, nil
}

func (b *Broker) Signup(username, id, token, nickname string) (ports.SignupResult, error) {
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
		return ports.SignupResult{}, err
	}
	// Handle profile existence check
	createProfilePayload := ports.NewProfileRequest{
		Username: username,
		ID:       id,
		Nickname: nickname,
	}

	profileResponse, err := b.Userdata.SyncProfile(createProfilePayload)
	if err != nil {
		return ports.SignupResult{}, err
	}

	result := ports.SignupResult{
		AlreadyExists:  signupResponse.AlreadyExists,
		Message:        signupResponse.Message,
		ProfileExists:  profileResponse.ProfileExists,
		ProfileCreated: profileResponse.Created,
	}

	return result, nil
}
