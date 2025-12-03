package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"pusher-monitor/internal/version"

	"github.com/common-nighthawk/go-figure"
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

// rgb returns ANSI escape code for 24-bit color
func rgb(r, g, b int) string {
	return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
}

// applyHorizontalGradient applies a pink-to-blue gradient to text
func applyHorizontalGradient(text string) string {
	if len(text) == 0 {
		return text
	}

	// Pink: RGB(236, 72, 153) -> Blue: RGB(59, 130, 246)
	startR, startG, startB := 236, 72, 153
	endR, endG, endB := 59, 130, 246

	runes := []rune(text)
	length := len(runes)
	var result strings.Builder

	for i, char := range runes {
		if char == ' ' {
			result.WriteRune(char)
			continue
		}

		t := float64(i) / float64(length-1)
		r := int(float64(startR) + t*(float64(endR)-float64(startR)))
		g := int(float64(startG) + t*(float64(endG)-float64(startG)))
		b := int(float64(startB) + t*(float64(endB)-float64(startB)))

		result.WriteString(rgb(r, g, b))
		result.WriteRune(char)
	}

	result.WriteString(ColorReset)
	return result.String()
}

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
	fig := figure.NewFigure("Pusher Monitor", "slant", true)
	lines := strings.Split(fig.String(), "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}
		fmt.Println(applyHorizontalGradient(line))
	}

	fmt.Println()
	fmt.Printf("%sVersion:%s  %s\n", ColorGray, ColorReset, version.Version)
	fmt.Printf("%sGitHub:%s   %s%s%s\n", ColorGray, ColorReset, ColorCyan, version.GitHubURL, ColorReset)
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
	fmt.Printf(ColorCyan+"[%s] "+ColorBold+"%s"+ColorReset+"\n", timestamp, event)
	printFormattedData(data)
	fmt.Println()
}

// printFormattedData parses JSON data and prints it as a formatted list
func printFormattedData(data string) {
	if data == "" {
		return
	}

	// Try to unmarshal as a JSON string first (double-encoded JSON)
	var innerJSON string
	if err := json.Unmarshal([]byte(data), &innerJSON); err == nil {
		data = innerJSON
	}

	// Now parse as object
	var obj map[string]interface{}
	if err := json.Unmarshal([]byte(data), &obj); err != nil {
		// Not a JSON object, print as-is
		fmt.Printf("  %s\n", data)
		return
	}

	// Get keys and sort them for consistent output
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Print each key-value pair
	for _, key := range keys {
		value := obj[key]
		printKeyValue(key, value, 1)
	}
}

// printKeyValue prints a single key-value pair with formatting
func printKeyValue(key string, value interface{}, indent int) {
	prefix := strings.Repeat("  ", indent)
	
	switch v := value.(type) {
	case map[string]interface{}:
		fmt.Printf("%s%s%s:%s\n", prefix, ColorYellow, key, ColorReset)
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			printKeyValue(k, v[k], indent+1)
		}
	case []interface{}:
		fmt.Printf("%s%s%s:%s [%d items]\n", prefix, ColorYellow, key, ColorReset, len(v))
		for i, item := range v {
			fmt.Printf("%s  %s[%d]%s ", prefix, ColorGray, i, ColorReset)
			printValue(item)
		}
	case string:
		fmt.Printf("%s%s%s:%s %s%s%s\n", prefix, ColorYellow, key, ColorReset, ColorGreen, v, ColorReset)
	case float64:
		if v == float64(int64(v)) {
			fmt.Printf("%s%s%s:%s %s%.0f%s\n", prefix, ColorYellow, key, ColorReset, ColorBlue, v, ColorReset)
		} else {
			fmt.Printf("%s%s%s:%s %s%v%s\n", prefix, ColorYellow, key, ColorReset, ColorBlue, v, ColorReset)
		}
	case bool:
		color := ColorRed
		if v {
			color = ColorGreen
		}
		fmt.Printf("%s%s%s:%s %s%v%s\n", prefix, ColorYellow, key, ColorReset, color, v, ColorReset)
	case nil:
		fmt.Printf("%s%s%s:%s %snull%s\n", prefix, ColorYellow, key, ColorReset, ColorGray, ColorReset)
	default:
		fmt.Printf("%s%s%s:%s %v\n", prefix, ColorYellow, key, ColorReset, v)
	}
}

// printValue prints a value without a key
func printValue(value interface{}) {
	switch v := value.(type) {
	case string:
		fmt.Printf("%s%s%s\n", ColorGreen, v, ColorReset)
	case float64:
		if v == float64(int64(v)) {
			fmt.Printf("%s%.0f%s\n", ColorBlue, v, ColorReset)
		} else {
			fmt.Printf("%s%v%s\n", ColorBlue, v, ColorReset)
		}
	case bool:
		color := ColorRed
		if v {
			color = ColorGreen
		}
		fmt.Printf("%s%v%s\n", color, v, ColorReset)
	case nil:
		fmt.Printf("%snull%s\n", ColorGray, ColorReset)
	default:
		fmt.Printf("%v\n", v)
	}
}

