package banner

import "os"

// ANSI escape codes matched to the BlueFunda brand palette.
// ansiBrightBlue ≈ #1E64E7 (the "Blue" letterform color).
// ansiNavy       ≈ #1A305F (the "Funda" letterform color).
const (
	ansiReset      = "\033[0m"
	ansiBrightBlue = "\033[1;94m"
	ansiNavy       = "\033[34m"
	ansiDimBlue    = "\033[2;34m"
)

// NoColor disables ANSI escape codes for pipes, CI, and non-TTY output.
// Auto-detected via NO_COLOR env var and stdout character-device check.
var NoColor bool

func init() {
	_, noColor := os.LookupEnv("NO_COLOR")
	NoColor = noColor || !isTerminal()
}

func isTerminal() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	// ModeCharDevice is only set for Unix character devices (terminals).
	return fi.Mode()&os.ModeCharDevice != 0
}

func color(code, s string) string {
	if NoColor {
		return s
	}
	return code + s + ansiReset
}
