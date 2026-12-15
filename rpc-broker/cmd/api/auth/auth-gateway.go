package auth

import (
	rpccontracts "discord-profile/lib/rpc-contracts"
	"discord-profile/rpc-broker/cmd/api/adaptor"
	"log"
)

type AuthGateway interface {
	Login(request LoginRequest) (LoginResponse, error)
	Signup(request SignupRequest) (SignupResponse, error)
	ValidateToken(request ValidateRequest) (ValidateResponse, error)
}

type Auth struct {
	Adaptor adaptor.RPCAdaptor
}

type LoginRequest struct {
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

type SignupRequest struct {
	Username string
	ID       string
	Token    string
	Nickname string
}

type SignupResponse struct {
	AlreadyExists bool
	Message       string
}

type ValidateRequest struct {
	rawToken string
}

type ValidateResponse struct {
	Valid   bool
	UserID  string
	Message string
}

func NewAuthGateway(adaptor adaptor.RPCAdaptor) *Auth {
	return &Auth{
		Adaptor: adaptor,
	}
}

func (au *Auth) Login(request LoginRequest) (LoginResponse, error) {
	client, err := au.Adaptor.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return LoginResponse{}, err
	}

	payload := rpccontracts.LoginPayload{
		Username: request.Username,
		ID:       request.ID,
		Token:    request.Token,
	}

	result := rpccontracts.LoginResponse{}

	err = client.Call("RPCServer.RequestLogin", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return LoginResponse{
			Success: false,
			Error:   true,
			Message: "unable to login",
			URL:     "",
		}, err
	}

	log.Println("response from RPC: ", result)

	return LoginResponse{
		Success: result.Success,
		Error:   result.Error,
		Message: result.Message,
		URL:     result.URL,
	}, nil
}

func (au *Auth) Signup(request SignupRequest) (SignupResponse, error) {
	client, err := au.Adaptor.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return SignupResponse{}, err
	}

	payload := rpccontracts.SignupPayload{
		Username: request.Username,
		ID:       request.ID,
		Token:    request.Token,
	}

	result := rpccontracts.SignupResponse{}

	err = client.Call("RPCServer.RequestSignup", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return SignupResponse{}, err
	}

	log.Println("response from RPC: ", result)

	return SignupResponse{
		AlreadyExists: result.AlreadyExists,
		Message:       result.Message,
	}, nil
}

func (au *Auth) ValidateToken(request ValidateRequest) (ValidateResponse, error) {
	client, err := au.Adaptor.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return ValidateResponse{}, err
	}

	payload := rpccontracts.JWTValidationPayload{
		Token: request.rawToken,
	}

	result := rpccontracts.JWTValidationResponse{}

	err = client.Call("RPCServer.RequestSignup", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return ValidateResponse{}, err
	}

	log.Println("response from RPC: ", result)

	return ValidateResponse{
		Valid:   result.Valid,
		UserID:  result.UserID,
		Message: result.Message,
	}, nil

}
