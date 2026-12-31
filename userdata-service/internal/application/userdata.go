package application

import (
	"discord-profile/userdata-service/internal/ports"
	"log"
	"time"
)

type UserData struct {
	Repo ports.Repository
}

func NewUserDataService(repo ports.Repository) *UserData {
	return &UserData{
		Repo: repo,
	}
}

func (u *UserData) GetMyProfile(payload ports.GetMyProfilePayload) (ports.GetMyProfileResponse, error) {
	log.Println("[GET PROFILE] received request for user: ", payload.UserID)
	dbResult, err := u.Repo.GetMyProfile(payload.UserID)

	if err != nil {
		log.Println("[GET PROFILE] error getting user: ", payload.UserID, err.Error())
		result := ports.GetMyProfileResponse{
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

	result := ports.GetMyProfileResponse{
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

func (u *UserData) PutMyProfile(payload ports.PutMyProfilePayload) (ports.PutMyProfileResponse, error) {
	log.Println("[GET PROFILE] received request for user: ", payload.ID)
	request := ports.CreateProfileRequest{
		UserID:      payload.ID,
		Username:    payload.Username,
		DiscordNick: payload.Nickname,
	}

	dbResult, err := u.Repo.CreateOrUpdateNewProfile(request)

	if err != nil {
		log.Println("[PUT PROFILE] error creating profile: ", err.Error())
		result := ports.PutMyProfileResponse{
			ProfileExists: false,
			Created:       false,
		}
		return result, err
	}

	result := ports.PutMyProfileResponse{
		ProfileExists: true,
	}

	if dbResult.Updated {
		result.Created = false
		return result, nil
	}

	result.Created = true
	return result, nil
}

func (u *UserData) GetUserAvatar(payload ports.GetUserAvatarPayload) (ports.GetUserAvatarResponse, error) {
	log.Println("[GET AVATAR] received request for user: ", payload.UserID)

	dbResult, err := u.Repo.GetUserAvatar(payload.UserID)

	if err != nil {
		log.Println("[GET AVATAR] error getting avatar: ", err.Error())
		result := ports.GetUserAvatarResponse{
			AvatarURL: "",
		}
		return result, err
	}

	return ports.GetUserAvatarResponse{
		AvatarURL: dbResult.AvatarURL,
	}, nil
}

func (u *UserData) PutUserAvatar(payload ports.PutUserAvatarPayload) (ports.PutUserAvatarResponse, error) {
	log.Println("[PUT AVATAR] received request for user: ", payload.UserID)

	dbResult, err := u.Repo.CreateOrUpdateUserAvatar(ports.CreateAvatarRequest{
		UserID:    payload.UserID,
		AvatarURL: payload.AvatarURL,
	})

	if err != nil {
		log.Println("[PUT AVATAR] error syncing avatar: ", err.Error())
		result := ports.PutUserAvatarResponse{
			Error:   true,
			Updated: false,
			Created: false,
		}
		return result, err
	}

	return ports.PutUserAvatarResponse{
		Error:   false,
		Created: dbResult.Created,
		Updated: dbResult.Updated,
	}, nil
}
