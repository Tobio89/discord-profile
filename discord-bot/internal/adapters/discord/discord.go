package discord

import (
	"discord-profile/discord-bot/internal/application"
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
)

type BotIdentity struct {
	Token   string
	BotID   string
	GuildID string
}

type DiscordConnection struct {
	Bot               *discordgo.Session
	Identity          BotIdentity
	Auth              application.AuthManager
	announceChannelID string
}

func NewDiscordConnection(token string, botID string, guildID string, announceChannelID string, auth application.AuthManager) *DiscordConnection {
	return &DiscordConnection{
		Bot:               createSession(token),
		Auth:              auth,
		announceChannelID: announceChannelID,
		Identity: BotIdentity{
			Token:   token,
			BotID:   botID,
			GuildID: guildID,
		},
	}

}

func (d *DiscordConnection) Start() error {
	d.handleIntents()

	if err := d.registerEvents(); err != nil {
		return fmt.Errorf("register Discord events: %w", err)
	}
	if err := d.registerCommands(); err != nil {
		return fmt.Errorf("register Discord commands: %w", err)
	}

	if err := d.openSession(); err != nil {
		return fmt.Errorf("open Discord session: %w", err)
	}

	return nil
}

func (d *DiscordConnection) Stop() error {
	return d.Bot.Close()
}

func (d *DiscordConnection) RespondBasic(i *discordgo.Interaction, resp *discordgo.InteractionResponse) error {
	return d.Bot.InteractionRespond(i, resp)
}
func (d *DiscordConnection) EditPost(i *discordgo.Interaction, edit *discordgo.WebhookEdit) (*discordgo.Message, error) {
	return d.Bot.InteractionResponseEdit(i, edit)
}

func (d *DiscordConnection) SendMessage(channel, content string) error {
	_, err := d.Bot.ChannelMessageSend(channel, content)
	return err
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

func createSession(token string) *discordgo.Session {
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Panic(err)
	}

	return dg
}
