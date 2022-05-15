package wordgame

import (
	"math/rand"
)

// WordStore is an abstraction over the word set
type WordStore struct {
	Path  string
	words []string
}

// NewWordStore returns a new store abstraction
func NewWordStore(path string) *WordStore {
	return &WordStore{Path: path}
}

// Load reads the path and slurps the words into memory
func (w *WordStore) Load() error {
	words, err := loadWords(w.Path)
	if err != nil {
		return err
	}

	w.words = words

	return nil
}

// LoadWords is for direct injection into memory
func (w *WordStore) LoadWords(words []string) {
	w.words = words
}

// GetRandomWord retrieves a random word by slice index
func (w *WordStore) GetRandomWord() string {
	wordsLen := len(w.words)
	randIdx := rand.Intn(wordsLen)
	return w.words[randIdx]
}
