package restapi

import "net/http"

func NewRouter(auth AuthService) *http.ServeMux {
	mux := http.NewServeMux()
	handler := oauth2Handler{auth: auth}

	mux.HandleFunc("POST /api/v1/oauth2", handler.login)
	mux.HandleFunc("GET /api/v1/oauth2", handler.me)
	mux.HandleFunc("DELETE /api/v1/oauth2/{token}", handler.logout)

	return mux
}
