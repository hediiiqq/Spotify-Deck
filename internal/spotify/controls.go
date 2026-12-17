package spotify

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/zmb3/spotify/v2"
)

type Device struct {
	ID     string
	Name   string
	Type   string
	Active bool
	Volume int
}

type Playlist struct {
	ID    string
	Name  string
	URI   string
	Image string
}

type QueueTrack struct {
	ID       string
	URI      string
	Name     string
	Artist   string
	Image    string
	Duration time.Duration
}

func (r *Service) TogglePlayPause(ctx context.Context) error {

	playState := r.ReadState()

	if playState.Playing {
		err := r.client.Pause(ctx)
		if err != nil {
			return err
		}
		r.mutex.Lock()

		r.state.Playing = false
		r.state.UpdatedAt = time.Now()
		r.state.Progress = playState.Progress

		r.mutex.Unlock()
	} else {
		err := r.client.Play(ctx)
		if err != nil {
			return err
		}
		r.mutex.Lock()

		r.state.Playing = true
		r.state.UpdatedAt = time.Now()
		r.state.Progress = playState.Progress

		r.mutex.Unlock()
	}
	return nil

}

func (r *Service) Next(ctx context.Context) error {

	prevID := r.ReadState().ID

	err := r.client.Next(ctx)
	if err != nil {
		return err
	}
	r.pollAfterSwitch(ctx, prevID)
	return nil
}

func (r *Service) Previous(ctx context.Context) error {

	prevID := r.ReadState().ID

	err := r.client.Previous(ctx)
	if err != nil {
		return err
	}
	r.pollAfterSwitch(ctx, prevID)
	return nil
}

func (r *Service) Seek(ctx context.Context, pos time.Duration) error {

	r.mutex.Lock()
	r.state.Progress = pos
	r.state.UpdatedAt = time.Now()
	r.seekUpdatedAt = time.Now()
	r.mutex.Unlock()

	err := r.client.Seek(ctx, int(pos.Milliseconds()))
	if err != nil {
		return err
	}

	return nil

}

func (r *Service) ToggleLike(ctx context.Context) error {

	likeState := r.ReadState()

	if len(likeState.Uri) == 0 {
		return nil
	}

	address := "https://api.spotify.com/v1/me/library?uris=" + url.QueryEscape(string(likeState.Uri))

	var method string

	if likeState.Liked {
		method = http.MethodDelete
	} else {
		method = http.MethodPut
	}
	req, err := http.NewRequestWithContext(ctx, method, address, nil)

	if err != nil {
		return err
	}
	resp, err := r.httpClient.Do(req)

	if err != nil {
		return err
	}
	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {

		}
	}(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode > 299 {

		err = fmt.Errorf("status code %v", resp.StatusCode)
		return err

	}
	r.mutex.Lock()
	r.state.Liked = !likeState.Liked
	r.mutex.Unlock()

	return nil
}

func (r *Service) Devices(ctx context.Context) ([]Device, error) {

	devices, err := r.client.PlayerDevices(ctx)
	if err != nil {
		return nil, err
	}

	devicess := make([]Device, len(devices))
	for i, device := range devices {
		devicess[i] = Device{
			ID:     device.ID.String(),
			Name:   device.Name,
			Type:   device.Type,
			Active: device.Active,
			Volume: int(device.Volume),
		}
	}
	for i := range devicess {
		if devicess[i].Active && i > 0 {
			devicess[0], devicess[i] = devicess[i], devicess[0]
			break
		}
	}
	return devicess, nil

}

func (r *Service) TransferPlayback(ctx context.Context, deviceId string) error {

	err := r.client.TransferPlayback(ctx, spotify.ID(deviceId), true)
	if err != nil {
		return err
	}

	return nil

}

func (r *Service) AdjustVolume(ctx context.Context, delta int) {

	r.mutex.Lock()

	defer r.mutex.Unlock()

	stateVol := r.state.Volume

	stateVol += delta

	if stateVol < 0 {
		stateVol = 0
	}

	if stateVol > 100 {
		stateVol = 100
	}

	r.state.Volume = stateVol
	r.volUpdatedAt = time.Now()

	if r.volTimer != nil {
		r.volTimer.Stop()
	}

	r.volTimer = time.AfterFunc(200*time.Millisecond, func() {
		r.mutex.RLock()
		volume := r.state.Volume
		r.mutex.RUnlock()
		err := r.client.Volume(ctx, volume)
		if err != nil {
			log.Printf("Error updating volume %v: %v", volume, err)
		}
	})

}

func (r *Service) ToggleShuffle(ctx context.Context) error {

	shuffleState := r.ReadState()

	next := !shuffleState.Shuffle

	r.mutex.Lock()
	r.state.Shuffle = next
	r.shuffleUpdatedAt = time.Now()
	r.mutex.Unlock()

	err := r.client.Shuffle(ctx, next)
	if err != nil {
		return err
	}

	return nil

}

