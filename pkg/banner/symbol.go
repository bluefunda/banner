package banner

import "fmt"

// symbolPlain is the no-color fallback (14 chars, well within 30-char limit).
// ▲ mirrors the brand's upward-pointing arrow/mountain mark.
const symbolPlain = "▲ BlueFunda"

// Symbol returns the single-line BlueFunda mark as a string.
// Returns ANSI-colored output when color is enabled; plain text otherwise.
// Safe for embedding in PS1 prompts, log lines, or tmux status bars.
func Symbol() string {
	if NoColor {
		return symbolPlain
	}
	return color(ansiBrightBlue, "▲") + " " +
		color(ansiBrightBlue, "Blue") + color(ansiNavy, "Funda")
}

// PrintSymbol prints the single-line symbol mark to stdout.
func PrintSymbol() {
	fmt.Println(Symbol())
}
