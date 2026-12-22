package ports

import "github.com/bwmarrin/discordgo"

type EventsHandler interface {
	Initialize()
	OnReady(*discordgo.Session, *discordgo.Ready)
}
