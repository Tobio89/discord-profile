package adapters

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
)

type BotIdentity struct {
	Token   string
	BotID   string
	GuildID string
}

type DiscordConnection struct {
	Bot      *discordgo.Session
	Identity BotIdentity
}

func NewDiscordConnection(token string, botID string, guildID string) *DiscordConnection {
	return &DiscordConnection{
		Bot: createSession(token),
		Identity: BotIdentity{
			Token:   token,
			BotID:   botID,
			GuildID: guildID,
		},
	}

}

func (d *DiscordConnection) Start() {
	d.handleIntents()
	err := d.openSession()

	if err != nil {
		log.Panic(err)
	}
	d.serve()
}

func (d *DiscordConnection) RespondBasic(i *discordgo.Interaction, resp *discordgo.InteractionResponse) error {
	return d.Bot.InteractionRespond(i, resp)
}
func (d *DiscordConnection) EditPost(i *discordgo.Interaction, edit *discordgo.WebhookEdit) (*discordgo.Message, error) {
	return d.Bot.InteractionResponseEdit(i, edit)
}

func (d *DiscordConnection) SendMessage(channel, content string) {
	d.Bot.ChannelMessageSend(channel, content)
}

func (d *DiscordConnection) RegisterCommandDefinition(cmd *discordgo.ApplicationCommand) error {
	_, err := d.Bot.ApplicationCommandCreate(d.Identity.BotID, d.Identity.GuildID, cmd)
	return err
}
func (d *DiscordConnection) RegisterCommandHandler(handler func(s *discordgo.Session, m *discordgo.InteractionCreate)) error {
	d.Bot.AddHandler(handler)
	return nil
}
func (d *DiscordConnection) RegisterOnReadyHandler(handler func(s *discordgo.Session, _ *discordgo.Ready)) error {
	d.Bot.AddHandler(handler)
	return nil
}

func (d *DiscordConnection) handleIntents() {
	d.Bot.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsAllWithoutPrivileged | discordgo.IntentMessageContent
}

func (d *DiscordConnection) openSession() error {
	return d.Bot.Open()
}

func (d *DiscordConnection) serve() {
	defer d.Bot.Close()
	// Create channel, hold it open
	sc := make(chan os.Signal, 1)
	defer signal.Stop(sc)

	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)

	<-sc

	// Cleanly close down the Discord session.
	log.Println("discord bot shutting down")
}

func createSession(token string) *discordgo.Session {
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Panic(err)
	}

	return dg
}
