package main

import (
	"fmt"
	"log"
	"net"

	"github.com/caarlos0/env"
	surveillancev1 "github.com/mariusdamm/apis/gen/go/surveillance/v1"
	"github.com/mariusdamm/udp-receiver/internal/config"
	"google.golang.org/protobuf/proto"
)

func main() {
	var cfg config.Config
	err := env.Parse(&cfg)
	if err != nil {
		log.Fatalf("error while parsing config: %v", err)
	}

	addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf("localhost:%v", cfg.RECEIVE_PORT))
	if err != nil {
		log.Fatalf("error while resolving address: %v", err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatalf("error while trying to listen on port: %v", err)
	}
	defer conn.Close()

	buffer := make([]byte, 1024)
	for {
		// Read client message
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			log.Printf("Read error: %v", err)
			continue
		}

		observation := &surveillancev1.RadarObservation{}
		if err := proto.Unmarshal(buffer[:n], observation); err != nil {
			log.Printf("Decode error from %s: %v", clientAddr, err)
			continue
		}
		fmt.Printf("Got message from %s: %s\n", clientAddr, observation)

		// Echo back
		_, err = conn.WriteToUDP(buffer[:n], clientAddr)
		if err != nil {
			log.Printf("Write error: %v", err)
		}
	}
}
