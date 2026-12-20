package httpAdaptor

import (
	"discord-profile/http-broker/internal/application"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type HttpHandler struct {
	Broker application.BrokerService
}

type HttpResponse struct {
	Error   bool   `json:"error"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type GetProfileResponse struct {
	Error       bool      `json:"error"`
	UserID      string    `json:"user_id"`
	Username    string    `json:"username"`
	DiscordNick string    `json:"discord_nick"`
	Location    string    `json:"location"`
	AboutMe     string    `json:"about_me"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewHttpHandler(b application.BrokerService) *HttpHandler {
	return &HttpHandler{
		Broker: b,
	}
}

func (h *HttpHandler) getCookieJWT(r *http.Request) (string, error) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return "", err
	}

	jwt := cookie.Value
	if jwt == "" {
		return "", fmt.Errorf("Session cookie is empty")
	}

	return jwt, nil
}

func (h *HttpHandler) GetCheckJWT(w http.ResponseWriter, r *http.Request) {
	jwt, err := h.getCookieJWT(r)

	if err != nil {
		log.Println("While validating user token, ", err)

		h.writeJSON(w, http.StatusInternalServerError, HttpResponse{
			Error:   true,
			Message: "JWT validation failed",
		})

		return
	}

	response, err := h.Broker.CheckJWTValidity(jwt)
	if err != nil {
		log.Println("While validating user token, ", err)

		h.writeJSON(w, http.StatusUnauthorized, HttpResponse{
			Error:   true,
			Message: "JWT validation failed",
			Data:    response,
		})
		return
	}

	if !response.Valid {
		h.writeJSON(w, http.StatusUnauthorized, HttpResponse{
			Error:   false,
			Message: "JWT validation failed",
			Data:    response,
		})
		return
	}

	h.writeJSON(w, http.StatusOK, HttpResponse{
		Error:   false,
		Message: "JWT is valid",
		Data:    response,
	})
}

func (h *HttpHandler) PostValidateMagicLink(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	if token == "" {
		h.writeJSON(w, http.StatusBadRequest, HttpResponse{
			Error:   true,
			Message: "magiclink missing",
		})
		return
	}

	response, err := h.Broker.ValidateMagicLink(token)
	if err != nil {
		h.writeJSON(w, http.StatusInternalServerError, HttpResponse{
			Error:   true,
			Message: "error validating token",
		})
		return
	}

	if response.UserID == "" {
		h.writeJSON(w, http.StatusBadRequest, HttpResponse{
			Error:   true,
			Message: "token is invalid",
			Data:    response,
		})
		return
	}

	data := struct {
		UserID string `json:"user_id"`
		JWT    string `json:"jwt"`
	}{
		UserID: response.UserID,
		JWT:    response.JWT,
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    response.JWT,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // dev only; true in HTTPS/prod
		SameSite: http.SameSiteLaxMode,
		MaxAge:   60 * 60 * 24,
	})

	h.writeJSON(w, http.StatusOK, HttpResponse{
		Error:   false,
		Message: "validation successful",
		Data:    data,
	})
}

func (h *HttpHandler) GetMyProfile(w http.ResponseWriter, r *http.Request) {
	jwt, err := h.getCookieJWT(r)

	if err != nil {
		log.Println("While validating user token, ", err)

		h.writeJSON(w, http.StatusInternalServerError, HttpResponse{
			Error:   true,
			Message: "JWT validation failed",
		})

		return
	}

	response, err := h.Broker.GetMyProfile(jwt)
	if err != nil {
		log.Println("While validating user token, ", err)

		h.writeJSON(w, http.StatusUnauthorized, HttpResponse{
			Error:   true,
			Message: "JWT validation failed",
		})
		return
	}

	if response.Error {
		log.Println("While fetching user profile, ", err)
		h.writeJSON(w, http.StatusInternalServerError, HttpResponse{
			Error:   true,
			Message: "Failed to get profile",
		})
		return
	}

	profileJson := GetProfileResponse{
		Error:       response.Error,
		UserID:      response.UserID,
		Username:    response.Username,
		DiscordNick: response.DiscordNick,
		Location:    response.Location,
		AboutMe:     response.AboutMe,
		UpdatedAt:   response.UpdatedAt,
	}

	h.writeJSON(w, http.StatusOK, HttpResponse{
		Error:   false,
		Message: "Got profile successfully",
		Data:    profileJson,
	})

}

func (h *HttpHandler) GetRoot(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, HttpResponse{
		Error:   false,
		Message: "Welcome to the profile broker API",
	})
}
