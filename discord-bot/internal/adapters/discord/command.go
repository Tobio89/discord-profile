package discord

import (
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
)

var LoginCommand = &discordgo.ApplicationCommand{
	Name:        "login",
	Type:        discordgo.ChatApplicationCommand,
	Description: "Login to the profile page via the bot",
}

var LoginDeferredCommand = &discordgo.ApplicationCommand{
	Name:        "login-slowly",
	Type:        discordgo.ChatApplicationCommand,
	Description: "Login to the profile page via the bot",
}

var SignupCommand = &discordgo.ApplicationCommand{
	Name:        "create-profile",
	Type:        discordgo.ChatApplicationCommand,
	Description: "Signup for the profile page via the bot",
}

func (d *DiscordConnection) beginDeferredInteraction(i *discordgo.InteractionCreate) error {
	// Set response to be ephemeral and deferred
	flags := discordgo.MessageFlags(0)
	flags = discordgo.MessageFlagsEphemeral

	// Start the deferred response (waiting...)
	return d.RespondBasic(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: flags},
	})
}

func (d *DiscordConnection) completeDeferredInteraction(i *discordgo.InteractionCreate, content string) error {
	// Respond to signup interaction
	_, err := d.EditPost(i.Interaction, &discordgo.WebhookEdit{
		Content: &content,
	})
	return err
}

func (d *DiscordConnection) regularCommands(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	data := i.ApplicationCommandData()
	// options := data.Options
	interactionMember := i.Member

	switch data.Name {
	case "login":
		log.Printf("user %s is trying to login via the bot", interactionMember.User.Username)
		err := d.beginDeferredInteraction(i)
		if err != nil {
			log.Printf("failed to send deferred response: %v", err)
			return
		}
		msgContent := d.Auth.Login(
			i.Member.User.Username,
			i.Member.User.ID,
			i.Member.User.Token,
			i.Member.DisplayName(),
		)
		err = d.completeDeferredInteraction(i, msgContent)
		if err != nil {
			log.Printf("failed to edit message: %v", err)
			return
		}

	case "create-profile":
		log.Printf("user %s is trying to signup via the bot", interactionMember.User.Username)
		err := d.beginDeferredInteraction(i)
		if err != nil {
			log.Printf("failed to send deferred response: %v", err)
			return
		}
		msgContent := d.Auth.Signup(
			i.Member.User.Username,
			i.Member.User.ID,
			i.Member.User.Token,
			i.Member.DisplayName(),
		)
		err = d.completeDeferredInteraction(i, msgContent)
		if err != nil {
			log.Printf("failed to edit message: %v", err)
			return
		}

	}
}

func (d *DiscordConnection) registerCommands() error {
	if err := d.RegisterCommandDefinition(LoginCommand); err != nil {
		return fmt.Errorf("register login command: %w", err)
	}
	if err := d.RegisterCommandDefinition(SignupCommand); err != nil {
		return fmt.Errorf("register signup command: %w", err)
	}

	return d.RegisterCommandHandler(d.regularCommands)
}
