package application

import (
	"discord-profile/discord-bot/internal/ports"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
)

type DiscordBot struct {
	Event   ports.EventsHandler
	Command ports.CommandHandler
	Bot     *discordgo.Session
}

func NewDiscordBot(e ports.EventsHandler, c ports.CommandHandler, b *discordgo.Session) *DiscordBot {
	return &DiscordBot{
		Event:   e,
		Command: c,
		Bot:     b,
	}
}

func (d *DiscordBot) initialize() {
	d.Event.Initialize()
	d.Command.Initialize()
}

func (d *DiscordBot) handleIntents() {
	d.Bot.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsAllWithoutPrivileged | discordgo.IntentMessageContent
}

func (d *DiscordBot) openSession() error {
	return d.Bot.Open()
}

func (d *DiscordBot) serve() {

	defer d.Bot.Close()
	// Create channel, hold it open
	sc := make(chan os.Signal, 1)
	defer signal.Stop(sc)

	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)

	<-sc

	// Cleanly close down the Discord session.
	log.Println("discord bot shutting down")
}

func (d *DiscordBot) Start() {
	d.initialize()
	d.handleIntents()
	err := d.openSession()
	if err != nil {
		log.Panic(err)
	}
	d.serve()
}

func CreateSession(token string) *discordgo.Session {
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Panic(err)
	}

	return dg
}
