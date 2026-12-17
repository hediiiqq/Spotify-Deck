package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/zmb3/spotify/v2"
)

type State struct {
	ID         string
	Name       string
	Artist     string
	Image      string
	Playing    bool
	Progress   time.Duration
	Duration   time.Duration
	Volume     int
	Device     string
	Liked      bool
	UpdatedAt  time.Time
	Uri        string
	IsDj       bool
	Shuffle    bool
	Repeat     string
	DeviceType string
}

type Service struct {
	client                                           *spotify.Client
	state                                            State
	httpClient                                       *http.Client
	mutex                                            sync.RWMutex
	volTimer                                         *time.Timer
	volUpdatedAt                                     time.Time
	seekUpdatedAt                                    time.Time
	shuffleUpdatedAt, repeatUpdatedAt, modeUpdatedAt time.Time
}

func NewService(client *spotify.Client, httpClient *http.Client) *Service {
	return &Service{client: client, httpClient: httpClient}
}

func (r *Service) isTrackLiked(ctx context.Context, uri spotify.URI) (bool, error) {

	adres := "https://api.spotify.com/v1/me/library/contains?uris=" + url.QueryEscape(string(uri))

	req, err := http.NewRequestWithContext(ctx, "GET", adres, nil)

	if err != nil {
		return false, err
	}
	resp, err := r.httpClient.Do(req)

	if err != nil {
		return false, err
	}
	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {

		}
	}(resp.Body)

	if resp.StatusCode != 200 {

		err = fmt.Errorf("status code %v", resp.StatusCode)
		return false, err

	}

	var ans []bool

	decoder := json.NewDecoder(resp.Body)

	err = decoder.Decode(&ans)

	if err != nil {
		return false, err
	}

	if len(ans) == 0 {
		return false, nil
	}
	return ans[0], nil

}

func (r *Service) formatArtist(artists []spotify.SimpleArtist) string {

	artist := make([]string, len(artists))

	for i, a := range artists {
		artist[i] = a.Name
	}
	return strings.Join(artist, ", ")

}

func (r *Service) poll(ctx context.Context) {

	SpState, err := r.client.PlayerState(ctx)

	if err != nil {
		log.Println(err)
		return
	}

	currentState := State{}

	if SpState.Item != nil {

		currentState.Name = SpState.Item.Name
		currentState.Artist = r.formatArtist(SpState.Item.Artists)
		currentState.ID = SpState.Item.ID.String()

		r.mutex.RLock()

		prevID := r.state.ID
		prevLiked := r.state.Liked
		prevVol := r.state.Volume
		lastVolUpdate := r.volUpdatedAt
		prevProgress := r.state.Progress
		prevUpdatedAt := r.state.UpdatedAt
		lastSeekUpdated := r.seekUpdatedAt
		prevShuffle := r.state.Shuffle
		prevRepeat := r.state.Repeat
		lastShuffleUpdate := r.shuffleUpdatedAt
		lastRepeatUpdate := r.repeatUpdatedAt
		r.mutex.RUnlock()

		if prevID == currentState.ID {
			currentState.Liked = prevLiked
		} else {
			liked, err := r.isTrackLiked(ctx, SpState.Item.URI)
			if err != nil {
				log.Println(err)
			}
			if liked && err == nil {
				currentState.Liked = liked
			}
		}

		if len(SpState.Item.Album.Images) > 0 {
			currentState.Image = SpState.Item.Album.Images[0].URL
		}

		if time.Since(lastSeekUpdated).Seconds() < 1.5 && prevID == currentState.ID {
			currentState.Progress = prevProgress
			currentState.UpdatedAt = prevUpdatedAt
		} else {
			currentState.Progress = time.Duration(SpState.Progress) * time.Millisecond
			currentState.UpdatedAt = time.Now()
		}

		if time.Since(lastVolUpdate).Seconds() < 1.5 {
			currentState.Volume = prevVol
		} else {
			currentState.Volume = int(SpState.Device.Volume)
		}

		if time.Since(lastShuffleUpdate).Seconds() < 1.5 {
			currentState.Shuffle = prevShuffle
		} else {
			currentState.Shuffle = SpState.ShuffleState
		}

		if time.Since(lastRepeatUpdate).Seconds() < 1.5 {
			currentState.Repeat = prevRepeat
		} else {
			currentState.Repeat = SpState.RepeatState
		}

		currentState.Playing = SpState.Playing
		currentState.Device = SpState.Device.Name
		currentState.Uri = string(SpState.Item.URI)
		currentState.Duration = time.Duration(SpState.Item.Duration) * time.Millisecond
		currentState.DeviceType = SpState.Device.Type

	} else if SpState.Playing {
		currentState.IsDj = true
		currentState.Playing = true
		currentState.Name = "DJ X"
		currentState.Artist = "Spotify AI DJ"
		currentState.UpdatedAt = time.Now()
		currentState.DeviceType = SpState.Device.Type

		r.mutex.RLock()

		lastVolUpdate := r.volUpdatedAt
		prevVol := r.state.Volume
		r.mutex.RUnlock()

		if time.Since(lastVolUpdate).Seconds() < 1.5 {
			currentState.Volume = prevVol
		} else {
			currentState.Volume = int(SpState.Device.Volume)
		}

	}

	r.mutex.Lock()
	r.state = currentState
	r.mutex.Unlock()
}

func (r *Service) Run(ctx context.Context) {

	r.poll(ctx)

	ticker := time.NewTicker(2 * time.Second)

	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.poll(ctx)
		}
	}

}

func (r *Service) ReadState() State {

	r.mutex.RLock()
	defer r.mutex.RUnlock()
	state := r.state
	if state.Playing && !state.UpdatedAt.IsZero() {

		state.Progress += time.Since(state.UpdatedAt)

		if state.Progress > state.Duration {
			state.Progress = state.Duration
		}

	}

	return state

}
