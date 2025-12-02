package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ANSI color codes
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorCyan   = "\033[36m"
	ColorGray   = "\033[90m"
	ColorBold   = "\033[1m"
)

// ChannelType represents the type of Pusher channel
type ChannelType int

const (
	Public ChannelType = iota
	Private
	Presence
)

// String returns the string representation of the channel type
func (ct ChannelType) String() string {
	switch ct {
	case Public:
		return "public"
	case Private:
		return "private"
	case Presence:
		return "presence"
	default:
		return "unknown"
	}
}

// PrintBanner displays the application banner
func PrintBanner() {
	fmt.Println(ColorCyan + "╔═══════════════════════════════════════════╗" + ColorReset)
	fmt.Println(ColorCyan + "║" + ColorBold + "        PUSHER MONITOR v1.0.0              " + ColorReset + ColorCyan + "║" + ColorReset)
	fmt.Println(ColorCyan + "╚═══════════════════════════════════════════╝" + ColorReset)
	fmt.Println()
}

// AskChannelName prompts the user for a channel name
func AskChannelName() string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Channel Name: ")
	channelName, _ := reader.ReadString('\n')
	return strings.TrimSpace(channelName)
}

// AskChannelType prompts the user to select a channel type
func AskChannelType() ChannelType {
	fmt.Println("Channel Type:")
	fmt.Println("  [1] Public")
	fmt.Println("  [2] Private")
	fmt.Println("  [3] Presence")
	
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Choose (1-3): ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)
		
		switch choice {
		case "1":
			return Public
		case "2":
			return Private
		case "3":
			return Presence
		default:
			PrintError("Invalid option. Choose 1, 2 or 3.")
		}
	}
}

// BuildChannelName adds the appropriate prefix based on channel type
func BuildChannelName(baseName string, channelType ChannelType) string {
	switch channelType {
	case Private:
		if !strings.HasPrefix(baseName, "private-") {
			return "private-" + baseName
		}
	case Presence:
		if !strings.HasPrefix(baseName, "presence-") {
			return "presence-" + baseName
		}
	}
	return baseName
}

// PrintSuccess prints a success message in green
func PrintSuccess(message string) {
	fmt.Println(ColorGreen + "[OK] " + ColorReset + message)
}

// PrintInfo prints an info message in cyan
func PrintInfo(message string) {
	fmt.Println(ColorCyan + "[..] " + ColorReset + message)
}

// PrintWarning prints a warning message in yellow
func PrintWarning(message string) {
	fmt.Println(ColorYellow + "[!!] " + ColorReset + message)
}

// PrintError prints an error message in red
func PrintError(message string) {
	fmt.Println(ColorRed + "[ERROR] " + ColorReset + message)
}

// PrintSeparator prints a visual separator
func PrintSeparator() {
	fmt.Println(ColorGray + "────────────────────────────────────────────" + ColorReset)
}

// PrintEvent prints a formatted event with colors
func PrintEvent(timestamp, event, channel string, data string) {
	PrintSeparator()
	fmt.Printf(ColorCyan+"[%s] "+ColorBold+"EVENT: %s"+ColorReset+"\n", timestamp, event)
	if channel != "" {
		fmt.Printf(ColorGray+"Channel: %s"+ColorReset+"\n", channel)
	}
	fmt.Println(data)
	PrintSeparator()
}

