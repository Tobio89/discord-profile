package ports

// User is the chat user as the core sees it.
type User struct {
	ID          string
	Username    string
	DisplayName string
	AvatarURL   string
}

// Responder replies to one specific interaction. The adapter binds it to the
// underlying SDK object, so the core never touches that object.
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

// BotHandler is the inbound (driving) port. The Discord adapter calls it.
type BotHandler interface {
	HandleCommand(CommandRequest)
	OnReady()
}

// DiscordGateway is the outbound (driven) port. The core calls it.
type DiscordGateway interface {
	SendMessage(channelID, content string) error
	RegisterCommands([]CommandDef) error
}
