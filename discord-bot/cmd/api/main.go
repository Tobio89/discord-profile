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

func main() {
	log.Println("# discord bot")

	if os.Getenv("BOT_TOKEN") == "" {
		if err := godotenv.Load("dev.env"); err != nil {
			log.Fatalf("could not load envs: %v", err)
		}
	}

	cfg := config.Config{
		Token:             os.Getenv("BOT_TOKEN"),
		BotID:             os.Getenv("BOT_ID"),
		GuildID:           os.Getenv("GUILD_ID"),
		AnnounceChannelID: os.Getenv("ANNOUNCE_CHANNEL_ID"),
		RPCAddress:        getenv("RPC_ADDRESS", "rpc-broker:5001"),
	}

	disc, err := discord.NewAdapter(cfg.Token, cfg.BotID, cfg.GuildID)
	if err != nil {
		log.Fatal(err)
	}
	rpc := adapters.NewRPCBroker(rpcProvider.NewRPCProvider(cfg.RPCAddress))

	svc := application.NewBotService(disc, rpc, cfg.AnnounceChannelID)

	if err := disc.RegisterCommands(application.Commands); err != nil {
		log.Fatalf("failed to register commands: %v", err)
	}
	if err := disc.Start(svc); err != nil {
		log.Fatalf("failed to start Discord adapter: %v", err)
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	<-signals
	log.Println("discord bot shutting down")

	if err := disc.Stop(); err != nil {
		log.Printf("failed to stop Discord adapter: %v", err)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
