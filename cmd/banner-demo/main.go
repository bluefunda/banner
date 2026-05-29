package main

import (
	"fmt"

	"github.com/bluefunda/banner/pkg/banner"
)

func main() {
	fmt.Println("─── Main Logo ───────────────────────────────────────────")
	banner.PrintMain()

	fmt.Println("\n─── Short Logo ──────────────────────────────────────────")
	banner.PrintShort("ABAPer", "v1.2.0")

	fmt.Println("\n─── Short Logo (other products) ─────────────────────────")
	banner.PrintShort("XPro", "v3.0.1")

	fmt.Println("\n─── Symbol ──────────────────────────────────────────────")
	banner.PrintSymbol()
	fmt.Printf("Symbol() = %q\n", banner.Symbol())

	fmt.Println("\n─── NoColor mode ────────────────────────────────────────")
	banner.NoColor = true
	banner.PrintMain()
	fmt.Println()
	banner.PrintShort("BlueRequests", "v2.1.0")
	fmt.Println()
	banner.PrintSymbol()
}
