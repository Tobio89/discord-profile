package discord

import (
	"discord-profile/discord-bot/internal/ports"
	"fmt"

	"github.com/bwmarrin/discordgo"
)

type Adapter struct {
	session *discordgo.Session
	botID   string
	guildID string
}

// Compile-time check that *Adapter implements ports.DiscordGateway
var _ ports.DiscordGateway = (*Adapter)(nil)

func NewAdapter(token, botID, guildID string) (*Adapter, error) {
	s, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, fmt.Errorf("create discord session: %w", err)
	}
	return &Adapter{session: s, botID: botID, guildID: guildID}, nil
}

// Start wires SDK events to the handler and opens the connection.
func (a *Adapter) Start(h ports.BotHandler) error {
	a.session.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Type != discordgo.InteractionApplicationCommand || i.Member == nil || i.Member.User == nil {
			return
		}
		h.HandleCommand(ports.CommandRequest{
			Name: i.ApplicationCommandData().Name,
			User: ports.User{
				ID:          i.Member.User.ID,
				Username:    i.Member.User.Username,
				DisplayName: i.Member.DisplayName(),
				AvatarURL:   i.Member.User.AvatarURL(""),
			},
			Responder: &interactionResponder{s: s, i: i.Interaction},
		})
	})
	a.session.AddHandler(func(_ *discordgo.Session, _ *discordgo.Ready) {
		h.OnReady()
	})

	a.session.Identify.Intents = discordgo.IntentsGuildMessages |
		discordgo.IntentsAllWithoutPrivileged | discordgo.IntentMessageContent

	if err := a.session.Open(); err != nil {
		return fmt.Errorf("open Discord session: %w", err)
	}
	return nil
}

func (a *Adapter) Stop() error { return a.session.Close() }

func (a *Adapter) SendMessage(channelID, content string) error {
	_, err := a.session.ChannelMessageSend(channelID, content)
	return err
}

func (a *Adapter) RegisterCommands(defs []ports.CommandDef) error {
	for _, def := range defs {
		_, err := a.session.ApplicationCommandCreate(a.botID, a.guildID, &discordgo.ApplicationCommand{
			Name:        def.Name,
			Type:        discordgo.ChatApplicationCommand,
			Description: def.Description,
		})
		if err != nil {
			return fmt.Errorf("register command %q: %w", def.Name, err)
		}
	}
	return nil
}

func (a *Adapter) GetUserAvatar(user *discordgo.User) string {
	return user.AvatarURL("")
}

type interactionResponder struct {
	s *discordgo.Session
	i *discordgo.Interaction
}

var _ ports.Responder = (*interactionResponder)(nil)

func (r *interactionResponder) Defer(ephemeral bool) error {
	var flags discordgo.MessageFlags
	if ephemeral {
		flags = discordgo.MessageFlagsEphemeral
	}
	return r.s.InteractionRespond(r.i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: flags},
	})
}

func (r *interactionResponder) Edit(content string) error {
	_, err := r.s.InteractionResponseEdit(r.i, &discordgo.WebhookEdit{Content: &content})
	return err
}
