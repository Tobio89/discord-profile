package main

import (
	"discord-profile/discord-bot/config"
	"discord-profile/discord-bot/internal/adapters"
	rpcProvider "discord-profile/lib/rpc-provider"
	"log"
	"os"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

type App struct {
	Initialized bool
	Config      config.Config
}

var bot *discordgo.Session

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
		Token:   os.Getenv("BOT_TOKEN"),
		BotID:   os.Getenv("BOT_ID"),
		GuildID: os.Getenv("GUILD_ID"),
	}

	disc := adapters.NewDiscordConnection(cfg.Token, cfg.BotID, cfg.GuildID)

	rpcProvider := rpcProvider.NewRPCProvider("rpc-broker:5001")
	rpc := adapters.NewRPCBroker(rpcProvider)

	evt := adapters.NewEventsHandler(disc)
	cmd := adapters.NewCommandHandler(disc, rpc)

	evt.Initialize()
	cmd.Initialize()

	disc.Start()
}
