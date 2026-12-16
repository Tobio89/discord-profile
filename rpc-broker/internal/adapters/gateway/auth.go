package gateway

import (
	rpccontracts "discord-profile/lib/rpc-contracts"
	"discord-profile/rpc-broker/internal/ports"
	"log"
)

type Auth struct {
	Adaptor RPCAdaptor
}

func NewAuthGateway(adaptor RPCAdaptor) *Auth {
	return &Auth{
		Adaptor: adaptor,
	}
}

func (au *Auth) Login(request ports.LoginRequest) (ports.LoginResponse, error) {
	client, err := au.Adaptor.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return ports.LoginResponse{}, err
	}
	defer client.Close()

	payload := rpccontracts.LoginPayload{
		Username: request.Username,
		ID:       request.ID,
		Token:    request.Token,
		Nickname: request.Nickname,
	}

	result := rpccontracts.LoginResponse{}

	err = client.Call("RPCServer.RequestLogin", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return ports.LoginResponse{
			Success: false,
			Error:   true,
			Message: "unable to login",
			URL:     "",
		}, err
	}

	return ports.LoginResponse{
		Success: result.Success,
		Error:   result.Error,
		Message: result.Message,
		URL:     result.URL,
	}, nil
}

func (au *Auth) Signup(request ports.SignupRequest) (ports.SignupResponse, error) {
	client, err := au.Adaptor.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return ports.SignupResponse{}, err
	}
	defer client.Close()

	payload := rpccontracts.SignupPayload{
		Username: request.Username,
		ID:       request.ID,
		Token:    request.Token,
		Nickname: request.Nickname,
	}

	result := rpccontracts.SignupResponse{}

	err = client.Call("RPCServer.RequestSignup", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return ports.SignupResponse{}, err
	}

	log.Println("response from RPC: ", result)

	return ports.SignupResponse{
		AlreadyExists: result.AlreadyExists,
		Message:       result.Message,
	}, nil
}

func (au *Auth) ValidateToken(request ports.ValidateRequest) (ports.ValidateResponse, error) {
	client, err := au.Adaptor.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return ports.ValidateResponse{}, err
	}
	defer client.Close()

	payload := rpccontracts.JWTValidationPayload{
		Token: request.RawToken,
	}

	result := rpccontracts.JWTValidationResponse{}

	err = client.Call("RPCServer.ValidateJWT", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return ports.ValidateResponse{}, err
	}

	log.Println("response from RPC: ", result)

	return ports.ValidateResponse{
		Valid:   result.Valid,
		UserID:  result.UserID,
		Message: result.Message,
	}, nil

}
