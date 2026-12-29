package ports

import "time"

type Repository interface {
	CreateOrUpdateNewProfile(newProfile CreateProfileRequest) (CreateProfileResult, error)
	GetMyProfile(userID string) (Profile, error)
}

type Profile struct {
	UserID      string    `json:"user_id"`
	Username    string    `json:"username"`
	DiscordNick string    `json:"discord_nick"`
	Location    string    `json:"location"`
	AboutMe     string    `json:"about_me"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateProfileRequest struct {
	UserID      string
	Username    string
	DiscordNick string
}

type CreateProfileResult struct {
	Created bool
	Updated bool
}
