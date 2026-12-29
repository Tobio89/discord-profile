# discord-bot: Hexagonal Refactor Guide

Goal: only `internal/adapters/discord.go` imports discordgo. `ports`, `application` and `cmd/api/main.go` do not.

## Assessment of the current state

**Partial compliance.** The folder layout is right (`ports`, `adapters`, `application`, `cmd` as composition root). The dependency direction is not, because discordgo leaks into every layer.

**What works**
- `RPCBroker` is the clean example. `ports/rpc.go` defines the port with plain Go types, `adapters/rpc.go` implements it, and `CommandHandler` depends only on the interface.
- `main.go` does the wiring and the adapters take their dependencies by interface.

**Where it breaks**
1. **Ports import discordgo.** `ports/discord.go`, `commands.go` and `events.go` use `*discordgo.Interaction`, `InteractionCreate`, `Session`, `Ready`, `WebhookEdit` and `ApplicationCommand`. A port that names the vendor SDK isn't an abstraction, so you couldn't swap or fake Discord.
2. **The application layer is the Discord adapter.** `application/discord-bot.go` holds a `*discordgo.Session`, sets intents, opens and closes the session, and has `CreateSession`. All of that is adapter work.
3. **Command logic lives in an adapter.** `adapters/commands.go` holds the use-case logic: login and signup flow, user-facing messages, and the RPC call. It also builds discordgo responses directly. The logic should be in `application`, and the adapter should only translate.
4. **Driving and driven ports are mixed.** `CommandHandler` and `EventsHandler` in `ports` are implemented by adapters, but the application consumes them. Inbound (Discord to app) and outbound (app to Discord, RPC) need to be separate interfaces.
5. **`ports.CommandHandler` is incomplete.** It omits `RegularCommands`, so the real handler is passed to discordgo as a function value.
6. **Smaller items**
   - `main.go` has an unused `var bot *discordgo.Session` and an unused `App` struct.
   - The channel ID `"904628203430219787"` is hardcoded in `events.go`.
   - `rpc/rpc.go` looks like dead code that the `adapters/rpc.go` adapter replaced.
   - `LoginPayload.Token` is filled from `User.Token`, which is the bot's token field and is almost certainly empty for users.
   - `LoginSlowly` looks like a debug command.
   - `result.Error == true` can be simplified.

## Steps

Work on a branch and commit at the end of each step. The build breaks after step 2 and compiles again at step 6.

All paths below are relative to `discord-bot/`.

### Step 0: Baseline
```sh
cd discord-bot
git switch -c refactor/hexagonal-discord
go build ./...
```

### Step 1: Define the new ports
These are plain Go types with no SDK imports.

Delete `ports/commands.go` and `ports/events.go`. Replace `ports/discord.go` with:

```go
package ports

// User is the Discord user as the application sees it.
type User struct {
	ID          string
	Username    string
	DisplayName string
}

// Responder replies to one specific interaction. The adapter binds it to the
// underlying SDK object, so the application never touches that object.
type Responder interface {
	Defer(ephemeral bool) error
	Edit(content string) error
}

type CommandRequest struct {
	Name      string
	User      User
	Responder Responder
}

type CommandDef struct {
	Name        string
	Description string
}

// BotHandler is the driving (inbound) port. The Discord adapter calls it.
type BotHandler interface {
	HandleCommand(CommandRequest)
	OnReady()
}

// DiscordGateway is the driven (outbound) port. The application calls it.
type DiscordGateway interface {
	SendMessage(channelID, content string) error
	RegisterCommands([]CommandDef) error
}
```

`ports/rpc.go` stays as it is.

### Step 2: Move the use-case logic into `application`
Delete `application/discord-bot.go`. Create `application/bot.go`:

```go
package application

import (
	"discord-profile/discord-bot/internal/ports"
	"log"
)

var Commands = []ports.CommandDef{
	{Name: "login", Description: "Login to the profile page via the bot"},
	{Name: "create-profile", Description: "Signup for the profile page via the bot"},
}

const errMsg = "Sorry, something went wrong while processing your request. Please try again later."

type BotService struct {
	disc            ports.DiscordGateway
	rpc             ports.RPCBroker
	announceChannel string
}

func NewBotService(d ports.DiscordGateway, r ports.RPCBroker, announceChannel string) *BotService {
	return &BotService{disc: d, rpc: r, announceChannel: announceChannel}
}

func (s *BotService) OnReady() {
	if s.announceChannel == "" {
		return
	}
	if err := s.disc.SendMessage(s.announceChannel, "I AM HERE"); err != nil {
		log.Println("failed to announce ready: ", err)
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
	if err := req.Responder.Defer(true); err != nil {
		log.Printf("failed to send deferred response: %v", err)
		return
	}

	res, err := s.rpc.Login(ports.LoginPayload{
		Username: req.User.Username,
		ID:       req.User.ID,
		Nickname: req.User.DisplayName,
	})
	if err != nil || res.Error {
		log.Println("error while making RPC call: ", err)
		s.edit(req, errMsg)
		return
	}

	content := "Looks like you're new to the app! Use `/create-profile` to get started."
	if res.Success {
		content = "Here's your login link: " + res.URL
	}
	s.edit(req, content)
}

func (s *BotService) signup(req ports.CommandRequest) {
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
		log.Println("error while making RPC call: ", err)
		s.edit(req, errMsg)
		return
	}

	content := "Signup successful! You can now log in using the /login command."
	if res.AlreadyExists {
		content = "It looks like you already have an account. You can log in using the /login command."
	}
	s.edit(req, content)
}

func (s *BotService) edit(req ports.CommandRequest, content string) {
	if err := req.Responder.Edit(content); err != nil {
		log.Printf("failed to edit deferred response: %v", err)
	}
}
```

