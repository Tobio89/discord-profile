package userdata

import (
	rpccontracts "discord-profile/lib/rpc-contracts"
	"discord-profile/rpc-broker/cmd/api/adaptor"
	"log"
)

type UserdataGateway interface {
	NewProfile(request NewProfileRequest) (NewProfileResponse, error)
}

type Userdata struct {
	Adaptor adaptor.RPCAdaptor
}

type NewProfileRequest struct {
	Username string
	ID       string
	Nickname string
}

type NewProfileResponse struct {
	ProfileExists bool
	Created       bool
}

func NewGateway(adaptor adaptor.RPCAdaptor) *Userdata {
	return &Userdata{
		Adaptor: adaptor,
	}
}

func (u *Userdata) NewProfile(request NewProfileRequest) (NewProfileResponse, error) {
	client, err := u.Adaptor.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return NewProfileResponse{}, err
	}

	payload := rpccontracts.CreateProfilePayload{
		Username: request.Username,
		ID:       request.ID,
		Nickname: request.Nickname,
	}

	result := rpccontracts.CreateProfileResponse{}

	err = client.Call("RPCServer.CreateProfile", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return NewProfileResponse{
			ProfileExists: false,
			Created:       false,
		}, err
	}

	log.Println("response from RPC: ", result)

	return NewProfileResponse{
		ProfileExists: result.ProfileExists,
		Created:       result.Created,
	}, nil
}
