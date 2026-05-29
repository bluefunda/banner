// Package banner provides ANSI block-art logos and terminal symbols
// for BlueFunda CLI tools.
//
// # Variants
//
//   - [PrintMain] — full stacked "BLUE / FUNDA" logo
//   - [PrintShort] — compact BF monogram with product name and version
//   - [PrintSymbol] — single-line "▲ BlueFunda" mark for PS1 / log prefixes
//   - [AbaperCompact] — 3-line compact AB pixel-font mark for the ABAPer CLI
//
// Color is auto-disabled when stdout is not a TTY or NO_COLOR is set.
// Override with [NoColor].
package banner
