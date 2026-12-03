package main

import (
	"net/http"

	storage "github.com/Pradyumnasavadatti/basic-url-shortner.git/internals"
	"github.com/go-chi/chi/v5"
)


type Application struct{
	config *Config
	storage *storage.Storage
}

type Config struct{
	Addr string
	DBAddr string
}

func(app *Application) mux() http.Handler{
	r := chi.NewMux()

	r.Post("/shorten", app.short)
	r.Get("/{code}", app.getUrl)
	r.Get("/stats/{code}",app.getStats)

	return r
}

func(app * Application) run(mux http.Handler)error{
	server := &http.Server{
		Addr: app.config.Addr,
		Handler: mux,
	}

	return server.ListenAndServe()
}