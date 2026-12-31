package ports

/*
This port provides the actions that an external service can request from this app.
*/

type BrokerService interface {
	Login(username, id, token, nickname, avatarURL string) (LoginResult, error)
	Signup(username, id, token, nickname string) (SignupResult, error)
}

type LoginResult struct {
	Success        bool
	Error          bool
	URL            string
	Message        string
	ProfileExists  bool
	ProfileCreated bool
	AvatarUpdated  bool
}

type SignupResult struct {
	AlreadyExists  bool
	Message        string
	ProfileExists  bool
	ProfileCreated bool
}
