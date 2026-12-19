package ports

type AuthProvider interface {
	DoLogin(payload LoginPayload) (LoginResponse, error)
	DoSignup(payload SignupPayload) (SignupResponse, error)
	DoLoginTokenCheck(payload TokenCheckPayload) (TokenCheckResponse, error)
	DoJWTValidation(payload JWTValidationPayload) (JWTValidationResponse, error)
}

type LoginPayload struct {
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
