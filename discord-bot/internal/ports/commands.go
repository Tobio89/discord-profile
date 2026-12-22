package ports

import (
	"time"

	"github.com/bwmarrin/discordgo"
)

type CommandHandler interface {
	Login(i *discordgo.InteractionCreate)
	Signup(i *discordgo.InteractionCreate)
	LoginSlowly(ic *discordgo.InteractionCreate, content string, ephemeral bool, delay time.Duration)
	Initialize()
}
