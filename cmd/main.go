package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/fleetdm/wordgame"
)

const (
	serverAddress = "localhost:1337"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	store := wordgame.NewWordStore("words.txt")
	if err := store.Load(); err != nil {
		log.Fatal(fmt.Errorf("wordlist load: %q", err))
	}

	// TODO use words in your implementation
	server := wordgame.NewGameServer(serverAddress, store)
	server.Init()

	log.Printf("Starting server on http://%s", serverAddress)
	log.Fatal(server.Start())
}
