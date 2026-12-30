package application

import (
	"discord-profile/discord-bot/internal/ports"
	"log"
)

// Commands lists the commands the bot offers.
var Commands = []ports.CommandDef{
	{Name: "login", Description: "Login to the profile page via the bot"},
	{Name: "create-profile", Description: "Signup for the profile page via the bot"},
}

const (
	msgError         = "Sorry, something went wrong while processing your request. Please try again later."
	msgNewUser       = "Looks like you're new to the app! Use `/create-profile` to get started."
	msgLoginLink     = "Here's your login link: "
	msgAlreadyExists = "It looks like you already have an account. You can log in using the /login command."
	msgSignupOK      = "Signup successful! You can now log in using the /login command."
	msgReady         = "I AM HERE"
)

type BotService struct {
	disc            ports.DiscordGateway
	rpc             ports.RPCBroker
	announceChannel string
}

var _ ports.BotHandler = (*BotService)(nil)

func NewBotService(d ports.DiscordGateway, r ports.RPCBroker, announceChannel string) *BotService {
	return &BotService{disc: d, rpc: r, announceChannel: announceChannel}
}

func (s *BotService) OnReady() {
	if s.announceChannel == "" {
		log.Println("announce channel is not configured; skipping ready announcement")
		return
	}
	if err := s.disc.SendMessage(s.announceChannel, msgReady); err != nil {
		log.Printf("failed to send ready announcement: %v", err)
	}
}

func (s *BotService) HandleCommand(req ports.CommandRequest) {
	switch req.Name {
	case "login":
		s.login(req)
	case "create-profile":
		s.signup(req)
	}
}

func (s *BotService) login(req ports.CommandRequest) {
	log.Printf("user %s is trying to login via the bot", req.User.Username)
	if err := req.Responder.Defer(true); err != nil {
		log.Printf("failed to send deferred response: %v", err)
		return
	}

	res, err := s.rpc.Login(ports.LoginPayload{
		Username:  req.User.Username,
		ID:        req.User.ID,
		Nickname:  req.User.DisplayName,
		AvatarURL: req.User.AvatarURL,
	})
	if err != nil || res.Error {
		log.Printf("login RPC failed: err=%v resError=%v", err, res.Error)
		s.edit(req, msgError)
		return
	}

	if res.Success {
		s.edit(req, msgLoginLink+res.URL)
		return
	}
	s.edit(req, msgNewUser)
}

func (s *BotService) signup(req ports.CommandRequest) {
	log.Printf("user %s is trying to signup via the bot", req.User.Username)
	if err := req.Responder.Defer(true); err != nil {
		log.Printf("failed to send deferred response: %v", err)
		return
	}

	res, err := s.rpc.Signup(ports.SignupPayload{
		Username: req.User.Username,
		ID:       req.User.ID,
		Nickname: req.User.DisplayName,
	})
	if err != nil {
		log.Printf("signup RPC failed: %v", err)
		s.edit(req, msgError)
		return
	}

	if res.AlreadyExists {
		s.edit(req, msgAlreadyExists)
		return
	}
	s.edit(req, msgSignupOK)
}

func (s *BotService) edit(req ports.CommandRequest, content string) {
	if err := req.Responder.Edit(content); err != nil {
		log.Printf("failed to edit deferred response: %v", err)
	}
}
