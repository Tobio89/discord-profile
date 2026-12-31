package ports

import "time"

type UserDataProvider interface {
	GetMyProfile(payload GetMyProfilePayload) (GetMyProfileResponse, error)
	PutMyProfile(payload PutMyProfilePayload) (PutMyProfileResponse, error)
	GetUserAvatar(payload GetUserAvatarPayload) (GetUserAvatarResponse, error)
	PutUserAvatar(payload PutUserAvatarPayload) (PutUserAvatarResponse, error)
}

type GetMyProfilePayload struct {
	UserID string
}

type GetMyProfileResponse struct {
	Error       bool
	UserID      string
	Username    string
	DiscordNick string
	Location    string
	AboutMe     string
	UpdatedAt   time.Time
}

type PutMyProfilePayload struct {
	Username string
	ID       string
	Nickname string
}

type PutMyProfileResponse struct {
	ProfileExists bool
	Created       bool
}

type GetUserAvatarPayload struct {
	UserID string
}

type GetUserAvatarResponse struct {
	AvatarURL string
}
type PutUserAvatarPayload struct {
	UserID    string
	AvatarURL string
}

type PutUserAvatarResponse struct {
	Error   bool
	Created bool
	Updated bool
}
