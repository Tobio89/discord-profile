package main

import (
	"discord-profile/rpc-broker/cmd/api/adaptor"
	"discord-profile/rpc-broker/cmd/api/auth"
	broker "discord-profile/rpc-broker/cmd/api/service"
	"discord-profile/rpc-broker/cmd/api/userdata"
	"fmt"
	"log"
	"net"
	"net/rpc"
)

const rpcPort = "5001"
const authServiceAddress = "auth-service:5001"
const userdataServiceAddress = "userdata-service:5005"

type Config struct{}

func main() {

	app := Config{}

	authGateway := auth.NewGateway(adaptor.NewRPCProvider(authServiceAddress))
	userdataGateway := userdata.NewGateway(adaptor.NewRPCProvider(userdataServiceAddress))

	broker := broker.NewBroker(authGateway, userdataGateway)

	rpcServer := NewRPCServer(broker)

	err := rpc.Register(rpcServer)
	if err != nil {
		log.Panicln("Error registering RPC server: ", err)
	}

	go app.rpcListen()

	select {}

}

func (app *Config) rpcListen() error {
	log.Println("Starting RPC server on port: ", rpcPort)
	listen, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%s", rpcPort))
	if err != nil {
		return err
	}

	defer listen.Close()

	for {
		rpcConn, err := listen.Accept()
		if err != nil {
			log.Println("Error accepting RPC connection: ", err)
			continue
		}

		go rpc.ServeConn(rpcConn)
	}

}
