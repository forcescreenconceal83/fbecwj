// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package main

import (
	"fmt"
	"os"

	"github.com/yourorg/janus/internal/verification"
)

func main() {
	if err := verification.RunVerifierCLI(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
