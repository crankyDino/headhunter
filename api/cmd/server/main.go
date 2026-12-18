// Command server is the composition root: it is the only place that wires
// concrete infrastructure into application handlers and builds the HTTP
// router. No other package constructs the mediator or registers handlers.
package main

import (
	"log"
	"net/http"

	"github.com/crankyDino/headhunter/api/internal/application/ping"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/config"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	m := mediator.New()
	mediator.Register[ping.Query, ping.Response](m, ping.Handler{})

	router := httpapi.NewRouter(m)

	addr := ":" + cfg.Port
	log.Printf("headhunter api listening on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server: %v", err)
	}
}
