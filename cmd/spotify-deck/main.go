package main

import (
	"context"
	"log"
	"os"
	"spotify-deck/internal/spotify"
	"spotify-deck/internal/ui"

	"github.com/hajimehoshi/ebiten/v2"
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

	ebiten.SetWindowSize(800, 480)
	ebiten.SetWindowTitle("SpotifyDeck")
	app := ui.NewApp(ctx, service)
	err = ebiten.RunGame(app)
	if err != nil {
		log.Fatal(err)
	}

}
