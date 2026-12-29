package adapters

import (
	"discord-profile/http-broker/internal/ports"
	rpccontracts "discord-profile/lib/rpc-contracts"
	rpcProvider "discord-profile/lib/rpc-provider"
	"log"
)

type UserdataProvider struct {
	Rpc rpcProvider.RPCAdaptor
}

func NewUserdataProvider(rpcProvider rpcProvider.RPCAdaptor) *UserdataProvider {
	return &UserdataProvider{
		Rpc: rpcProvider,
	}
}

func (u *UserdataProvider) GetMyProfile(userId string) (ports.GetProfileResponse, error) {
	client, err := u.Rpc.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return ports.GetProfileResponse{
			Error: true,
		}, err
	}
	defer client.Close()

	payload := rpccontracts.UserMyProfilePayload{
		UserID: userId,
	}

	result := rpccontracts.UserMyProfileResponse{}

	err = client.Call("RPCServer.GetMyProfile", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return ports.GetProfileResponse{
			Error: true,
		}, err
	}

	log.Println("response from RPC: ", result)

	return ports.GetProfileResponse{
		Error:       false,
		UserID:      result.UserID,
		Username:    result.Username,
		DiscordNick: result.DiscordNick,
		Location:    result.Location,
		AboutMe:     result.AboutMe,
		UpdatedAt:   result.UpdatedAt,
	}, nil

}
