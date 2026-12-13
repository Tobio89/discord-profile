package main

import (
	rpccontracts "discord-profile/lib/rpc-contracts"
)

type RPCServer struct{}

type RPCMyProfilePayload = rpccontracts.UserMyProfilePayload
type RPCMyProfileResponse = rpccontracts.UserMyProfileResponse
type RPCCreateProfilePayload = rpccontracts.CreateProfilePayload
type RPCCreateProfileResponse = rpccontracts.CreateProfileResponse

func (r *RPCServer) GetMyProfile(payload RPCMyProfilePayload, resp *RPCMyProfileResponse) error {
	return app.HandleGetMyProfile(payload, resp)
}

func (r *RPCServer) CreateProfile(payload RPCCreateProfilePayload, resp *RPCCreateProfileResponse) error {
	return app.HandlePutMyProfile(payload, resp)
}
