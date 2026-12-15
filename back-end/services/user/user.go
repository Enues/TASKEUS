package user

import (
	. "backend/services/user/routes"
	"net/http"
)

type UserHandler struct {
}

func NewHandler(mux *http.ServeMux) {
	handler := UserHandler{}
	//takes server and returns handler
	userApp := http.StripPrefix("/api/v1/users", handler.app())

	mux.Handle("/api/v1/users/", userApp)
	mux.Handle("/api/v1/users", userApp)
}

func (u *UserHandler) app() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", UserRouter.Get)
	mux.HandleFunc("GET /{id}", UserRouter.GetById)
	mux.HandleFunc("POST /", UserRouter.Post)

	return mux
}
