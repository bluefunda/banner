package banner

import "fmt"

// B letterform lines (8 cols each), 2-space indent included.
// Navy body (≈ brand #1A305F) — mirrors the short-logo's B shape.
const (
	bfB0 = "  ██████╗ "
	bfB1 = "  ██╔══██╗"
	bfB2 = "  ██████╔╝"
	bfB3 = "  ██╔══██╗"
	bfB4 = "  ██████╔╝"
	bfB5 = "  ╚═════╝ "
)

// F letterform lines (8 cols each).
// Bright-blue accent (≈ brand #1E64E7) — mirrors the corner wedge on the short logo.
const (
	bfF0 = "███████╗"
	bfF1 = "██╔════╝"
	bfF2 = "█████╗  "
	bfF3 = "██╔══╝  "
	bfF4 = "██║     "
	bfF5 = "╚═╝     "
)

// PrintShort prints the BF monogram banner with product name and version.
// product: e.g. "ABAPer", "XPro", "BlueRequests", "BlueFunda AI"
// version: e.g. "v1.2.0"
func PrintShort(product, version string) {
	brand := color(ansiBrightBlue, "Blue") + color(ansiNavy, "Funda")
	fmt.Println(Short(brand, product, version))
}

// Short returns the BF monogram banner as a string with three custom info lines.
// Each info string is appended to lines 2, 3, and 4 of the logo block.
// Pre-color your info strings before passing them in.
func Short(info1, info2, info3 string) string {
	bf := func(b, f string) string {
		return color(ansiNavy, b) + color(ansiBrightBlue, f)
	}
	lines := [6]string{
		bf(bfB0, bfF0),
		bf(bfB1, bfF1) + "   " + info1,
		bf(bfB2, bfF2) + "   " + info2,
		bf(bfB3, bfF3) + "   " + info3,
		bf(bfB4, bfF4),
		bf(bfB5, bfF5),
	}
	result := ""
	for i, l := range lines {
		if i > 0 {
			result += "\n"
		}
		result += l
	}
	return result
}
