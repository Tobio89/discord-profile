package ports

type MagicLinkProducer interface {
	IssueToken() (IssuedToken, error)
	HashTokenBytes(tokenBytes []byte) string
	DecodeToken(rawToken string) ([]byte, error)
}

type IssuedToken struct {
	RawToken  string
	TokenHash string
}
