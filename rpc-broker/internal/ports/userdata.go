package ports

/*
This port provides actions to the main app, which will be forwarded to userdata-service
*/
type UserdataGateway interface {
	SyncProfile(request NewProfileRequest) (NewProfileResponse, error)
	SyncAvatar(userID, avatarURL string) (SyncAvatarResponse, error)
}

type NewProfileRequest struct {
	Username string
	ID       string
	Nickname string
}

type NewProfileResponse struct {
	ProfileExists bool
	Created       bool
}

type SyncAvatarResponse struct {
	Error   bool
	Created bool
	Updated bool
}
