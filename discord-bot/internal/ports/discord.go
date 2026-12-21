package ports

import "github.com/bwmarrin/discordgo"

type DiscordConnector interface {
	RespondBasic(*discordgo.Interaction, *discordgo.InteractionResponse) error
	EditPost(*discordgo.Interaction, *discordgo.WebhookEdit) (*discordgo.Message, error)
}
