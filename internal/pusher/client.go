package pusher

import (
	"encoding/json"
	"fmt"
	"time"

	"pusher-monitor/internal/cli"

	"github.com/gorilla/websocket"
)

// Client represents a Pusher WebSocket client
type Client struct {
	conn     *websocket.Conn
	url      string
	key      string
	secret   string
	channel  string
	socketID string
	done     chan struct{}
}

// NewClient creates a new Pusher client
func NewClient(url, key, secret, channel string) *Client {
	return &Client{
		url:     url,
		key:     key,
		secret:  secret,
		channel: channel,
		done:    make(chan struct{}),
	}
}

// Connect establishes a WebSocket connection to the Pusher server
func (c *Client) Connect() error {
	conn, _, err := websocket.DefaultDialer.Dial(c.url, nil)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	c.conn = conn
	return nil
}

// WaitForConnectionEstablished waits for the pusher:connection_established event
func (c *Client) WaitForConnectionEstablished() error {
	_, message, err := c.conn.ReadMessage()
	if err != nil {
		return fmt.Errorf("error reading connection message: %w", err)
	}

	var msg Message
	if err := json.Unmarshal(message, &msg); err != nil {
		return fmt.Errorf("error decoding message: %w", err)
	}

	if msg.Event != "pusher:connection_established" {
		return fmt.Errorf("expected pusher:connection_established, received: %s", msg.Event)
	}

	var connData ConnectionEstablished
	
	// Try to unmarshal directly first
	err = json.Unmarshal(msg.Data, &connData)
	if err != nil {
		// If it fails, the data might be a JSON string that needs double unmarshaling
		var dataStr string
		if err := json.Unmarshal(msg.Data, &dataStr); err != nil {
			return fmt.Errorf("error decoding connection data: %w", err)
		}
		if err := json.Unmarshal([]byte(dataStr), &connData); err != nil {
			return fmt.Errorf("error decoding connection data (string): %w", err)
		}
	}

	c.socketID = connData.SocketID
	cli.PrintSuccess(fmt.Sprintf("Connected! Socket ID: %s", c.socketID))

	return nil
}

// Subscribe subscribes to the configured channel
func (c *Client) Subscribe() error {
	var auth string

	// Generate auth signature for private/presence channels
	if IsPrivateChannel(c.channel) || IsPresenceChannel(c.channel) {
		auth = GenerateAuthSignature(c.key, c.secret, c.socketID, c.channel)
	}

	subscribeMsg, err := NewSubscribeMessage(c.channel, auth)
	if err != nil {
		return fmt.Errorf("error creating subscription message: %w", err)
	}

	if err := c.conn.WriteJSON(subscribeMsg); err != nil {
		return fmt.Errorf("error sending subscription: %w", err)
	}

	cli.PrintSuccess(fmt.Sprintf("Subscribed to channel: %s", c.channel))
	return nil
}

// Listen starts listening for events and prints them
func (c *Client) Listen(onEvent func(event, channel string, data json.RawMessage)) error {
	// Set up ping handler to keep connection alive
	c.conn.SetPingHandler(func(appData string) error {
		return c.conn.WriteControl(websocket.PongMessage, []byte(appData), time.Now().Add(time.Second))
	})

	// Start ping goroutine to keep connection alive
	go c.startPingLoop()

	for {
		select {
		case <-c.done:
			return nil
		default:
			_, message, err := c.conn.ReadMessage()
			if err != nil {
				return fmt.Errorf("error reading message: %w", err)
			}

			var msg Message
			if err := json.Unmarshal(message, &msg); err != nil {
				cli.PrintWarning(fmt.Sprintf("Error decoding message: %v", err))
				continue
			}

			// Handle internal Pusher events
			switch msg.Event {
			case "pusher:connection_established":
				// Already handled, skip
				continue
			case "pusher_internal:subscription_succeeded":
				// Skip, already printed in Subscribe()
				continue
			case "pusher:error":
				var errData ErrorData
				if err := json.Unmarshal(msg.Data, &errData); err == nil {
					cli.PrintError(fmt.Sprintf("Pusher: %s (code: %d)", errData.Message, errData.Code))
				} else {
					cli.PrintError(fmt.Sprintf("Pusher: %s", string(msg.Data)))
				}
				continue
			case "pusher:pong":
				// Pong received, connection is alive
				continue
			}

			// Call the event handler for user events
			if onEvent != nil {
				onEvent(msg.Event, msg.Channel, msg.Data)
			}
		}
	}
}

// startPingLoop sends periodic pings to keep the connection alive
func (c *Client) startPingLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.done:
			return
		case <-ticker.C:
			if err := c.SendPing(); err != nil {
				cli.PrintWarning(fmt.Sprintf("Error sending ping: %v", err))
				return
			}
		}
	}
}

// SendPing sends a ping to keep the connection alive
func (c *Client) SendPing() error {
	pingMsg := Message{
		Event: "pusher:ping",
	}
	return c.conn.WriteJSON(pingMsg)
}

// Close closes the WebSocket connection
func (c *Client) Close() error {
	close(c.done)
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

