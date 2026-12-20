package ports

import "time"

type UserdataProvider interface {
	GetMyProfile(string) (GetProfileResponse, error)
}

type GetProfileResponse struct {
	Error       bool
	UserID      string
	Username    string
	DiscordNick string
	Location    string
	AboutMe     string
	UpdatedAt   time.Time
}
