package smobot

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// Network is the device's Wi-Fi state.
type Network struct {
	Host      string `json:"host"`
	Connected bool   `json:"connected"`
	// SSID is the network the device has joined.
	SSID string `json:"ssid"`
	// SignalDBM and Encryption describe the joined network as of the
	// device's last scan; nil and empty when that scan did not include it.
	SignalDBM  *int   `json:"signal_dbm"`
	Encryption string `json:"encryption"`
	// Available is every network in the device's last scan.
	Available []AccessPoint `json:"-"`
}

// AccessPoint is one network the device saw in its last Wi-Fi scan.
type AccessPoint struct {
	SSID       string `json:"ssid"`
	SignalDBM  int    `json:"signal_dbm"`
	Encryption string `json:"encryption"`
}

// Network reports the Wi-Fi network the device is on.
//
// It reads the result of the device's last scan. The same endpoint with
// reconnect=true makes the device rescan and can drop it off the network, so
// that is deliberately not offered.
func (c *Client) Network(ctx context.Context) (*Network, error) {
	body, err := c.Do(ctx, http.MethodPost, "get-networks", "application/x-www-form-urlencoded", []byte("reconnect=false"))
	if err != nil {
		return nil, err
	}
	var payload struct {
		Connected bool   `json:"connected"`
		Network   string `json:"network"`
		Available []struct {
			Title      string `json:"title"`
			Signal     int    `json:"signal"`
			Encryption string `json:"encryption"`
		} `json:"available"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode network payload: %w", err)
	}
	n := &Network{Host: c.host, Connected: payload.Connected, SSID: payload.Network}
	for _, ap := range payload.Available {
		n.Available = append(n.Available, AccessPoint{SSID: ap.Title, SignalDBM: ap.Signal, Encryption: ap.Encryption})
		if ap.Title == payload.Network && n.SignalDBM == nil {
			n.SignalDBM = new(ap.Signal)
			n.Encryption = ap.Encryption
		}
	}
	return n, nil
}
