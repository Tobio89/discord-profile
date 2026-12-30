package rpcAdaptor

import (
	"log"

	rpccontracts "discord-profile/lib/rpc-contracts"
	"discord-profile/rpc-broker/internal/ports"
)

type RPCServer struct {
	Service ports.BrokerService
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

func NewRPCServer(broker ports.BrokerService) *RPCServer {
	return &RPCServer{
		Service: broker,
	}
}

func (r *RPCServer) RequestLogin(payload RPCLoginPayload, resp *RPCLoginAndProfileResponse) error {
	log.Println("broker: received login request for user:", payload.Username)
	result, err := r.Service.Login(payload.Username,
		payload.ID,
		payload.Token,
		payload.Nickname,
		payload.AvatarURL,
	)
	if err != nil {
		log.Println("error while requesting login:", err)
		return err
	}

	*resp = RPCLoginAndProfileResponse{
		Success:        result.Success,
		Error:          result.Error,
		URL:            result.URL,
		Message:        result.Message,
		ProfileExists:  result.ProfileExists,
		ProfileCreated: result.ProfileCreated,
	}

	return nil
}

func (r *RPCServer) RequestSignup(payload RPCSignupPayload, resp *RPCSignupAndProfileResponse) error {
	log.Println("broker: received signup request for user: ", payload.Username)
	result, err := r.Service.Signup(payload.Username,
		payload.ID,
		payload.Token,
		payload.Nickname)
	if err != nil {
		log.Println("error while requesting signup:", err)
		return err
	}

	*resp = RPCSignupAndProfileResponse{
		AlreadyExists:  result.AlreadyExists,
		Message:        result.Message,
		ProfileExists:  result.ProfileExists,
		ProfileCreated: result.ProfileCreated,
	}

	return nil

}
