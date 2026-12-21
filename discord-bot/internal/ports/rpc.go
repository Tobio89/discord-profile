package ports

type RPCBroker interface {
	Login(LoginPayload) (LoginResponse, error)
	Signup(SignupPayload) (SignupResponse, error)
}

type LoginPayload struct {
	Username string
	ID       string
	Token    string
	Nickname string
}

type LoginResponse struct {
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
	AlreadyExists  bool
	Message        string
	ProfileExists  bool
	ProfileCreated bool
}
