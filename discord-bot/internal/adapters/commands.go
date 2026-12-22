package adapters

import (
	"discord-profile/discord-bot/internal/ports"
	"log"
	"time"

	"github.com/bwmarrin/discordgo"
)

type CommandHandler struct {
	Disc ports.DiscordConnector
	RPC  ports.RPCBroker
}

func NewCommandHandler(disc ports.DiscordConnector, rpc ports.RPCBroker) *CommandHandler {
	return &CommandHandler{
		Disc: disc,
		RPC:  rpc,
	}

}

func (c *CommandHandler) Login(i *discordgo.InteractionCreate) {
	// Set response to be ephemeral and deferred
	flags := discordgo.MessageFlags(0)
	flags = discordgo.MessageFlagsEphemeral

	// Start the deferred response (waiting...)
	if err := c.Disc.RespondBasic(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: flags},
	}); err != nil {
		log.Printf("failed to send deferred response: %v", err)
		return
	}

	// Request signup using RPC
	result, err := c.RPC.Login(ports.LoginPayload{
		Username: i.Member.User.Username,
		ID:       i.Member.User.ID,
		Token:    i.Member.User.Token,
		Nickname: i.Member.DisplayName(),
	})

	var content string

	// RPC Error handling
	if err != nil || result.Error == true {
		log.Println("error while making RPC call: ", err)
		content = "Sorry, something went wrong while processing your request. Please try again later."
		if _, err := c.Disc.EditPost(i.Interaction, &discordgo.WebhookEdit{
			Content: &content,
		}); err != nil {
			log.Printf("failed to edit deferred response: %v", err)
		}
		return
	}

	// Set response content based on RPC result
	content = "Looks like you're new to the app! Use `/create-profile` to get started."
	if result.Success == true {
		content = "Here's your login link: " + result.URL
	}

	// Respond to signup interaction
	if _, err := c.Disc.EditPost(i.Interaction, &discordgo.WebhookEdit{
		Content: &content,
	}); err != nil {
		log.Printf("failed to edit deferred response: %v", err)
	}

}

func (c *CommandHandler) Signup(i *discordgo.InteractionCreate) {
	// Set response to be ephemeral and deferred
	flags := discordgo.MessageFlags(0)
	flags = discordgo.MessageFlagsEphemeral

	// Start the deferred response (waiting...)
	if err := c.Disc.RespondBasic(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: flags},
	}); err != nil {
		log.Printf("failed to send deferred response: %v", err)
		return
	}

	// Request signup using RPC
	result, err := c.RPC.Signup(ports.SignupPayload{
		Username: i.Member.User.Username,
		ID:       i.Member.User.ID,
		Token:    i.Member.User.Token,
		Nickname: i.Member.DisplayName(),
	})

	var content string

	// RPC Error handling
	if err != nil {
		log.Println("error while making RPC call: ", err)
		content = "Sorry, something went wrong while processing your request. Please try again later."
		if _, err := c.Disc.EditPost(i.Interaction, &discordgo.WebhookEdit{
			Content: &content,
		}); err != nil {
			log.Printf("failed to edit deferred response: %v", err)
		}
		return
	}

	// Set response content based on RPC result
	content = "Signup successful! You can now log in using the /login command."
	if result.AlreadyExists {
		content = "It looks like you already have an account. You can log in using the /login command."
	}

	// Respond to signup interaction
	if _, err := c.Disc.EditPost(i.Interaction, &discordgo.WebhookEdit{
		Content: &content,
	}); err != nil {
		log.Printf("failed to edit deferred response: %v", err)
	}

}

func (c *CommandHandler) LoginSlowly(i *discordgo.InteractionCreate, content string, ephemeral bool, delay time.Duration) {
	flags := discordgo.MessageFlags(0)
	if ephemeral {
		flags = discordgo.MessageFlagsEphemeral
	}

	if err := c.Disc.RespondBasic(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: flags},
	}); err != nil {
		log.Printf("failed to send deferred response: %v", err)
		return
	}

	if delay > 0 {
		time.Sleep(delay)
	}

	if _, err := c.Disc.EditPost(i.Interaction, &discordgo.WebhookEdit{
		Content: &content,
	}); err != nil {
		log.Printf("failed to edit deferred response: %v", err)
	}
}

func (c *CommandHandler) RegularCommands(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	data := i.ApplicationCommandData()
	// options := data.Options
	interactionMember := i.Member

	switch data.Name {
	case "login":
		log.Printf("user %s is trying to login via the bot", interactionMember.User.Username)
		c.Login(i)

	case "login-slowly":
		log.Printf("user %s is trying to login via the bot using deferred login", interactionMember.User.Username)
		c.LoginSlowly(i, "After waiting... here's your login link: http://localhost:5173/", true, 3*time.Second)

	case "create-profile":
		log.Printf("user %s is trying to signup via the bot", interactionMember.User.Username)
		c.Signup(i)
	}
}

func (c *CommandHandler) Initialize() {
	err := c.Disc.RegisterCommandDefinition(LoginCommand)
	if err != nil {
		log.Println("Whilst adding Login command: ", err)
	}
	err = c.Disc.RegisterCommandDefinition(LoginDeferredCommand)
	if err != nil {
		log.Println("Whilst adding Login Slowly command: ", err)
	}
	err = c.Disc.RegisterCommandDefinition(SignupCommand)
	if err != nil {
		log.Println("Whilst adding Signup command: ", err)
	}

	c.Disc.RegisterCommandHandler(c.RegularCommands)
}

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
