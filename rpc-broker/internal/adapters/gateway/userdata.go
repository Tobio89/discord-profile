package gateway

import (
	rpccontracts "discord-profile/lib/rpc-contracts"
	"discord-profile/rpc-broker/internal/ports"
	"log"
)

type Userdata struct {
	Adaptor RPCAdaptor
}

func NewUserdataGateway(adaptor RPCAdaptor) *Userdata {
	return &Userdata{
		Adaptor: adaptor,
	}
}

func (u *Userdata) SyncProfile(request ports.NewProfileRequest) (ports.NewProfileResponse, error) {
	client, err := u.Adaptor.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return ports.NewProfileResponse{}, err
	}
	defer client.Close()

	payload := rpccontracts.CreateProfilePayload{
		Username: request.Username,
		ID:       request.ID,
		Nickname: request.Nickname,
	}

	result := rpccontracts.CreateProfileResponse{}

	err = client.Call("RPCServer.CreateProfile", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return ports.NewProfileResponse{
			ProfileExists: false,
			Created:       false,
		}, err
	}

	log.Println("response from RPC: ", result)

	return ports.NewProfileResponse{
		ProfileExists: result.ProfileExists,
		Created:       result.Created,
	}, nil
}
