package rpcAdaptor

import (
	rpccontracts "discord-profile/lib/rpc-contracts"
	"discord-profile/userdata-service/internal/ports"
)

type RPCServer struct {
	UserData ports.UserDataProvider
}

type RPCMyProfilePayload = rpccontracts.UserMyProfilePayload
type RPCMyProfileResponse = rpccontracts.UserMyProfileResponse
type RPCCreateProfilePayload = rpccontracts.CreateProfilePayload
type RPCCreateProfileResponse = rpccontracts.CreateProfileResponse

func NewRPCServer(userData ports.UserDataProvider) *RPCServer {
	return &RPCServer{
		UserData: userData,
	}
}

func (r *RPCServer) GetMyProfile(payload RPCMyProfilePayload, resp *RPCMyProfileResponse) error {
	getPayload := ports.GetMyProfilePayload{
		UserID: payload.UserID,
	}

	response, err := r.UserData.GetMyProfile(getPayload)

	*resp = RPCMyProfileResponse{
		Error:       response.Error,
		UserID:      response.UserID,
		Username:    response.Username,
		DiscordNick: response.DiscordNick,
		Location:    response.Location,
		AboutMe:     response.AboutMe,
	}
	return err
}

func (r *RPCServer) CreateProfile(payload RPCCreateProfilePayload, resp *RPCCreateProfileResponse) error {
	putPayload := ports.PutMyProfilePayload{
		Username: payload.Username,
		ID:       payload.ID,
		Nickname: payload.Nickname,
	}

	response, err := r.UserData.PutMyProfile(putPayload)

	*resp = RPCCreateProfileResponse{
		ProfileExists: response.ProfileExists,
		Created:       response.Created,
	}

	return err
}
