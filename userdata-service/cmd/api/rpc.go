package main

import (
	rpccontracts "discord-profile/lib/rpc-contracts"
)

type RPCServer struct{}

type RPCMyProfilePayload = rpccontracts.UserMyProfilePayload
type RPCMyProfileResponse = rpccontracts.UserMyProfileResponse

func (r *RPCServer) GetMyProfile(payload RPCMyProfilePayload, resp *RPCMyProfileResponse) error {
	return app.HandleGetMyProfile(payload, resp)
}
