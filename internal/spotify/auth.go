package spotify

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/zmb3/spotify/v2"
	spotifyauth "github.com/zmb3/spotify/v2/auth"
	"golang.org/x/oauth2"
)

type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	TokenPath    string
}

func loadToken(path string) (*oauth2.Token, error) {

	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	var tok oauth2.Token

	err = json.Unmarshal(data, &tok)

	if err != nil {
		return nil, err
	}
	return &tok, nil
}

func saveToken(path string, tok *oauth2.Token) error {

	data, err := json.MarshalIndent(tok, "", " ")
	if err != nil {
		return err
	}

	err = os.WriteFile(path, data, 0600)

	if err != nil {
		return err
	}
	return nil

}

func randomState() (string, error) {

	b := make([]byte, 16)

	_, err := rand.Read(b)

	if err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil

}

func authenticate(ctx context.Context, auth *spotifyauth.Authenticator) (*oauth2.Token, error) {

	state, err := randomState()

	if err != nil {
		return nil, err
	}

	tokCh := make(chan *oauth2.Token, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		token, err := auth.Token(r.Context(), state, r)
		if err != nil {
			http.Error(w, "Auth failed", http.StatusForbidden)
			errCh <- err
			return
		}
		fmt.Fprintln(w, "Готово! Можно закрыть вкладку.")
		tokCh <- token
	})

	srv := &http.Server{
		Addr:    "127.0.0.1:8888",
		Handler: mux,
	}

	go func() {
		errG := srv.ListenAndServe()
		if errG != nil && !errors.Is(errG, http.ErrServerClosed) {
			errCh <- errG
		}
	}()

	fmt.Println(auth.AuthURL(state))

	var tok *oauth2.Token
	var authErr error

	select {
	case tok = <-tokCh:
	case authErr = <-errCh:
	case <-ctx.Done():
		authErr = ctx.Err()
	}

	ctxShutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = srv.Shutdown(ctxShutdown)
	if err != nil {
		log.Printf("Error shutting down http server: %v", err)
	}

	return tok, authErr

}

func NewClient(ctx context.Context, config *Config) (*spotify.Client, *http.Client, error) {

	auth := spotifyauth.New(spotifyauth.WithClientID(config.ClientID), spotifyauth.WithClientSecret(config.ClientSecret), spotifyauth.WithRedirectURL(config.RedirectURI),
		spotifyauth.WithScopes(spotifyauth.ScopeUserReadCurrentlyPlaying, spotifyauth.ScopeUserReadPlaybackState, spotifyauth.ScopeUserModifyPlaybackState, spotifyauth.ScopeUserLibraryRead, spotifyauth.ScopeUserLibraryModify, spotifyauth.ScopePlaylistReadPrivate, spotifyauth.ScopeUserReadRecentlyPlayed))

	token, err := loadToken(config.TokenPath)

	if err != nil {
		token, err = authenticate(ctx, auth)
		if err != nil {
			return nil, nil, err
		}
		err = saveToken(config.TokenPath, token)
		if err != nil {
			return nil, nil, err
		}
	}

	clientAuth := auth.Client(ctx, token)

	client := spotify.New(clientAuth)

	return client, clientAuth, nil
}
