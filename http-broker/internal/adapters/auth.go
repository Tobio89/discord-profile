package adapters

import (
	"discord-profile/http-broker/internal/ports"
	rpccontracts "discord-profile/lib/rpc-contracts"
	rpcProvider "discord-profile/lib/rpc-provider"
	"log"
)

type AuthProvider struct {
	Rpc rpcProvider.RPCAdaptor
}

func NewAuthProvider(rpcProvider rpcProvider.RPCAdaptor) *AuthProvider {
	return &AuthProvider{
		Rpc: rpcProvider,
	}
}

func (a *AuthProvider) CheckJWTValidity(jwt string) (ports.JWTValidationResponse, error) {

	// this side of the server uses the RPC to call auth related stuff
	// It can call RPC methods itself

	client, err := a.Rpc.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return ports.JWTValidationResponse{UserID: "", Valid: false, Message: "failed to dial RPC"}, err
	}
	defer client.Close()

	payload := rpccontracts.JWTValidationPayload{
		Token: jwt,
	}

	result := rpccontracts.JWTValidationResponse{}

	err = client.Call("RPCServer.ValidateJWT", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return ports.JWTValidationResponse{
			UserID:  "",
			Message: "error validating token",
			Valid:   false,
		}, err
	}

	log.Println("response from RPC: ", result)

	return ports.JWTValidationResponse{
		UserID:  result.UserID,
		Message: result.Message,
		Valid:   result.Valid,
	}, nil

}
func (a *AuthProvider) ValidateMagicLink(magiclink string) (ports.ValidateMagicLinkResponse, error) {

	client, err := a.Rpc.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return ports.ValidateMagicLinkResponse{UserID: "", Message: "failed to dial RPC", JWT: ""}, err
	}
	defer client.Close()

	payload := rpccontracts.TokenCheckPayload{
		Token: magiclink,
	}

	result := rpccontracts.TokenCheckResponse{}

	err = client.Call("RPCServer.CheckToken", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return ports.ValidateMagicLinkResponse{
			UserID:  "",
			Message: "error validating token",
			JWT:     "",
		}, err
	}

	log.Println("response from RPC: ", result)

	return ports.ValidateMagicLinkResponse{
		UserID:  result.UserID,
		Message: result.Message,
		JWT:     result.JWT,
	}, nil
}
