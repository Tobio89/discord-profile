package ports

type BrokerService interface {
	CheckJWTValidity(string) (JWTValidationResponse, error)
	ValidateMagicLink(string) (ValidateMagicLinkResponse, error)
	GetMyProfile(string) (GetProfileResponse, error)
}
