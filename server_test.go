package wordgame

import (
	"bytes"
	"encoding/json"
	"fmt"
  "io"
  "log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func assertGameWon(t *testing.T, response GameResult) {
	t.Helper()
	if response.Status != "WON" {
		t.Errorf("we should have won, got %v want %v", response.Status, "WON")
	}
}

func guessTestGame(t *testing.T, server *GameServer, params map[string]string) GameResult {
	t.Helper()
	data, err := json.Marshal(params)
	if err != nil {
		t.Errorf("bad json encoding: %q", err)
	}
	req, _ := http.NewRequest(http.MethodPost, "/guess", bytes.NewBuffer(data))
	res := httptest.NewRecorder()

	server.GuessWordHandler(res, req)

	var result GameResult
	if err := json.Unmarshal([]byte(res.Body.String()), &result); err != nil {
		t.Errorf("error marshaling word guess result: %v", err)
	}

	return result
}

func newTestGame(t *testing.T, server *GameServer) GameResult {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, "/new", nil)
	res := httptest.NewRecorder()

	server.NewGameHandler(res, req)

	var result GameResult
	if err := json.Unmarshal([]byte(res.Body.String()), &result); err != nil {
		t.Errorf("error marshaling new game result: %v", err)
	}

	return result
}

func assertNewGameResponse(t *testing.T, response GameResult) {
	t.Helper()
	if response.GuessesRemaining < 1 {
		t.Errorf("guesses should be positive numbers: %d", response.GuessesRemaining)
	}

	if len(response.ID) != 36 {
		t.Errorf("every response should have an UUID (length 36 chars) got %d", len(response.ID))
	}

	if !strings.Contains(response.Current, "_") {
		t.Errorf("every word should start with only underscores, got %s", response.Current)
	}
}

func TestServer(t *testing.T) {
	store := NewWordStore("words.txt")
	if err := store.Load(); err != nil {
		t.Fatal(fmt.Errorf("wordlist load: %q", err))
	}

  log.SetOutput(io.Discard)

	server := NewGameServer(":1337", store)
	_ = server.Init()

	t.Run("new game", func(t *testing.T) {
		response := newTestGame(t, server)
		assertNewGameResponse(t, response)
	})

	t.Run("bad guess", func(t *testing.T) {
		game := newTestGame(t, server)
		assertNewGameResponse(t, game)
		result := guessTestGame(t, server, map[string]string{
			"id":    game.ID,
			"guess": "?",
		})
		want := len(result.Current)
		got := result.GuessesRemaining
		if got == want {
			t.Errorf("expected a decrease of 1 guess in guesses remaining, got %d want %d", got, want)
		}
	})

	t.Run("multiple bad guesses", func(t *testing.T) {
		var wg sync.WaitGroup
		for i := 1; i <= 10; i++ {
			wg.Add(1)
			go func(s *GameServer) {
				defer wg.Done()
				response := newTestGame(t, server)
				assertNewGameResponse(t, response)
			}(server)
		}
		wg.Wait()
	})

	server.Stop()

	t.Run("win game", func(t *testing.T) {
		store := NewWordStore("words.txt")
		store.LoadWords([]string{"APPLE"})

		srv := NewGameServer(":1338", store)
		_ = srv.Init()
		game := newTestGame(t, srv)
		assertNewGameResponse(t, game)

		won := make(chan GameResult, 1)
		var wg sync.WaitGroup

		// The winning word is APPLE, but P guesses two positions
		for _, char := range []rune("APLE") {
			wg.Add(1)
			go func(c string, s *GameServer) {
				defer wg.Done()
				res := guessTestGame(t, s, map[string]string{
					"id":    game.ID,
					"guess": c,
				})
				if res.Status == "WON" {
					won <- res
				}
			}(string(char), srv)
		}
		wg.Wait()

		result := <-won
		assertGameWon(t, result)
		srv.Stop()
	})

}
