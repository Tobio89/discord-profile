package main

import (
	"log"

	"discord-profile/auth-service/cmd/api/auth"
	rpccontracts "discord-profile/lib/rpc-contracts"
)

type RPCServer struct{}

type RPCPayload = rpccontracts.Payload
type RPCLoginPayload = rpccontracts.LoginPayload
type RPCLoginResponse = rpccontracts.LoginResponse
type RPCSignupPayload = rpccontracts.SignupPayload
type RPCSignupResponse = rpccontracts.SignupResponse
type RPCTokenCheckPayload = rpccontracts.TokenCheckPayload
type RPCTokenCheckResponse = rpccontracts.TokenCheckResponse
type RPCJWTValidationPayload = rpccontracts.JWTValidationPayload
type RPCJWTValidationResponse = rpccontracts.JWTValidationResponse

func (r *RPCServer) GetLoginURL(payload RPCPayload, resp *string) error {

	log.Println("auth: received request from: ", payload.User)

	*resp = "http://localhost:5173/" + payload.User

	return nil
}

func (r *RPCServer) RequestLogin(payload RPCLoginPayload, resp *RPCLoginResponse) error {
	loginPayload := auth.LoginPayload{
		Username: payload.Username,
		ID:       payload.ID,
		Token:    payload.Token,
		Nickname: payload.Nickname,
	}

	response, err := app.AuthService.DoLogin(loginPayload)

	*resp = RPCLoginResponse{
		Success: response.Success,
		Error:   response.Error,
		URL:     response.URL,
		Message: response.Message,
	}

	return err
}

func (r *RPCServer) RequestSignup(payload RPCSignupPayload, resp *RPCSignupResponse) error {
	signupPayload := auth.SignupPayload{
		Username: payload.Username,
		ID:       payload.ID,
		Token:    payload.Token,
		Nickname: payload.Nickname,
	}

	response, err := app.AuthService.DoSignup(signupPayload)

	*resp = RPCSignupResponse{
		AlreadyExists: response.AlreadyExists,
		Message:       response.Message,
	}

	return err

}

func (r *RPCServer) CheckToken(payload RPCTokenCheckPayload, resp *RPCTokenCheckResponse) error {
	tokenCheckPayload := auth.TokenCheckPayload{
		Token: payload.Token,
	}

	response, err := app.AuthService.DoLoginTokenCheck(tokenCheckPayload)

	*resp = RPCTokenCheckResponse{
		UserID:  response.UserID,
		Message: response.Message,
		JWT:     response.JWT,
	}

	return err
}

func (r *RPCServer) ValidateJWT(payload RPCJWTValidationPayload, resp *RPCJWTValidationResponse) error {
	jwtValidationPayload := auth.JWTValidationPayload{
		Token: payload.Token,
	}

	response, err := app.AuthService.DoJWTValidation(jwtValidationPayload)

	*resp = RPCJWTValidationResponse{
		Valid:   response.Valid,
		UserID:  response.UserID,
		Message: response.Message,
	}

	return err
}
