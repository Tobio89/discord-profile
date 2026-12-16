package ports

type AuthGateway interface {
	Login(request LoginRequest) (LoginResponse, error)
	Signup(request SignupRequest) (SignupResponse, error)
	ValidateToken(request ValidateRequest) (ValidateResponse, error)
}

type LoginRequest struct {
	Username string
	ID       string
	Token    string
	Nickname string
}

type LoginResponse struct {
	Success bool
	Error   bool
	URL     string
	Message string
}

type SignupRequest struct {
	Username string
	ID       string
	Token    string
	Nickname string
}

type SignupResponse struct {
	AlreadyExists bool
	Message       string
}

type ValidateRequest struct {
	RawToken string
}

type ValidateResponse struct {
	Valid   bool
	UserID  string
	Message string
}
