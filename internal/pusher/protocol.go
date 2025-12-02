package pusher

import "encoding/json"

// Message represents a generic Pusher protocol message
type Message struct {
	Event   string          `json:"event"`
	Data    json.RawMessage `json:"data,omitempty"`
	Channel string          `json:"channel,omitempty"`
}

// ConnectionEstablished is the data received from pusher:connection_established event
type ConnectionEstablished struct {
	SocketID        string `json:"socket_id"`
	ActivityTimeout int    `json:"activity_timeout"`
}

// SubscribeData is the data sent when subscribing to a channel
type SubscribeData struct {
	Channel string `json:"channel"`
	Auth    string `json:"auth,omitempty"`    // For private/presence channels
	ChannelData string `json:"channel_data,omitempty"` // For presence channels
}

// SubscriptionSucceeded is received when subscription is successful
type SubscriptionSucceeded struct {
	// Empty for public channels, contains data for presence channels
}

// ErrorData represents error information from Pusher
type ErrorData struct {
	Message string `json:"message"`
	Code    int    `json:"code,omitempty"`
}

// IsPrivateChannel checks if a channel name requires authentication
func IsPrivateChannel(channel string) bool {
	return len(channel) >= 8 && channel[:8] == "private-"
}

// IsPresenceChannel checks if a channel is a presence channel
func IsPresenceChannel(channel string) bool {
	return len(channel) >= 9 && channel[:9] == "presence-"
}

// NewSubscribeMessage creates a subscription message
func NewSubscribeMessage(channel, auth string) (*Message, error) {
	data := SubscribeData{
		Channel: channel,
	}
	
	// Add auth if it's a private or presence channel
	if IsPrivateChannel(channel) || IsPresenceChannel(channel) {
		data.Auth = auth
	}

	dataJSON, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	return &Message{
		Event: "pusher:subscribe",
		Data:  dataJSON,
	}, nil
}

