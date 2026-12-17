package spotify

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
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

	r.seekUpdatedAt = time.Now()
	err := r.client.Seek(ctx, int(pos.Milliseconds()))
	if err != nil {
		return err
	}

	r.mutex.Lock()

	r.state.Progress = pos
	r.state.UpdatedAt = time.Now()
	r.mutex.Unlock()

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

	r.shuffleUpdatedAt = time.Now()

	next := !shuffleState.Shuffle

	r.mutex.Lock()
	r.state.Shuffle = next
	r.mutex.Unlock()

	err := r.client.Shuffle(ctx, next)
	if err != nil {
		return err
	}

	return nil

}

func (r *Service) ToggleRepeat(ctx context.Context) error {

	cur := r.ReadState().Repeat

	r.repeatUpdatedAt = time.Now()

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
	r.mutex.Unlock()

	err := r.client.Repeat(ctx, next)
	if err != nil {
		return err
	}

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
