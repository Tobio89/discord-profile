package adapters

import (
	"discord-profile/discord-bot/internal/ports"

	"github.com/bwmarrin/discordgo"
)

type EventsHandler struct {
	Disc ports.DiscordConnector
}

func NewEventsHandler(d ports.DiscordConnector) *EventsHandler {
	return &EventsHandler{
		Disc: d,
	}
}

func (e *EventsHandler) OnReady(s *discordgo.Session, _ *discordgo.Ready) {
	e.Disc.SendMessage("904628203430219787", "I AM HERE")
}

func (e *EventsHandler) Initialize() {
	e.Disc.RegisterOnReadyHandler(e.OnReady)
}
