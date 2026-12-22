package adapters

import (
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

func NewDiscordConnection(bot *discordgo.Session, token string, botID string, guildID string) *DiscordConnection {
	return &DiscordConnection{
		Bot: bot,
		Identity: BotIdentity{
			Token:   token,
			BotID:   botID,
			GuildID: guildID,
		},
	}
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
