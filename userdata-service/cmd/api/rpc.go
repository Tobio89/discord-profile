package main

import (
	rpccontracts "discord-profile/lib/rpc-contracts"
	userdata "discord-profile/userdata-service/cmd/api/user"
)

type RPCServer struct{}

type RPCMyProfilePayload = rpccontracts.UserMyProfilePayload
type RPCMyProfileResponse = rpccontracts.UserMyProfileResponse
type RPCCreateProfilePayload = rpccontracts.CreateProfilePayload
type RPCCreateProfileResponse = rpccontracts.CreateProfileResponse

func (r *RPCServer) GetMyProfile(payload RPCMyProfilePayload, resp *RPCMyProfileResponse) error {
	getPayload := userdata.GetMyProfilePayload{
		UserID: payload.UserID,
	}

	response, err := app.UserService.GetMyProfile(getPayload)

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
	putPayload := userdata.PutMyProfilePayload{
		Username: payload.Username,
		ID:       payload.ID,
		Nickname: payload.Nickname,
	}

	response, err := app.UserService.PutMyProfile(putPayload)

	*resp = RPCCreateProfileResponse{
		ProfileExists: response.ProfileExists,
		Created:       response.Created,
	}

	return err
}
