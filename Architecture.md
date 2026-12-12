# Service Architecture

| service          | role                                                                                            |
|------------------|-------------------------------------------------------------------------------------------------|
| discord-bot      | a discord bot that provides the interface for logging in.                                       |
| qwik-discord     | the front-end profile website.                                                                  |
| http-broker      | a broker service that receives HTTP requests and forwards them on to the relevant RPC service.  |
| rpc-broker   | a broker service that receives RPC requests and forwards them on to the relevant RPC service.   |
| auth-service     | an RPC service for handling user authentication with JWT.                                       |
| userdata-service | an RPC service for handling user's data.                                                        |

## Diagram

```mermaid
architecture-beta
    group frontend(cloud)[Frontend]
    group discord(cloud)[Discord]
    group backend(cloud)[Backend]

    service web(internet)[Qwik Discord] in frontend
    
    service bot(internet)[Discord Bot] in discord

    service http-broker(server)[HTTP Broker] in backend
    service rpc-broker(server)[RPC Broker] in backend
    service auth-service(server)[Auth Service] in backend
    service userdata-service(server)[Userdata Service] in backend

    service db(database)[Database] in backend

    web:R --> L:http-broker
    bot:R --> L:rpc-broker

    http-broker:B --> T:auth-service
    http-broker:R --> L:userdata-service

    rpc-broker:T --> B:auth-service

    auth-service:R --> L:db

    userdata-service:B --> T:db

```

## RPC and HTTP Brokers

The initial entrypoint is the Discord bot.
Users log into the app via discord command.
The request is passed to the auth service via the RPC Broker,
and the user receives a login URL with a single-use login token.

Subsequent requests are then made from the webapp, Qwik Discord, via the HTTP Broker.

This decision was made in order to have single-purpose brokers.
The RPC Broker runs only an RPC server that the discord bot communicates with.

The webapp, unable to make RPC calls, interfaces with the rest of the app through the HTTP broker.