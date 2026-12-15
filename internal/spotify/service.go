package spotify

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/zmb3/spotify/v2"
)

type State struct {
	ID        string
	Name      string
	Artist    string
	Image     string
	Playing   bool
	Progress  time.Duration
	Duration  time.Duration
	Volume    int
	Device    string
	Liked     bool
	UpdatedAt time.Time
}

type Service struct {
	client *spotify.Client
	state  State
	mutex  sync.RWMutex
}

func NewService(client *spotify.Client) *Service {
	return &Service{client: client}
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
		if len(SpState.Item.Artists) > 0 {
			currentState.Artist = SpState.Item.Artists[0].Name
		}
		currentState.ID = SpState.Item.ID.String()

		r.mutex.RLock()

		prevID := r.state.ID
		prevLiked := r.state.Liked
		r.mutex.RUnlock()

		if prevID == currentState.ID {
			currentState.Liked = prevLiked
		} else {
			liked, err := r.client.UserHasTracks(ctx, SpState.Item.ID)
			if err != nil {
				log.Println(err)
			}
			if len(liked) > 0 && err == nil {
				currentState.Liked = liked[0]
			}
		}

		if len(SpState.Item.Album.Images) > 0 {
			currentState.Image = SpState.Item.Album.Images[0].URL
		}
		currentState.Playing = SpState.Playing
		currentState.Progress = time.Duration(SpState.Progress) * time.Millisecond
		currentState.Duration = time.Duration(SpState.Item.Duration) * time.Millisecond
		currentState.Volume = int(SpState.Device.Volume)
		currentState.Device = SpState.Device.Name
		currentState.UpdatedAt = time.Now()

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
