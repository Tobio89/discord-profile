package main

import (
	adapters "discord-profile/http-broker/internal/adapters"
	httpAdaptor "discord-profile/http-broker/internal/adapters/http"
	"discord-profile/http-broker/internal/application"
	rpcProvider "discord-profile/lib/rpc-provider"
	"fmt"
	"log"
	"net/http"
)

const httpPort string = "4455"
const authServiceAddress string = "auth-service:5001"
const userdataServiceAddress string = "userdata-service:5005"

type Config struct {
	HttpHandler *httpAdaptor.HttpHandler
}

func main() {

	authGateway := adapters.NewAuthProvider(rpcProvider.NewRPCProvider(authServiceAddress))
	userdataGateway := adapters.NewUserdataProvider(rpcProvider.NewRPCProvider(userdataServiceAddress))

	broker := application.NewBroker(authGateway, userdataGateway)

	httpHandler := httpAdaptor.NewHttpHandler(broker)
	app := Config{
		HttpHandler: httpHandler,
	}

	log.Printf("http-broker listening for HTTP on %s\n", httpPort)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", httpPort),
		Handler: app.HttpHandler.Routes(),
	}

	err := srv.ListenAndServe()
	if err != nil {
		log.Panic(err)
	}

}
