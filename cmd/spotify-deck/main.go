package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"spotify-deck/internal/spotify"
	"time"

	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	id := os.Getenv("SPOTIFY_ID")
	secret := os.Getenv("SPOTIFY_SECRET")
	redirect := os.Getenv("SPOTIFY_REDIRECT_URI")

	if len(id) == 0 || len(secret) == 0 {
		log.Fatal("Missing SPOTIFY_ID/SPOTIFY_SECRET")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := spotify.Config{
		ClientID:     id,
		ClientSecret: secret,
		RedirectURI:  redirect,
		TokenPath:    "token.json",
	}

	client, httpClient, err := spotify.NewClient(ctx, &cfg)

	if err != nil {
		log.Fatal(err)
	}

	service := spotify.NewService(client, httpClient)

	go service.Run(ctx)

	ticker := time.NewTicker(500 * time.Millisecond)

	defer ticker.Stop()

	for range ticker.C {

		state := service.ReadState()
		fmt.Printf(
			"[%v] %s — %s | %s / %s | vol: %d%% | device: %s | liked: %v | id: %s | img: %s\n",
			state.Playing,
			state.Artist,
			state.Name,
			state.Progress.Truncate(time.Second),
			state.Duration.Truncate(time.Second),
			state.Volume,
			state.Device,
			state.Liked,
			state.ID,
			state.Image,
		)
	}

}
