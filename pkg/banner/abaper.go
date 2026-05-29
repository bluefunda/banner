package banner

import (
	"fmt"
	"strings"
)

// ABAPer product logo — letter forms (8 cols each, same box-drawing style as BF).
//
// ABAP: full 6-row uppercase block art, rendered in bright-blue.
// er:   4-row lowercase art (rows 0–1 blank so they sit lower), rendered in navy.

const (
	// A ─ 8 cols
	aA0 = " █████╗ "
	aA1 = "██╔══██╗"
	aA2 = "███████║"
	aA3 = "██╔══██║"
	aA4 = "██║  ██║"
	aA5 = "╚═╝  ╚═╝"

	// B ─ 8 cols
	aB0 = "██████╗ "
	aB1 = "██╔══██╗"
	aB2 = "██████╔╝"
	aB3 = "██╔══██╗"
	aB4 = "██████╔╝"
	aB5 = "╚═════╝ "

	// P ─ 8 cols
	aP0 = "██████╗ "
	aP1 = "██╔══██╗"
	aP2 = "██████╔╝"
	aP3 = "██╔═══╝ "
	aP4 = "██║     "
	aP5 = "╚═╝     "

	// e (lowercase) ─ 8 cols; rows 0–1 blank
	ae0 = "        "
	ae1 = "        "
	ae2 = " ████╗  "
	ae3 = " █████╗ "
	ae4 = " ██╔══╝ "
	ae5 = " ╚════╝ "

	// r (lowercase) ─ 8 cols; rows 0–1 blank
	ar0 = "        "
	ar1 = "        "
	ar2 = " █████╗ "
	ar3 = " ██╔═╝  "
	ar4 = " ██║    "
	ar5 = " ╚═╝    "
)

// abaperRows is the letter matrix indexed [letter][row].
var abaperRows = [6][6]string{
	{aA0, aA1, aA2, aA3, aA4, aA5}, // A
	{aB0, aB1, aB2, aB3, aB4, aB5}, // B
	{aA0, aA1, aA2, aA3, aA4, aA5}, // A
	{aP0, aP1, aP2, aP3, aP4, aP5}, // P
	{ae0, ae1, ae2, ae3, ae4, ae5}, // e
	{ar0, ar1, ar2, ar3, ar4, ar5}, // r
}

// AbaperLines returns the 6 rows of the colored ABAPer logo.
// ABAP is bright-blue; er is navy.
func AbaperLines() [6]string {
	var lines [6]string
	for row := 0; row < 6; row++ {
		var sb strings.Builder
		for col, letter := range abaperRows {
			if col < 4 {
				sb.WriteString(color(ansiBrightBlue, letter[row]))
			} else {
				sb.WriteString(color(ansiNavy, letter[row]))
			}
		}
		lines[row] = sb.String()
	}
	return lines
}

// AbaperShort returns the ABAPer logo with three info strings appended
// to rows 1, 2, and 3 (same placement as Short / PrintShort).
// Pre-color your info strings before passing them in.
func AbaperShort(info1, info2, info3 string) string {
	lines := AbaperLines()
	for i, info := range [3]string{info1, info2, info3} {
		if info != "" {
			lines[i+1] += "   " + info
		}
	}
	return strings.Join(lines[:], "\n")
}

// PrintAbaper prints the standalone ABAPer logo to stdout.
func PrintAbaper() {
	lines := AbaperLines()
	fmt.Println(strings.Join(lines[:], "\n"))
}

// ── Compact 3-line logo ───────────────────────────────────────────────────
//
// Half-block pixel font (each terminal row = 2 pixel rows via ▀▄█ chars).
// "A" (4 cols, bright-blue) + " " + "B" (5 cols, navy) = 10 cols total.
//
//	Pixel grid A (4w×6h):   Pixel grid B (5w×6h):
//	  .##.                    ####.
//	  #..#                    #..#.
//	  ####                    ####.
//	  #..#                    #...#
//	  #..#                    #####
//	  ....                    .....
//
// Encoded into 3 terminal rows:
//
//	A: ▄▀▀▄ / █▀▀█ / ▀  ▀
//	B: █▀▀█  / █▀▀▀▄ / ▀▀▀▀▀
//
// (trailing space on B row0 keeps all rows 10 chars wide)

const (
	compA0 = "▄▀▀▄"
	compA1 = "█▀▀█"
	compA2 = "▀  ▀"

	compB0 = "█▀▀█ " // 5 cols
	compB1 = "█▀▀▀▄"
	compB2 = "▀▀▀▀▀"
)

// compactABLines returns the 3 rows of the compact AB symbol (colored).
func compactABLines() [3]string {
	a := func(s string) string { return color(ansiBrightBlue, s) }
	b := func(s string) string { return color(ansiNavy, s) }
	return [3]string{
		a(compA0) + " " + b(compB0),
		a(compA1) + " " + b(compB1),
		a(compA2) + " " + b(compB2),
	}
}

// AbaperCompact returns the compact 3-line AB symbol with three info strings
// appended to each row. Pre-color your info strings before passing them in.
func AbaperCompact(info1, info2, info3 string) string {
	lines := compactABLines()
	infos := [3]string{info1, info2, info3}
	for i, info := range infos {
		if info != "" {
			lines[i] += "   " + info
		}
	}
	return strings.Join(lines[:], "\n")
}

// PrintAbaperCompact prints the compact ABAPer logo to stdout.
func PrintAbaperCompact() {
	lines := compactABLines()
	fmt.Println(strings.Join(lines[:], "\n"))
}
