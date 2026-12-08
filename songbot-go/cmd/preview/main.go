// Локальный предпросмотр мини-приложения без запуска Telegram-бота.
package main

import (
	"context"
	"log"
	"path/filepath"
	"strings"

	"songbot/internal/chords"
	"songbot/internal/songs"
	"songbot/internal/webapp"
)

func main() {
	store, err := songs.Load("songs", "chords")
	if err != nil {
		log.Fatal(err)
	}
	catalog := make(map[string]*chords.Song)
	for title, text := range store.ChordTexts {
		name := filepath.Base(store.Chords[title])
		catalog[title] = chords.Parse(text, strings.TrimSuffix(name, filepath.Ext(name)))
	}
	if err := webapp.New(catalog).ListenAndServe(context.Background(), "127.0.0.1:18473"); err != nil {
		log.Fatal(err)
	}
}
