package application

import (
	"discord-profile/discord-bot/internal/ports"
)

type AuthManager interface {
	Login(username, id, token, nick string) string
	Signup(username, id, token, nick string) string
	// Other auth actions go here
}

type AuthService struct {
	RPC ports.RPCBroker
}

func NewAuthService(rpc ports.RPCBroker) *AuthService {
	return &AuthService{
		RPC: rpc,
	}
}

func (a *AuthService) Login(username, id, token, nick string) string {
	// Request signup using RPC
	result, err := a.RPC.Login(ports.LoginPayload{
		Username: username,
		ID:       id,
		Token:    token,
		Nickname: nick,
	})

	if err != nil {
		return "Sorry, something went wrong while processing your request. Please try again later."
	}
	if result.Success {
		return "Here's your login link: " + result.URL
	}
	return "Looks like you're new to the app! Use `/create-profile` to get started."

}

func (a *AuthService) Signup(username, id, token, nick string) string {
	// Request signup using RPC
	result, err := a.RPC.Signup(ports.SignupPayload{
		Username: username,
		ID:       id,
		Token:    token,
		Nickname: nick,
	})

	if err != nil {
		return "Sorry, something went wrong while processing your request. Please try again later."
	}
	if result.AlreadyExists {
		return "It looks like you already have an account. You can log in using the /login command."
	}
	return "Signup successful! You can now log in using the /login command."

}
