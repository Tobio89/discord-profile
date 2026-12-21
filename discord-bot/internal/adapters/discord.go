package adapters

import "github.com/bwmarrin/discordgo"

type DiscordConnection struct {
	Bot *discordgo.Session
}

func (d *DiscordConnection) RespondBasic(i *discordgo.Interaction, resp *discordgo.InteractionResponse) error {
	return d.Bot.InteractionRespond(i, resp)
}
func (d *DiscordConnection) EditPost(i *discordgo.Interaction, edit *discordgo.WebhookEdit) (*discordgo.Message, error) {
	return d.Bot.InteractionResponseEdit(i, edit)
}
