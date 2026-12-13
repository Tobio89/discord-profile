package main

import (
	rpccontracts "discord-profile/lib/rpc-contracts"
	"log"
	"net/rpc"
	"time"
)

type RPCTokenCheckPayload = rpccontracts.TokenCheckPayload
type RPCTokenCheckResponse = rpccontracts.TokenCheckResponse

type RPCJWTValidationPayload = rpccontracts.JWTValidationPayload
type RPCJWTValidationResponse = rpccontracts.JWTValidationResponse

type RPCMyProfilePayload = rpccontracts.UserMyProfilePayload
type RPCMyProfileResponse = rpccontracts.UserMyProfileResponse

const authServiceAddress = "auth-service:5001"
const userdataServiceAddress = "userdata-service:5005"

func DialRPCServer(rpcAddress string) (*rpc.Client, error) {
	client, err := rpc.Dial("tcp", rpcAddress)
	if err != nil {
		return nil, err
	}

	return client, nil

}

func RPCRequestTokenValidation(rawToken string) (result RPCTokenCheckResponse, err error) {
	client, err := DialRPCServer(authServiceAddress)
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return rpccontracts.TokenCheckResponse{UserID: "", Message: "error validating token"}, err
	}

	payload := RPCTokenCheckPayload{
		Token: rawToken,
	}

	err = client.Call("RPCServer.CheckToken", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return rpccontracts.TokenCheckResponse{UserID: "",
			Message: "error validating token",
		}, err
	}

	log.Println("response from RPC: ", result)

	return result, nil
}

func RPCRequestJWTValidation(jwt string) (result RPCJWTValidationResponse, err error) {
	client, err := DialRPCServer(authServiceAddress)
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return RPCJWTValidationResponse{UserID: "", Valid: false, Message: "failed to dial RPC"}, err
	}

	payload := RPCJWTValidationPayload{
		Token: jwt,
	}

	err = client.Call("RPCServer.ValidateJWT", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return RPCJWTValidationResponse{
			UserID:  "",
			Message: "error validating token",
			Valid:   false,
		}, err
	}

	log.Println("response from RPC: ", result)

	return result, nil
}

func RPCRequestGetMyProfile(userId string) (result RPCMyProfileResponse, err error) {
	client, err := DialRPCServer(userdataServiceAddress)
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return RPCMyProfileResponse{Username: ""}, err
	}

	payload := RPCMyProfilePayload{
		UserID: userId,
	}

	err = client.Call("RPCServer.GetMyProfile", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return RPCMyProfileResponse{
			Error:       true,
			UserID:      "",
			Username:    "",
			DiscordNick: "",
			Location:    "",
			AboutMe:     "",
			UpdatedAt:   time.Now(),
		}, err
	}

	log.Println("response from RPC: ", result)

	return result, nil
}
