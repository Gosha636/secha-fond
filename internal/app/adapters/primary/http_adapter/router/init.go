// Роутер HTTP-адаптера: инфраструктурные и API-маршруты.
package router

import (
	"encoding/json"
	"net/http"
	"runtime/debug"
)

type Router struct {
	mux *http.ServeMux
}

func New() *Router {
	r := &Router{
		mux: http.NewServeMux(),
	}

	r.addInfrastructureRoutes()

	return r
}

func (r *Router) Router() http.Handler {
	return r.mux
}

func (r *Router) addInfrastructureRoutes() {
	r.mux.HandleFunc("GET /tech/info", infoHandlerFunc)
	r.mux.HandleFunc("GET /tech/state", stateHandlerFunc)
}

type infoResponse struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func infoHandlerFunc(w http.ResponseWriter, _ *http.Request) {
	buildInfo, _ := debug.ReadBuildInfo()

	response := infoResponse{
		Name:    buildInfo.Main.Path,
		Version: buildInfo.Main.Version,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(response)
}

func stateHandlerFunc(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)

	_, _ = w.Write([]byte("ok"))
}
