package main

import (
	"log"

	"github.com/caarlos0/env"
	"github.com/mariusdamm/udp-receiver/internal/config"
)

func main() {
	var cfg config.Config
	err := env.Parse(&cfg)
	if err != nil {
		log.Fatalf("error while parsing config: %v", err)
	}
}
