package wordgame

import (
	"strings"
	"sync"
	"testing"
)

func assertWord(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("wrong word result, got %q expected %q", got, want)
	}
}

func assertBadGuess(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("word should have not changed, got %q wanted %q", got, want)
	}
}

func assertWordGuessed(t *testing.T, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("this word still has some missing chars to be guessed, got %q want %q", got, want)
	}
}

func assertGuessLeft(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("guesses remaining do not match, got %d want %d", got, want)
	}
}

func TestGame(t *testing.T) {

	t.Run("test a successful guess", func(t *testing.T) {
		game := NewGame("APPLE", 6)
		score, err := game.Guess("A")
		if err != nil {
			t.Errorf("could not find error in word: %q", err)
		}

		assertWord(t, score.Current, "A____")
	})

	t.Run("test multiple successful guesses", func(t *testing.T) {
		game := NewGame("APPLE", 6)
		score, err := game.Guess("P")
		if err != nil {
			t.Errorf("could not find error in word: %q", err)
		}

		assertWord(t, score.Current, "_PP__")
	})

	t.Run("test a successful game", func(t *testing.T) {
		target := "GRAPES"
		game := NewGame(target, len(target))

		var wg sync.WaitGroup
		for _, c := range target {
			wg.Add(1)
			go func(char string) {
				defer wg.Done()
				_, err := game.Guess(char)
				if err != nil {
					t.Errorf("got an error while guessing '%s': %v", char, err)
				}
			}(string(c))
		}
		wg.Wait()

		score := game.Score()
		assertWordGuessed(t, score.Current, game.Target)
		assertGuessLeft(t, score.GuessesRemaining, 6)
	})

	t.Run("test a bad guess", func(t *testing.T) {
		target := "ORANGE"
		game := NewGame(target, 6)
		score, err := game.Guess("Z")
		if err == nil {
			t.Errorf("we should have gotten an error here: %q", err)
		}
		assertBadGuess(t, score.Current, strings.Repeat("_", len(target)))
	})
}
