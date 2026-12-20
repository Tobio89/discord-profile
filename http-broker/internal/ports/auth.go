package ports

type AuthProvider interface {
	CheckJWTValidity(string) (JWTValidationResponse, error)
	ValidateMagicLink(string) (ValidateMagicLinkResponse, error)
}

type JWTValidationResponse struct {
	Valid   bool
	UserID  string
	Message string
}

type ValidateMagicLinkResponse struct {
	UserID  string
	Message string
	JWT     string
}
