package main

import (
	rpcProvider "discord-profile/lib/rpc-provider"
	"discord-profile/rpc-broker/internal/adapters/gateway"
	rpcAdaptor "discord-profile/rpc-broker/internal/adapters/rpc"
	"discord-profile/rpc-broker/internal/application"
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

	authGateway := gateway.NewAuthGateway(rpcProvider.NewRPCProvider(authServiceAddress))
	userdataGateway := gateway.NewUserdataGateway(rpcProvider.NewRPCProvider(userdataServiceAddress))

	broker := application.NewBroker(authGateway, userdataGateway)

	rpcServer := rpcAdaptor.NewRPCServer(broker)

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
