package discord

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

func (d *DiscordConnection) onReady(s *discordgo.Session, _ *discordgo.Ready) {
	if d.announceChannelID == "" {
		log.Println("ANNOUNCE_CHANNEL_ID is not configured; skipping ready announcement")
		return
	}

	if err := d.SendMessage(d.announceChannelID, "I AM HERE"); err != nil {
		log.Printf("failed to send ready announcement: %v", err)
	}
}

func (d *DiscordConnection) registerEvents() error {
	return d.RegisterOnReadyHandler(d.onReady)
}
