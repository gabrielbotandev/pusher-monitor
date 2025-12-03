# Pusher Monitor

A real-time WebSocket monitoring tool for Pusher channels. Connect to any Pusher server, subscribe to channels, and monitor events in real-time with a beautiful CLI interface.

## About

This CLI tool was originally designed to monitor events from [IPE](https://github.com/dimiro1/ipe) - an open source Pusher server implementation compatible with Pusher client libraries written in Go.

However, it works with any Pusher-compatible server. Feel free to fork this project and adapt it to your specific Pusher server implementation.

## Features

- Connect to any Pusher-compatible WebSocket server
- Support for public, private, and presence channels
- Real-time event monitoring with beautiful, colorful output
- Clean ASCII art banner with gradient effects
- Smart JSON data formatting with color-coded values
- Interactive CLI with channel selection
- Automatic authentication for private/presence channels
- Keep-alive ping mechanism
- Minimalist event display for better readability

## Prerequisites

Before running this tool, you need to have **Go** installed on your machine.

- **Go 1.21 or higher** is required
- Download and install Go from: [https://go.dev/doc/install](https://go.dev/doc/install)

Verify your Go installation:

```bash
go version
```

## Installation

1. Clone this repository (or download the source code):

```bash
git clone https://github.com/gabrielbotandev/pusher-monitor
cd pusher-monitor
```

2. Download the Go dependencies:

```bash
go mod download
```

## Configuration

The tool requires environment variables to connect to your Pusher server.

1. Copy the example environment file:

```bash
cp .env.example .env
```

2. Edit the `.env` file with your Pusher credentials:

```env
# Pusher Server Configuration
PUSHER_HOST=your-pusher-host.com
PUSHER_PORT=443
PUSHER_KEY=your-app-key
PUSHER_SECRET=your-app-secret
PUSHER_APP_ID=your-app-id

# Connection Settings
# Use true for wss:// (SSL/TLS) or false for ws:// (non-encrypted)
PUSHER_SSL=true
```

### Environment Variables

| Variable        | Description                               | Example                           |
| --------------- | ----------------------------------------- | --------------------------------- |
| `PUSHER_HOST`   | Pusher server hostname (without protocol) | `ws-us2.pusher.com`               |
| `PUSHER_PORT`   | WebSocket port                            | `443` (for SSL) or `80` (non-SSL) |
| `PUSHER_KEY`    | Your Pusher application key               | `abc123def456`                    |
| `PUSHER_SECRET` | Your Pusher application secret            | `secret123456`                    |
| `PUSHER_APP_ID` | Your Pusher application ID                | `123456`                          |
| `PUSHER_SSL`    | Enable SSL/TLS connection                 | `true` or `false`                 |

## Generating Random Channel Names

For testing purposes, you can generate unique random channel names using our online tool:

**[Channel Name Generator](https://cngenerator.lovable.app/)**

This tool creates random, valid channel names that you can use to test your Pusher integration without conflicts.

## Building

Build the binary:

```bash
go build -o pusher-monitor .
```

This will create a `pusher-monitor` executable in the current directory.

## Running

Execute the binary:

```bash
./pusher-monitor
```

## Usage

When you run the tool, it will prompt you interactively for the channel information:

1. **Channel Name**: Enter the base channel name (without prefixes)
2. **Channel Type**: Select the type of channel:
   - `[1]` Public - No authentication required
   - `[2]` Private - Requires authentication (auto-adds `private-` prefix)
   - `[3]` Presence - Requires authentication (auto-adds `presence-` prefix)

The tool will automatically add the appropriate prefix (`private-` or `presence-`) based on your selection.

### Example Session

Here's what a typical session looks like:

```
    ____                     __                      __  ___                   _    __
   / __ \  __  __   _____   / /_   ___    _____     /  |/  /  ____    ____    (_)  / /_  ____    _____
  / /_/ / / / / /  / ___/  / __ \ / _ \  / ___/    / /|_/ /  / __ \  / __ \  / /  / __/ / __ \  / ___/
 / ____/ / /_/ /  (__  )  / / / //  __/ / /       / /  / /  / /_/ / / / / / / /  / /_  / /_/ / / /
/_/      \__,_/  /____/  /_/ /_/ \___/ /_/       /_/  /_/   \____/ /_/ /_/ /_/   \__/  \____/ /_/

Channel Name: my-test-channel
Channel Type:
  [1] Public
  [2] Private
  [3] Presence
Choose (1-3): 1

[..] Connecting to wss://ws-us2.pusher.com:443/app/abc123def456?protocol=7&client=pusher-monitor&version=1.0.0...
[OK] Connected! Socket ID: 123456.789012
[OK] Subscribed to channel: my-test-channel
[..] Waiting for events... (Ctrl+C to exit)

[14:32:15] message-sent
  message: Hello, World!
  timestamp: 1234567890
  user: john_doe

[14:32:18] user-joined
  user_id: user_123
  username: jane_smith

[14:32:20] status-update
  online: true
  status: active

^C
[!!] Closing...
```

### Channel Types

- **Public channels**: No prefix required, accessible by anyone
- **Private channels**: Automatically prefixed with `private-`, requires authentication
- **Presence channels**: Automatically prefixed with `presence-`, requires authentication and provides member info

## Exiting

To stop monitoring and close the connection gracefully, press `Ctrl+C`.

## Project Structure

```
pusher-monitor/
├── main.go                    # Entry point and event handling
├── go.mod                     # Go module dependencies
├── go.sum                     # Dependency checksums
├── env.example                # Environment variables template
├── .env                       # Your configuration (gitignored)
└── internal/
    ├── cli/
    │   └── cli.go            # CLI formatting, colors, and user prompts
    ├── config/
    │   └── config.go         # Environment configuration loader
    ├── version/
    │   └── version.go        # Application version and metadata
    └── pusher/
        ├── auth.go           # Authentication signature generation
        ├── client.go         # WebSocket client implementation
        └── protocol.go       # Pusher protocol messages
```

## Dependencies

- [gorilla/websocket](https://github.com/gorilla/websocket) - WebSocket implementation
- [joho/godotenv](https://github.com/joho/godotenv) - Environment variable loader
- [go-figure](https://github.com/common-nighthawk/go-figure) - ASCII art banner generation

## Troubleshooting

### Connection Errors

If you see connection errors, verify:

- Your `PUSHER_HOST` is correct (without `ws://` or `wss://` prefix)
- Your `PUSHER_PORT` matches your SSL setting (443 for SSL, 80 for non-SSL)
- Your firewall allows outgoing WebSocket connections

### Authentication Errors

For private/presence channels:

- Ensure your `PUSHER_SECRET` is correct
- Verify your `PUSHER_KEY` matches your application

### No Events Received

- Confirm the channel name is correct
- Make sure events are actually being sent to the channel
- Check that you have the right channel type selected (public vs private vs presence)

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
