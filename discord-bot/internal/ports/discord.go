package ports

import "github.com/bwmarrin/discordgo"

type DiscordConnector interface {
	RegisterCommandDefinition(*discordgo.ApplicationCommand) error
	RegisterCommandHandler(func(s *discordgo.Session, m *discordgo.InteractionCreate)) error
	RegisterOnReadyHandler(func(s *discordgo.Session, _ *discordgo.Ready)) error
	RespondBasic(*discordgo.Interaction, *discordgo.InteractionResponse) error
	EditPost(*discordgo.Interaction, *discordgo.WebhookEdit) (*discordgo.Message, error)
	SendMessage(channel string, content string)
	Start()
}

type ServerID struct {
	Guild string
	Bot   string
}
