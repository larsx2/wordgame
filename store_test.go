package wordgame

import (
	"testing"
)

func TestStore(t *testing.T) {
  t.Skip()

	store := NewWordStore("words.txt")
	store.Load()

  // TODO: tweak PRNG source

	t.Run("test deterministic words", func(t *testing.T) {
		targets := []string{
			"MACHINAL", "CUTLERESS", "ANTHROROPOLITH", "SYSTEMATIZING", "UNDARINGLY",
			"DEMONSTRATIONIST", "TAGUA", "CORELATES", "POLITICOS", "ADAPTATIVE",
		}
		for i := 0; i < 10; i++ {
			word := store.GetRandomWord()
			if word != targets[i] {
				t.Errorf("using default rand engine, got %s expected %s", word, targets[i])
			}
		}
	})
}
