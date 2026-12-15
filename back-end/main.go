package main

import (
	"backend/middleware"
	"backend/services/user"
	"net/http"
)

var ()

const PORT = ":8080"

func main() {
	mux := http.NewServeMux()
	userApp := http.StripPrefix("/api/v1/users", user.App())

	mux.Handle("/api/v1/users/", userApp)
	mux.Handle("/api/v1/users", userApp)

	http.ListenAndServe(PORT, middleware.CrossMiddleWare(mux))
}
