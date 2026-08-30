package roomclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Room struct { ID string `json:"id"`; PropertyID string `json:"property_id"`; MaxGuests int `json:"max_guests"`; BasePrice float64 `json:"base_price"`; Currency string `json:"currency"` }
type Client struct { baseURL string; httpClient *http.Client }
func New(baseURL string) *Client { return &Client{baseURL: strings.TrimRight(baseURL, "/"), httpClient: &http.Client{Timeout: 3*time.Second}} }
func (c *Client) GetRoom(ctx context.Context, roomID string) (*Room, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/rooms/"+roomID, nil)
	if err != nil { return nil, err }
	response, err := c.httpClient.Do(request)
	if err != nil { return nil, fmt.Errorf("request room service: %w", err) }
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound { return nil, ErrRoomNotFound }
	if response.StatusCode != http.StatusOK { return nil, fmt.Errorf("room service returned %d", response.StatusCode) }
	room := &Room{}
	if err := json.NewDecoder(response.Body).Decode(room); err != nil { return nil, fmt.Errorf("decode room: %w", err) }
	return room, nil
}
var ErrRoomNotFound = fmt.Errorf("room not found")
