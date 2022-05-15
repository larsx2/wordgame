package wordgame

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
)

// Game represents the state of the word game
type Game struct {
	ID      string
	current string
	guesses int

	// Target is never modified, so no need to synchronize i t
	Target  string
	mu      sync.RWMutex
	runeMap map[string]bool
}

// GameScore is the representation of the game state in a point of time
type GameScore struct {
	ID               string `json:"id"`
	Current          string `json:"current"`
	GuessesRemaining int    `json:"guesses_remaining"`
}

func (s *GameScore) AsJSON() string {
	data, _ := json.Marshal(s)
	return string(data)
}

// Guesser is for all guess games
type WordGuesser interface {
	Guess(string) (string, error)
	AsJSON() string
	CurrentWord() string
	GuessesRemaining() int
}

// NewGame returns an ready to play Game
func NewGame(word string, guesses int) *Game {
	// Let's assume for now it works 100% of the time - famous last words
	gameID, _ := generateIdentifier()
	tokens := make(map[string]bool)
	for _, c := range word {
		tokens[string(c)] = false
	}
	return &Game{
		ID:      gameID,
		Target:  word,
		current: strings.Repeat("_", len(word)),
		runeMap: tokens,
		guesses: guesses,
	}
}

// Score gives us the current game status
// NOTE: Never call this from `Guess`
func (g *Game) Score() GameScore {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return GameScore{
		ID:               g.ID,
		Current:          g.current,
		GuessesRemaining: g.guesses,
	}
}

// AsJSON encodes the current Score
func (g *Game) AsJSON() string {
	data, _ := json.Marshal(g.Score())
	return string(data)
}

// Done checks if the game is WON, LOST or still PLAYING
func (g *Game) Done() (string, bool) {
	score := g.Score()

	// is everything guessed?
	if !strings.Contains(score.Current, "_") {
		return "WON", true
	}

	// are guesses spent?
	if score.GuessesRemaining < 1 {
		return "LOST", true
	}

	return "PLAYING", false
}

// Guess a character of the word
// NOTE: Synchronized method. Never use `g.Score()` here
func (g *Game) Guess(c string) (GameScore, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// is the game done?
	if !strings.Contains(g.current, "_") {
		return GameScore{g.ID, g.current, g.guesses}, nil
	}

	// do we still have guesses left?
	if g.guesses < 1 {
		return GameScore{g.ID, g.current, g.guesses}, errors.New("no more guesses left")
	}

	// was this character found already? or is not in the runeMap?
	found, notInRuneMap := g.runeMap[c]
	if !notInRuneMap || found {
		g.guesses = g.guesses - 1
		return GameScore{g.ID, g.current, g.guesses}, errors.New("bad guess!")
	}

	// this means its in the runeMap and is not yet found
	g.runeMap[c] = true

	// refresh the current wor
	newWord := strings.Map(func(r rune) rune {
		guessed, _ := g.runeMap[string(r)]
		if guessed {
			return r
		} else {
			return '_'
		}
	}, g.Target)
	g.current = newWord

	return GameScore{g.ID, g.current, g.guesses}, nil
}
