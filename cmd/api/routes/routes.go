package routes

import (
	"net/http"

	"github.com/ahmettek/vtec/cmd/api/handlers"
	"github.com/ahmettek/vtec/pkg/vtec"
)

func AddRoutes(mux *http.ServeMux, v *vtec.Vtec) {

	vhandlers := handlers.NewValuesHandler(*v)

	mux.HandleFunc("GET /api/values/{id}", vhandlers.Get)
	mux.HandleFunc("POST /api/values", vhandlers.Set)
	mux.HandleFunc("DELETE /api/values", vhandlers.Flush)
}