func (r *Service) ToggleRepeat(ctx context.Context) error {

	cur := r.ReadState().Repeat

	var next string

	switch cur {
	case "off":
		next = "context"
	case "context":
		next = "track"
	default:
		next = "off"
	}
	r.mutex.Lock()
	r.state.Repeat = next
	r.repeatUpdatedAt = time.Now()
	r.mutex.Unlock()

	err := r.client.Repeat(ctx, next)
	if err != nil {
		return err
	}

	return nil

}

func (r *Service) Playlists(ctx context.Context) []Playlist {

	allUser, err := r.client.CurrentUsersPlaylists(ctx, spotify.Limit(50))
	if err != nil {
		log.Println(err)
		return nil
	}

	byURI := make(map[string]Playlist, len(allUser.Playlists))
	fallback := make([]Playlist, 0, len(allUser.Playlists))
	for _, p := range allUser.Playlists {
		imgURL := ""
		if len(p.Images) > 0 {
			imgURL = p.Images[0].URL
		}
		pl := Playlist{
			ID:    p.ID.String(),
			Name:  p.Name,
			URI:   string(p.URI),
			Image: imgURL,
		}
		byURI[pl.URI] = pl
		fallback = append(fallback, pl)
	}

	recent, err := r.client.PlayerRecentlyPlayedOpt(ctx, &spotify.RecentlyPlayedOptions{Limit: 50})
	if err != nil {
		log.Println(err)
	}

	res := make([]Playlist, 0, 8)
	seen := make(map[string]bool)

	for _, item := range recent {
		if len(res) >= 8 {
			break
		}

		ctxURI := string(item.PlaybackContext.URI)
		if ctxURI == "" || seen[ctxURI] {
			continue
		}

		if item.PlaybackContext.Type == "playlist" {
			if pl, ok := byURI[ctxURI]; ok {
				res = append(res, pl)
				seen[ctxURI] = true
			}
		} else if item.PlaybackContext.Type == "album" {
			albumID := strings.TrimPrefix(ctxURI, "spotify:album:")
			album, err := r.client.GetAlbum(ctx, spotify.ID(albumID))
			if err == nil && album != nil {
				imgURL := ""
				if len(album.Images) > 0 {
					imgURL = album.Images[0].URL
				}
				res = append(res, Playlist{
					ID:    album.ID.String(),
					Name:  album.Name,
					URI:   ctxURI,
					Image: imgURL,
				})
				seen[ctxURI] = true
			}
		}
	}

	for _, pl := range fallback {
		if len(res) >= 8 {
			break
		}
		if !seen[pl.URI] {
			res = append(res, pl)
			seen[pl.URI] = true
		}
	}

	return res
}

func (r *Service) Queue(ctx context.Context) ([]QueueTrack, error) {
	q, err := r.client.GetQueue(ctx)
	if err != nil {
		return nil, err
	}

	res := make([]QueueTrack, len(q.Items))
	for i, t := range q.Items {
		img := ""
		if len(t.Album.Images) > 0 {
			img = t.Album.Images[len(t.Album.Images)-1].URL
		}
		res[i] = QueueTrack{
			ID:       t.ID.String(),
			URI:      string(t.URI),
			Name:     t.Name,
			Artist:   r.formatArtist(t.Artists),
			Image:    img,
			Duration: time.Duration(t.Duration) * time.Millisecond,
		}
	}

	return res, nil
}

func (r *Service) PlayContext(ctx context.Context, uri string) error {

	prevID := r.ReadState().ID

	u := spotify.URI(uri)

	err := r.client.PlayOpt(ctx, &spotify.PlayOptions{PlaybackContext: &u})
	if err != nil {
		return err
	}

	r.pollAfterSwitch(ctx, prevID)
	return nil

}

func (r *Service) PlayQueueFrom(ctx context.Context, uris []string) error {
	if len(uris) == 0 {
		return nil
	}

	prevID := r.ReadState().ID

	spotifyURIs := make([]spotify.URI, len(uris))
	for i, u := range uris {
		spotifyURIs[i] = spotify.URI(u)
	}

	err := r.client.PlayOpt(ctx, &spotify.PlayOptions{URIs: spotifyURIs})
	if err != nil {
		return err
	}

	r.pollAfterSwitch(ctx, prevID)
	return nil
}

func (r *Service) pollAfterSwitch(ctx context.Context, prevID string) {
	time.Sleep(250 * time.Millisecond)
	r.poll(ctx)

	if r.ReadState().ID == prevID {
		time.Sleep(250 * time.Millisecond)
		r.poll(ctx)
	}
}
