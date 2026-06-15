package app

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// App структура приложения
type App struct {
	server *http.Server
	router *gin.Engine
}

func New() *App {
	return &App{
		server: &http.Server{Addr: ":8080", Handler: nil},
		router: gin.Default(),
	}
}

func (a *App) Run() {
	a.server.ListenAndServe()
	a.router.Run(a.server.Addr)
}
