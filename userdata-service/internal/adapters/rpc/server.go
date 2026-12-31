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

type RPCGetAvatarPayload = rpccontracts.UserGetAvatarPayload
type RPCGetAvatarResponse = rpccontracts.UserGetAvatarResponse

type RPCSyncAvatarPayload = rpccontracts.UserSyncAvatarPayload
type RPCSyncAvatarResponse = rpccontracts.UserSyncAvatarResponse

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

func (r *RPCServer) GetAvatar(payload RPCGetAvatarPayload, resp *RPCGetAvatarResponse) error {
	getPayload := ports.GetUserAvatarPayload{
		UserID: payload.UserID,
	}

	response, err := r.UserData.GetUserAvatar(getPayload)

	*resp = RPCGetAvatarResponse{
		Error:     err != nil,
		AvatarURL: response.AvatarURL,
	}

	return err
}

func (r *RPCServer) SyncAvatar(payload RPCSyncAvatarPayload, resp *RPCSyncAvatarResponse) error {
	putPayload := ports.PutUserAvatarPayload{
		UserID:    payload.UserID,
		AvatarURL: payload.AvatarURL,
	}

	response, err := r.UserData.PutUserAvatar(putPayload)

	*resp = RPCSyncAvatarResponse{
		Error:   response.Error,
		Created: response.Created,
		Updated: response.Updated,
	}

	return err
}
