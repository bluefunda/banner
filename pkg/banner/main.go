package banner

import "fmt"

// "BLUE" in vivid bright-blue block art (≈ brand #1E64E7).
const mainBlue = `  ██████╗ ██╗     ██╗   ██╗███████╗
  ██╔══██╗██║     ██║   ██║██╔════╝
  ██████╔╝██║     ██║   ██║█████╗
  ██╔══██╗██║     ██║   ██║██╔══╝
  ██████╔╝███████╗╚██████╔╝███████╗
  ╚═════╝ ╚══════╝ ╚═════╝ ╚══════╝`

// "FUNDA" in dark-navy block art (≈ brand #1A305F).
const mainFunda = `  ███████╗██╗   ██╗███╗   ██╗██████╗  █████╗
  ██╔════╝██║   ██║████╗  ██║██╔══██╗██╔══██╗
  █████╗  ██║   ██║██╔██╗ ██║██║  ██║███████║
  ██╔══╝  ██║   ██║██║╚██╗██║██║  ██║██╔══██║
  ██║     ╚██████╔╝██║ ╚████║██████╔╝██║  ██║
  ╚═╝      ╚═════╝ ╚═╝  ╚═══╝╚═════╝ ╚═╝  ╚═╝`

const mainTagline = "  Enterprise SAP Solutions · bluefunda.com"

// PrintMain prints the full stacked BlueFunda logo to stdout.
func PrintMain() {
	fmt.Println(color(ansiBrightBlue, mainBlue))
	fmt.Println()
	fmt.Println(color(ansiNavy, mainFunda))
	fmt.Println()
	fmt.Println(color(ansiDimBlue, mainTagline))
}
