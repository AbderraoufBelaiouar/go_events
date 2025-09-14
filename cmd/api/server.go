package main

import (
	"fmt"
	"log"
	"net/http"
)
func (app *application) serve() error {
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", app.port),
		Handler: app.routes(),
	// IdleTimeout:  app.config.idleTimeout,
	// ReadTimeout:  app.config.readTimeout,
	// WriteTimeout: app.config.writeTimeout,
	}
	log.Printf("starting server on port %d", app.port)
	return server.ListenAndServe()
}