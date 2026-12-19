package rpcAdaptor

import (
	"discord-profile/auth-service/internal/ports"
	rpccontracts "discord-profile/lib/rpc-contracts"
)

type RPCServer struct {
	Auth ports.AuthProvider
}

type RPCPayload = rpccontracts.Payload
type RPCLoginPayload = rpccontracts.LoginPayload
type RPCLoginResponse = rpccontracts.LoginResponse
type RPCSignupPayload = rpccontracts.SignupPayload
type RPCSignupResponse = rpccontracts.SignupResponse
type RPCTokenCheckPayload = rpccontracts.TokenCheckPayload
type RPCTokenCheckResponse = rpccontracts.TokenCheckResponse
type RPCJWTValidationPayload = rpccontracts.JWTValidationPayload
type RPCJWTValidationResponse = rpccontracts.JWTValidationResponse

func NewRPCServer(auth ports.AuthProvider) *RPCServer {
	return &RPCServer{
		Auth: auth,
	}
}

func (r *RPCServer) RequestLogin(payload RPCLoginPayload, resp *RPCLoginResponse) error {
	loginPayload := ports.LoginPayload{
		Username: payload.Username,
		ID:       payload.ID,
		Token:    payload.Token,
		Nickname: payload.Nickname,
	}

	response, err := r.Auth.DoLogin(loginPayload)

	*resp = RPCLoginResponse{
		Success: response.Success,
		Error:   response.Error,
		URL:     response.URL,
		Message: response.Message,
	}

	return err
}

func (r *RPCServer) RequestSignup(payload RPCSignupPayload, resp *RPCSignupResponse) error {
	signupPayload := ports.SignupPayload{
		Username: payload.Username,
		ID:       payload.ID,
		Token:    payload.Token,
		Nickname: payload.Nickname,
	}

	response, err := r.Auth.DoSignup(signupPayload)

	*resp = RPCSignupResponse{
		AlreadyExists: response.AlreadyExists,
		Message:       response.Message,
	}

	return err

}

func (r *RPCServer) CheckToken(payload RPCTokenCheckPayload, resp *RPCTokenCheckResponse) error {
	tokenCheckPayload := ports.TokenCheckPayload{
		Token: payload.Token,
	}

	response, err := r.Auth.DoLoginTokenCheck(tokenCheckPayload)

	*resp = RPCTokenCheckResponse{
		UserID:  response.UserID,
		Message: response.Message,
		JWT:     response.JWT,
	}

	return err
}

func (r *RPCServer) ValidateJWT(payload RPCJWTValidationPayload, resp *RPCJWTValidationResponse) error {
	jwtValidationPayload := ports.JWTValidationPayload{
		Token: payload.Token,
	}

	response, err := r.Auth.DoJWTValidation(jwtValidationPayload)

	*resp = RPCJWTValidationResponse{
		Valid:   response.Valid,
		UserID:  response.UserID,
		Message: response.Message,
	}

	return err
}
