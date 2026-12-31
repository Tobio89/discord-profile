package rpccontracts

import "time"

type Payload struct {
	User string
}

type LoginPayload struct {
	Username  string
	ID        string
	Token     string
	Nickname  string
	AvatarURL string
}

type LoginResponse struct {
	Success bool
	Error   bool
	URL     string
	Message string
}

type LoginAndProfileCreationResponse struct {
	Success        bool
	Error          bool
	URL            string
	Message        string
	ProfileExists  bool
	ProfileCreated bool
}

type SignupPayload struct {
	Username string
	ID       string
	Token    string
	Nickname string
}

type SignupResponse struct {
	AlreadyExists bool
	Message       string
}

type SignupAndProfileCreationResponse struct {
	AlreadyExists  bool
	Message        string
	ProfileExists  bool
	ProfileCreated bool
}

type TokenCheckPayload struct {
	Token string
}

type TokenCheckResponse struct {
	UserID  string
	Message string
	JWT     string
}

type JWTValidationPayload struct {
	Token string
}

type JWTValidationResponse struct {
	Valid   bool
	UserID  string
	Message string
}

type CreateProfilePayload struct {
	Username string
	ID       string
	Nickname string
}

type CreateProfileResponse struct {
	// Profile was successfully retrieved
	ProfileExists bool
	// Profile was created during this action
	Created bool
}

type UserMyProfilePayload struct {
	UserID string
}

type UserMyProfileResponse struct {
	Error       bool
	UserID      string
	Username    string
	DiscordNick string
	Location    string
	AboutMe     string
	UpdatedAt   time.Time
}

type UserGetAvatarPayload struct {
	UserID string
}

type UserGetAvatarResponse struct {
	Error     bool
	AvatarURL string
}

type UserSyncAvatarPayload struct {
	UserID    string
	AvatarURL string
}

type UserSyncAvatarResponse struct {
	Error   bool
	Created bool
	Updated bool
}
