package userdata

import (
	"discord-profile/userdata-service/data"
	"log"
	"time"
)

type UserDataProvider interface {
	GetMyProfile(payload GetMyProfilePayload) (GetMyProfileResponse, error)
	PutMyProfile(payload PutMyProfilePayload) (PutMyProfileResponse, error)
}

type UserData struct {
	Repo data.Repository
}

func NewUserDataService(repo data.Repository) *UserData {
	return &UserData{
		Repo: repo,
	}
}

type GetMyProfilePayload struct {
	UserID string
}

type GetMyProfileResponse struct {
	Error       bool
	UserID      string
	Username    string
	DiscordNick string
	Location    string
	AboutMe     string
	UpdatedAt   time.Time
}

type PutMyProfilePayload struct {
	Username string
	ID       string
	Nickname string
}

type PutMyProfileResponse struct {
	ProfileExists bool
	Created       bool
}

func (u *UserData) GetMyProfile(payload GetMyProfilePayload) (GetMyProfileResponse, error) {
	log.Println("[GET PROFILE] received request for user: ", payload.UserID)
	dbResult, err := u.Repo.GetMyProfile(payload.UserID)

	if err != nil {
		log.Println("[GET PROFILE] error getting user: ", payload.UserID, err.Error())
		result := GetMyProfileResponse{
			Error:       true,
			UserID:      "",
			Username:    "",
			DiscordNick: "",
			Location:    "",
			AboutMe:     "",
			UpdatedAt:   time.Now(),
		}
		return result, err
	}

	result := GetMyProfileResponse{
		Error:       true,
		UserID:      dbResult.UserID,
		Username:    dbResult.Username,
		DiscordNick: dbResult.DiscordNick,
		Location:    dbResult.Location,
		AboutMe:     dbResult.AboutMe,
		UpdatedAt:   dbResult.UpdatedAt,
	}

	return result, nil

}
func (u *UserData) PutMyProfile(payload PutMyProfilePayload) (PutMyProfileResponse, error) {
	log.Println("[GET PROFILE] received request for user: ", payload.ID)
	request := data.CreateProfileRequest{
		UserID:      payload.ID,
		Username:    payload.Username,
		DiscordNick: payload.Nickname,
	}

	dbResult, err := u.Repo.CreateOrUpdateNewProfile(request)

	if err != nil {
		log.Println("[PUT PROFILE] error creating profile: ", err.Error())
		result := PutMyProfileResponse{
			ProfileExists: false,
			Created:       false,
		}
		return result, err
	}

	result := PutMyProfileResponse{
		ProfileExists: true,
	}

	if dbResult.Updated {
		result.Created = false
		return result, nil
	}

	result.Created = true
	return result, nil
}
