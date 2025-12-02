package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pusher-monitor/internal/cli"
	"pusher-monitor/internal/config"
	"pusher-monitor/internal/pusher"
)

func main() {
	// Print banner
	cli.PrintBanner()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		cli.PrintError(fmt.Sprintf("Error loading configuration: %v", err))
		os.Exit(1)
	}

	// Ask for channel name interactively
	channelBaseName := cli.AskChannelName()
	if channelBaseName == "" {
		cli.PrintError("Channel name cannot be empty")
		os.Exit(1)
	}

	// Ask for channel type
	channelType := cli.AskChannelType()
	
	// Build full channel name with prefix if needed
	fullChannelName := cli.BuildChannelName(channelBaseName, channelType)
	
	fmt.Println()

	// Create Pusher client
	client := pusher.NewClient(cfg.WebSocketURL(), cfg.Key, cfg.Secret, fullChannelName)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	
	go func() {
		<-sigChan
		fmt.Println()
		cli.PrintWarning("Closing...")
		client.Close()
		os.Exit(0)
	}()

	// Connect to Pusher
	cli.PrintInfo(fmt.Sprintf("Connecting to %s...", cfg.WebSocketURL()))
	if err := client.Connect(); err != nil {
		cli.PrintError(fmt.Sprintf("Error connecting: %v", err))
		os.Exit(1)
	}
	defer client.Close()

	// Wait for connection established
	if err := client.WaitForConnectionEstablished(); err != nil {
		cli.PrintError(fmt.Sprintf("Error establishing connection: %v", err))
		os.Exit(1)
	}

	// Subscribe to channel
	if err := client.Subscribe(); err != nil {
		cli.PrintError(fmt.Sprintf("Error subscribing to channel: %v", err))
		os.Exit(1)
	}

	cli.PrintInfo("Waiting for events... (Ctrl+C to exit)")
	fmt.Println()

	// Listen for events
	if err := client.Listen(handleEvent); err != nil {
		cli.PrintError(fmt.Sprintf("Error listening for events: %v", err))
		os.Exit(1)
	}
}

// handleEvent processes and prints received events with colors
func handleEvent(event, channel string, data json.RawMessage) {
	timestamp := time.Now().Format("15:04:05")
	
	// Pretty print JSON data
	var prettyData string
	if len(data) > 0 {
		var prettyJSON bytes.Buffer
		if err := json.Indent(&prettyJSON, data, "", "  "); err != nil {
			// If it's not valid JSON, print as string
			prettyData = string(data)
		} else {
			prettyData = prettyJSON.String()
		}
	}
	
	cli.PrintEvent(timestamp, event, channel, prettyData)
}
