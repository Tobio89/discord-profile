package main

import "log"

func (app *Config) HandleGetMyProfile(payload RPCMyProfilePayload, resp *RPCMyProfileResponse) error {
	log.Println("auth: received login request for user: ", payload.UserID)

	resp.Username = "Don't know yet"

	return nil
}
