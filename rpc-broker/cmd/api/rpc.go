package main

import (
	"log"
	"net/rpc"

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

// deprecated
func MakeRPCCall(username string) (result string) {
	client, err := rpc.Dial("tcp", "auth-service:5001")
	if err != nil {
		log.Println("while creating RPC client: ", err)
		return
	}

	rpcPayload := RPCPayload{
		User: username,
	}

	// the response from the RPC call

	err = client.Call("RPCServer.GetLoginURL", rpcPayload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return
	}

	log.Println("response from RPC: ", result)

	return result

}

func DialRPCServer(rpcAddress string) (*rpc.Client, error) {
	client, err := rpc.Dial("tcp", rpcAddress)
	if err != nil {
		return nil, err
	}

	return client, nil

}

func NewRPCServer(authGateway auth.AuthGateway, userdataGateway userdata.UserdataGateway) *RPCServer {
	return &RPCServer{
		Auth:     authGateway,
		Userdata: userdataGateway,
	}
}

// Auth Service RPC Endpoints
func (r *RPCServer) LogInfo(payload RPCPayload, resp *string) error {

	log.Println("broker: received request from: ", payload.User)

	response := MakeRPCCall(payload.User)

	*resp = response

	return nil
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

// Auth Service Handlers
func RPCRequestLogin(loginReq RPCLoginPayload) (result RPCLoginResponse, err error) {
	client, err := DialRPCServer(authServiceAddress)
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return RPCLoginResponse{}, err
	}

	payload := RPCLoginPayload{
		Username: loginReq.Username,
		ID:       loginReq.ID,
		Token:    loginReq.Token,
	}

	err = client.Call("RPCServer.RequestLogin", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return RPCLoginResponse{
			Success: false,
			Message: "unable to login",
			URL:     "",
		}, err
	}

	log.Println("response from RPC: ", result)

	return result, nil
}

func RPCRequestSignup(signupReq RPCSignupPayload) (result RPCSignupResponse, err error) {
	client, err := DialRPCServer(authServiceAddress)
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return RPCSignupResponse{}, err
	}

	payload := RPCSignupPayload{
		Username: signupReq.Username,
		ID:       signupReq.ID,
		Token:    signupReq.Token,
	}

	err = client.Call("RPCServer.RequestSignup", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return RPCSignupResponse{}, err
	}

	log.Println("response from RPC: ", result)

	return result, nil
}

func RPCRequestTokenValidation(rawToken string) (result string, err error) {
	client, err := DialRPCServer(authServiceAddress)
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return "", err
	}

	payload := RPCTokenCheckPayload{
		Token: rawToken,
	}

	response := RPCTokenCheckResponse{}

	err = client.Call("RPCServer.RequestSignup", payload, &response)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return "", err
	}

	log.Println("response from RPC: ", result)

	return result, nil
}

// Userdata Service Handlers
func RPCRequestNewProfile(loginReq RPCCreateProfilePayload) (result RPCCreateProfileResponse, err error) {
	client, err := DialRPCServer(userdataServiceAddress)
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return RPCCreateProfileResponse{}, err
	}

	payload := RPCLoginPayload{
		Username: loginReq.Username,
		ID:       loginReq.ID,
		Nickname: loginReq.Nickname,
	}

	err = client.Call("RPCServer.CreateProfile", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return RPCCreateProfileResponse{
			ProfileExists: false,
			Created:       false,
		}, err
	}

	log.Println("response from RPC: ", result)

	return result, nil
}
