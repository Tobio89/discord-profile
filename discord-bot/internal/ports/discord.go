package ports

import "github.com/bwmarrin/discordgo"

type DiscordConnector interface {
	RegisterCommand(ServerID, *discordgo.ApplicationCommand) error
	RegisterHandler(func(s *discordgo.Session, m *discordgo.IntegrationCreate)) error
	RespondBasic(*discordgo.Interaction, *discordgo.InteractionResponse) error
	EditPost(*discordgo.Interaction, *discordgo.WebhookEdit) (*discordgo.Message, error)
}

type ServerID struct {
	Guild string
	Bot   string
}
