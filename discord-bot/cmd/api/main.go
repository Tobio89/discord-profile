package main

import (
	"discord-profile/discord-bot/config"
	"discord-profile/discord-bot/internal/adapters"
	"discord-profile/discord-bot/internal/adapters/discord"
	"discord-profile/discord-bot/internal/application"
	rpcProvider "discord-profile/lib/rpc-provider"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func init() {
	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		err := godotenv.Load("dev.env")
		if err != nil {
			log.Panic("could not load envs")
		}
	}
}

func main() {
	log.Println("# discord bot")

	cfg := config.Config{
		Token:             os.Getenv("BOT_TOKEN"),
		BotID:             os.Getenv("BOT_ID"),
		GuildID:           os.Getenv("GUILD_ID"),
		AnnounceChannelID: os.Getenv("ANNOUNCE_CHANNEL_ID"),
	}

	rpcProvider := rpcProvider.NewRPCProvider("rpc-broker:5001")
	rpc := adapters.NewRPCBroker(rpcProvider)

	auth := application.NewAuthService(rpc)

	disc := discord.NewDiscordConnection(cfg.Token, cfg.BotID, cfg.GuildID, cfg.AnnounceChannelID, auth)

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	if err := disc.Start(); err != nil {
		log.Fatalf("failed to start Discord adapter: %v", err)
	}

	<-signals
	log.Println("discord bot shutting down")

	if err := disc.Stop(); err != nil {
		log.Printf("failed to stop Discord adapter: %v", err)
	}
}
