package ports

import "time"

type Repository interface {
	GetUserByDiscordID(discordID string) (*DiscordUser, error)
	InsertDiscordUser(discordUser DiscordUser) (int, error)
	ReplaceMagicLinkForUser(magicLink MagicLink) (int64, error)
	ConsumeMagicLink(tokenHash string) (string, error)
}

type DiscordUser struct {
	ID            int       `json:"id"`
	DiscordUserID string    `json:"discord_user_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type MagicLink struct {
	ID            int64     `json:"id"`
	DiscordUserID string    `json:"discord_user_id"`
	TokenHash     string    `json:"token_hash"`
	ExpiresAt     time.Time `json:"expires_at"`
	CreatedAt     time.Time `json:"created_at"`
}
