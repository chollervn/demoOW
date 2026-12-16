package restapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"demogo/src/RESTObjects"
	"demogo/src/framework"
)

type AuthService interface {
	Login(context.Context, string, string) (restobjects.WebTokenResult, error)
	Logout(context.Context, string) error
	Me(context.Context, string) (restobjects.UserInfo, error)
}

type oauth2Handler struct {
	auth AuthService
}

func (h oauth2Handler) login(w http.ResponseWriter, r *http.Request) {
	const maxLoginBody = 4 << 10
	r.Body = http.MaxBytesReader(w, r.Body, maxLoginBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input restobjects.WebTokenRequest
	if err := decoder.Decode(&input); err != nil || decoder.Decode(&struct{}{}) != io.EOF {
		framework.WriteError(w, http.StatusBadRequest, 1003, "INVALID_JSON", "Invalid JSON document.")
		return
	}
	if strings.TrimSpace(input.UserID) == "" || input.Password == "" {
		framework.WriteError(w, http.StatusBadRequest, 1018, "MISSING_PARAMETERS", "userId and password are required.")
		return
	}

	result, err := h.auth.Login(r.Context(), input.UserID, input.Password)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	framework.WriteJSON(w, http.StatusOK, result)
}

func (h oauth2Handler) me(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("me") != "true" {
		framework.WriteError(w, http.StatusBadRequest, 1050, "UNRECOGNIZED_REQUEST", "Set me=true to view your account.")
		return
	}

	token := bearerToken(r)
	if token == "" {
		writeAuthError(w, restobjects.ErrInvalidToken)
		return
	}

	account, err := h.auth.Me(r.Context(), token)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	framework.WriteJSON(w, http.StatusOK, account)
}

func (h oauth2Handler) logout(w http.ResponseWriter, r *http.Request) {
	token := bearerToken(r)
	if token == "" || subtle.ConstantTimeCompare([]byte(r.PathValue("token")), []byte(token)) != 1 {
		framework.WriteError(w, http.StatusBadRequest, 1018, "INVALID_PARAMETERS", "The path token must match the Bearer token.")
		return
	}

	if err := h.auth.Logout(r.Context(), token); err != nil {
		writeAuthError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func bearerToken(r *http.Request) string {
	fields := strings.Fields(r.Header.Get("Authorization"))
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return ""
	}
	return fields[1]
}

func writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, restobjects.ErrInvalidCredentials):
		framework.WriteError(w, http.StatusForbidden, 2, "INVALID_CREDENTIALS", "Invalid credentials.")
	case errors.Is(err, restobjects.ErrInvalidToken):
		framework.WriteError(w, http.StatusForbidden, 8, "INVALID_TOKEN", "Invalid token.")
	case errors.Is(err, restobjects.ErrExpiredToken):
		framework.WriteError(w, http.StatusForbidden, 9, "EXPIRED_TOKEN", "Expired token.")
	default:
		log.Printf("authentication service: %v", err)
		framework.WriteError(w, http.StatusInternalServerError, 6, "INTERNAL_ERROR", "Internal server error.")
	}
}