Two decisions are baked in here:
- `login-slowly` is dropped. Keep it if you want it.
- `Token: i.Member.User.Token` is dropped. That field is the bot's auth field, not a user credential. Check that nothing in auth-service reads `Token`.

### Step 3: Rewrite the Discord adapter
Delete `adapters/commands.go` and `adapters/events.go`. Replace `adapters/discord.go`:

```go
package adapters

import (
	"discord-profile/discord-bot/internal/ports"
	"fmt"

	"github.com/bwmarrin/discordgo"
)

type DiscordAdapter struct {
	session *discordgo.Session
	botID   string
	guildID string
}

var _ ports.DiscordGateway = (*DiscordAdapter)(nil)

func NewDiscordAdapter(token, botID, guildID string) (*DiscordAdapter, error) {
	s, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, fmt.Errorf("create discord session: %w", err)
	}
	return &DiscordAdapter{session: s, botID: botID, guildID: guildID}, nil
}

// Start wires the SDK events to the handler and opens the connection.
func (d *DiscordAdapter) Start(h ports.BotHandler) error {
	d.session.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Type != discordgo.InteractionApplicationCommand || i.Member == nil || i.Member.User == nil {
			return
		}
		h.HandleCommand(ports.CommandRequest{
			Name: i.ApplicationCommandData().Name,
			User: ports.User{
				ID:          i.Member.User.ID,
				Username:    i.Member.User.Username,
				DisplayName: i.Member.DisplayName(),
			},
			Responder: &interactionResponder{s: s, i: i.Interaction},
		})
	})
	d.session.AddHandler(func(_ *discordgo.Session, _ *discordgo.Ready) {
		h.OnReady()
	})

	d.session.Identify.Intents = discordgo.IntentsGuildMessages |
		discordgo.IntentsAllWithoutPrivileged | discordgo.IntentMessageContent

	return d.session.Open()
}

func (d *DiscordAdapter) Stop() error { return d.session.Close() }

func (d *DiscordAdapter) SendMessage(channelID, content string) error {
	_, err := d.session.ChannelMessageSend(channelID, content)
	return err
}

func (d *DiscordAdapter) RegisterCommands(defs []ports.CommandDef) error {
	for _, def := range defs {
		_, err := d.session.ApplicationCommandCreate(d.botID, d.guildID, &discordgo.ApplicationCommand{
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

type interactionResponder struct {
	s *discordgo.Session
	i *discordgo.Interaction
}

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
```

`adapters/rpc.go` is unchanged.

### Step 4: Config
Add `AnnounceChannelID string` to `config.Config`. Read it from a new env var, `ANNOUNCE_CHANNEL_ID`, so the hardcoded ID is gone. Add that var to `dev.env` and to docker-compose if you use it there.

### Step 5: Rewrite `cmd/api/main.go`
This is the only place where the pieces are wired together.

```go
package main

import (
	"discord-profile/discord-bot/config"
	"discord-profile/discord-bot/internal/adapters"
	"discord-profile/discord-bot/internal/application"
	rpcProvider "discord-profile/lib/rpc-provider"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func init() {
	if os.Getenv("BOT_TOKEN") == "" {
		if err := godotenv.Load("dev.env"); err != nil {
			log.Panic("could not load envs")
		}
	}
}

func main() {
	log.Println("# discord bot")

	cfg := config.Config{
		Token:             os.Getenv("BOT_TOKEN"),
		BotID:             os.Getenv("BOT_ID"),
		GuildID:           os.Getenv("GUILD_ID"),
		AnnounceChannelID: os.Getenv("ANNOUNCE_CHANNEL_ID"),
	}

	disc, err := adapters.NewDiscordAdapter(cfg.Token, cfg.BotID, cfg.GuildID)
	if err != nil {
		log.Fatal(err)
	}
	rpc := adapters.NewRPCBroker(rpcProvider.NewRPCProvider("rpc-broker:5001"))

	svc := application.NewBotService(disc, rpc, cfg.AnnounceChannelID)

	if err := disc.RegisterCommands(application.Commands); err != nil {
		log.Println("registering commands: ", err)
	}
	if err := disc.Start(svc); err != nil {
		log.Fatal(err)
	}
	defer disc.Stop()

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM)
	<-sc
	log.Println("discord bot shutting down")
}
```

### Step 6: Clean up and verify
```sh
git rm rpc/rpc.go    # only if nothing imports it
gofmt -l . ; go build ./... && go vet ./...
grep -rn discordgo --include='*.go' . | grep -v internal/adapters/discord.go   # expect no output
```

Then run the bot and try `/login` and `/create-profile` in your guild.

### Step 7 (optional): A first unit test
In `application/bot_test.go`, write a fake `Responder` that records calls, a fake `RPCBroker` and a fake `DiscordGateway`. Then test the following:
- `HandleCommand` with `login` when the RPC succeeds sends the login URL.
- The same call when the RPC errors sends the error message.
- `create-profile` with `AlreadyExists` sends the "already have an account" message.
