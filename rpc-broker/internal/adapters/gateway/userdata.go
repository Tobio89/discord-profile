package gateway

import (
	rpccontracts "discord-profile/lib/rpc-contracts"
	"discord-profile/rpc-broker/internal/ports"
	"log"
)

type Userdata struct {
	Adaptor RPCAdaptor
}

// Compile-time check that this adapter implements the interface
var _ ports.UserdataGateway = (*Userdata)(nil)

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

func (u *Userdata) SyncAvatar(userID, avatarURL string) (ports.SyncAvatarResponse, error) {
	client, err := u.Adaptor.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return ports.SyncAvatarResponse{}, err
	}
	defer client.Close()

	payload := rpccontracts.UserSyncAvatarPayload{
		UserID:    userID,
		AvatarURL: avatarURL,
	}

	result := rpccontracts.UserSyncAvatarResponse{}

	err = client.Call("RPCServer.SyncAvatar", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return ports.SyncAvatarResponse{
			Error:   true,
			Updated: false,
			Created: false,
		}, err
	}

	log.Println("response from RPC: ", result)

	return ports.SyncAvatarResponse{
		Error:   result.Error,
		Updated: result.Updated,
		Created: result.Created,
	}, nil
}
