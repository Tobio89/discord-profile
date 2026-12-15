package main

import (
	"log"

	rpccontracts "discord-profile/lib/rpc-contracts"
	"discord-profile/rpc-broker/cmd/api/auth"
	"discord-profile/rpc-broker/cmd/api/userdata"
)

// const authServiceAddress = "auth-service:5001"
// const userdataServiceAddress = "userdata-service:5005"

type RPCServer struct {
	Auth     auth.AuthGateway
	Userdata userdata.UserdataGateway
}

type RPCPayload = rpccontracts.Payload

type RPCLoginPayload = rpccontracts.LoginPayload
type RPCLoginResponse = rpccontracts.LoginResponse
type RPCLoginAndProfileResponse = rpccontracts.LoginAndProfileCreationResponse

type RPCSignupPayload = rpccontracts.SignupPayload
type RPCSignupResponse = rpccontracts.SignupResponse
type RPCSignupAndProfileResponse = rpccontracts.SignupAndProfileCreationResponse

type RPCTokenCheckPayload = rpccontracts.TokenCheckPayload
type RPCTokenCheckResponse = rpccontracts.TokenCheckResponse

type RPCCreateProfilePayload = rpccontracts.CreateProfilePayload
type RPCCreateProfileResponse = rpccontracts.CreateProfileResponse

func NewRPCServer(authGateway auth.AuthGateway, userdataGateway userdata.UserdataGateway) *RPCServer {
	return &RPCServer{
		Auth:     authGateway,
		Userdata: userdataGateway,
	}
}

func (r *RPCServer) RequestLogin(payload RPCLoginPayload, resp *RPCLoginAndProfileResponse) error {
	log.Println("broker: received login request for user:", payload.Username)

	// Handle login action
	// loginResponse, err := RPCRequestLogin(payload)
	loginRequest := auth.LoginRequest{
		Username: payload.Username,
		ID:       payload.ID,
		Token:    payload.Token,
		Nickname: payload.Nickname,
	}

	loginResponse, err := r.Auth.Login(loginRequest)
	if err != nil {
		log.Println("error while requesting login:", err)
	}

	// Handle profile existence check
	createProfilePayload := userdata.NewProfileRequest{
		Username: payload.Username,
		ID:       payload.ID,
		Nickname: payload.Nickname,
	}

	profileResponse, err := r.Userdata.NewProfile(createProfilePayload)

	result := RPCLoginAndProfileResponse{
		Success:        loginResponse.Success,
		Error:          loginResponse.Error,
		URL:            loginResponse.URL,
		Message:        loginResponse.Message,
		ProfileExists:  profileResponse.ProfileExists,
		ProfileCreated: profileResponse.Created,
	}

	*resp = result

	return nil
}

func (r *RPCServer) RequestSignup(payload RPCSignupPayload, resp *RPCSignupAndProfileResponse) error {
	log.Println("broker: received signup request for user: ", payload.Username)

	// Handle signup action
	signupResponse, err := r.Auth.Signup(auth.SignupRequest{
		Username: payload.Username,
		ID:       payload.ID,
		Token:    payload.Token,
		Nickname: payload.Nickname,
	})
	if err != nil {
		log.Println("error while requesting signup: ", err)
		return err
	}
	// Handle profile existence check
	createProfilePayload := userdata.NewProfileRequest{
		Username: payload.Username,
		ID:       payload.ID,
		Nickname: payload.Nickname,
	}

	profileResponse, err := r.Userdata.NewProfile(createProfilePayload)

	result := RPCSignupAndProfileResponse{
		AlreadyExists:  signupResponse.AlreadyExists,
		Message:        signupResponse.Message,
		ProfileExists:  profileResponse.ProfileExists,
		ProfileCreated: profileResponse.Created,
	}

	*resp = result

	return nil

}
