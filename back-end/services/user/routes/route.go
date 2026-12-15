package routes

import (
	"net/http"
)

var (
	UserRouter = Router{}
)

type Router struct {
}

func (rou *Router) Get(w http.ResponseWriter, r *http.Request) {

}

func (rou *Router) GetById(w http.ResponseWriter, r *http.Request) {

}

func (rou *Router) Post(w http.ResponseWriter, r *http.Request) {

}
