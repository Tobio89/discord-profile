package ports

type UserdataGateway interface {
	SyncProfile(request NewProfileRequest) (NewProfileResponse, error)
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
