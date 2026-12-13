package main

import (
	"discord-profile/userdata-service/data"
	"log"
	"time"
)

func (app *Config) HandleGetMyProfile(payload RPCMyProfilePayload, resp *RPCMyProfileResponse) error {
	log.Println("[GET PROFILE] received request for user: ", payload.UserID)

	dbResult, err := app.Repo.GetMyProfile(payload.UserID)

	if err != nil {
		log.Println("[GET PROFILE] error getting user: ", payload.UserID, err.Error())
		*resp = RPCMyProfileResponse{
			Error:       true,
			UserID:      "",
			Username:    "",
			DiscordNick: "",
			Location:    "",
			AboutMe:     "",
			UpdatedAt:   time.Now(),
		}
		return err
	}

	*resp = RPCMyProfileResponse{
		Error:       true,
		UserID:      dbResult.UserID,
		Username:    dbResult.Username,
		DiscordNick: dbResult.DiscordNick,
		Location:    dbResult.Location,
		AboutMe:     dbResult.AboutMe,
		UpdatedAt:   dbResult.UpdatedAt,
	}

	return nil
}

func (app *Config) HandlePutMyProfile(payload RPCCreateProfilePayload, resp *RPCCreateProfileResponse) error {
	log.Println("[PUT PROFILE] received request for user: ", payload.Username)
	request := data.CreateProfileRequest{
		UserID:      payload.ID,
		Username:    payload.Username,
		DiscordNick: payload.Nickname,
	}

	dbResult, err := app.Repo.CreateOrUpdateNewProfile(request)

	if err != nil {
		*resp = RPCCreateProfileResponse{
			ProfileExists: false,
			Created:       false,
		}
		log.Println("[PUT PROFILE] error creating profile: ", err.Error())
		return err
	}

	if dbResult.Updated {
		*resp = RPCCreateProfileResponse{
			ProfileExists: true,
			Created:       false,
		}
	} else {
		*resp = RPCCreateProfileResponse{
			ProfileExists: true,
			Created:       true,
		}
	}

	return nil
}
