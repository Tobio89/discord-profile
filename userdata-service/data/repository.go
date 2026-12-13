package data

type Repository interface {
	CreateOrUpdateNewProfile(newProfile CreateProfileRequest) (CreateProfileResult, error)
	GetMyProfile(userID string) (Profile, error)
}
