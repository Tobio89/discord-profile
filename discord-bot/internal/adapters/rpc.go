package adapters

import (
	"discord-profile/discord-bot/internal/ports"
	rpcProvider "discord-profile/lib/rpc-provider"
	"log"
)

type RPCBroker struct {
	rpc rpcProvider.RPCAdaptor
}

func NewRPCBroker(r rpcProvider.RPCAdaptor) *RPCBroker {
	return &RPCBroker{
		rpc: r,
	}
}

func (r *RPCBroker) Login(payload ports.LoginPayload) (ports.LoginResponse, error) {
	client, err := r.rpc.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return ports.LoginResponse{Success: false, Message: "unable to connect to auth"}, err
	}
	defer client.Close()

	result := ports.LoginResponse{}

	err = client.Call("RPCServer.RequestLogin", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return ports.LoginResponse{Success: false, Message: "unable to login"}, err
	}

	log.Println("response from RPC: ", result)

	return result, nil
}

func (r *RPCBroker) Signup(payload ports.SignupPayload) (ports.SignupResponse, error) {
	client, err := r.rpc.Dial()
	if err != nil {
		log.Println("while dialing RPC server: ", err)
		return ports.SignupResponse{}, err
	}
	defer client.Close()

	result := ports.SignupResponse{}

	err = client.Call("RPCServer.RequestSignup", payload, &result)
	if err != nil {
		log.Println("while calling RPC: ", err)
		return ports.SignupResponse{}, err
	}

	log.Println("response from RPC: ", result)

	return result, nil
}
