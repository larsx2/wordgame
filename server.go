package wordgame

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
)

// GuessRequest is the POST payload
type GuessRequest struct {
	ID    string `json:"id"`
	Guess string `json:"guess"`
}

// GameResult is the result of the game model
type GameResult struct {
	GameScore
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// GameServer represents the server state
type GameServer struct {
	Addr   string
	games  map[string]*Game
	mu     sync.RWMutex
	mux    *http.ServeMux
	server *http.Server
	store  *WordStore
}

// NewGameServer returns a GameServer instance
func NewGameServer(addr string, store *WordStore) *GameServer {
	return &GameServer{
		Addr:  addr,
		games: make(map[string]*Game),
		store: store,
	}
}

// Store returns access to the private store
// XXX: Leaky
func (s *GameServer) Store() *WordStore {
	return s.store
}

// Init registers all the handlers to the multiplexer
func (s *GameServer) Init() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/new", http.HandlerFunc(s.NewGameHandler))
	mux.Handle("/guess", http.HandlerFunc(s.GuessWordHandler))
	s.server = &http.Server{Addr: s.Addr, Handler: mux}

	return mux
}

// Stop closes the http listener
func (s *GameServer) Stop() error {
	return s.server.Close()
}

// GetGame returns the valid game
func (s *GameServer) GetGame(id string) (*Game, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	game, ok := s.games[id]
	if !ok {
		return nil, errors.New("Sorry, this game does not exist!")
	}
	return game, nil
}

// DeleteGame removes the gamp from the map
func (s *GameServer) DeleteGame(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.games, id)
}

// Start the http listener
func (s *GameServer) Start() error {
	return s.server.ListenAndServe()
}

// NewGameHandler is reponsible for creating new games
func (s *GameServer) NewGameHandler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "This endpoint only works with POST", http.StatusMethodNotAllowed)
		return
	}

	randomWord := s.store.GetRandomWord()
	game := NewGame(randomWord, len(randomWord))
	s.games[game.ID] = game

	score := game.Score()
	log.Printf("[#%d - NEW GAME] Goal: %s, %+v", len(s.games), game.Target, score)
	fmt.Fprint(w, game.AsJSON())
}

// GuessWordHandler is responsible for dealing with guess requests
func (s *GameServer) GuessWordHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		jsonEncode(w, "This endpoint only works with POST", http.StatusMethodNotAllowed)
		return
	}

	var gameRequest GuessRequest
	if err := json.NewDecoder(r.Body).Decode(&gameRequest); err != nil {
		jsonEncode(w, "Invalid body, please check post payload", http.StatusBadRequest)
		return
	}

	if len(gameRequest.Guess) != 1 {
		jsonEncode(w, "Remember that your guess should be a letter", http.StatusBadRequest)
		return
	}

	log.Printf("[GUESS-REQUEST] '%s' for '%s'", gameRequest.Guess, gameRequest.ID)

	game, err := s.GetGame(gameRequest.ID)
	if err != nil {
		jsonEncode(w, fmt.Sprintf("%s", err), http.StatusNotFound)
		return
	}

	score := game.Score()
	if score.GuessesRemaining < 1 {
		jsonEncode(w, "This game does no longer exist", http.StatusNotFound)
		s.DeleteGame(game.ID)
		return
	}

	score, err = game.Guess(gameRequest.Guess)
	if err != nil {
		fmt.Fprint(w, game.AsJSON())
		return
	}

	if status, done := game.Done(); done {
		msg := ""
		if status == "WON" {
			msg = fmt.Sprintf("Congrats! You guessed the word '%s' with only %d guesses left!", score.Current, score.GuessesRemaining)
		}

		result := GameResult{score, status, msg}
		jsonResult, err := json.Marshal(&result)
		if err != nil {
			jsonEncode(w, "Got an issue serializing your results", http.StatusInternalServerError)
			return
		}

		log.Printf("[GAME OVER] player %s game '%s'", status, game.Target)
		fmt.Fprint(w, string(jsonResult))
		s.DeleteGame(game.ID)
		return
	}

	fmt.Fprint(w, game.AsJSON())
}

func jsonEncode(w http.ResponseWriter, msg string, statusCode int) {
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{
		"message": msg,
	})
}
