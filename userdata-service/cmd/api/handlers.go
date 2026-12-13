package main

import "log"

func (app *Config) HandleGetMyProfile(payload RPCMyProfilePayload, resp *RPCMyProfileResponse) error {
	log.Println("auth: received login request for user: ", payload.UserID)

	resp.Username = "Don't know yet"

	return nil
}

func (app *Config) HandlePutMyProfile(payload RPCCreateProfilePayload, resp *RPCCreateProfileResponse) error {
	// decide on payload for this

	// start db transaction:
	// check if this user already exists
	// if not:
	// create this user
	// we need to make sure we've waited for auth process to occur first

	resp = &RPCCreateProfileResponse{
		ProfileExists: false,
		Created:       false,
	}

	return nil
}
