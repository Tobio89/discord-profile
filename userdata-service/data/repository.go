package data

type Repository interface {
	CreateOrUpdateNewProfile(newProfile CreateProfileRequest) (CreateProfileResult, error)
}
