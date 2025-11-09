package main

import (
	"advance/configs"
	"advance/internal/link"
	"advance/pkg/db"
	"advance/pkg/middleware"
	"net/http"
)

func main() {
	app := App()
	server := http.Server{
		Addr: ":8081",
		Handler: app,
	}
	
	server.ListenAndServe() 
}

func App() http.Handler {
	conf := configs.LoadConfig()
	db := db.NewDb(conf)
	router := http.NewServeMux()
	linkRepo := link.NewLinkRepository(db)

	link.NewLinkHandler(router, link.LinkHandlerDeps{
		LinkRepository: linkRepo,
		Config: conf,
	})

	stack := middleware.Chain(
		middleware.CORS,
		middleware.Log)
	return stack(router)
	
}