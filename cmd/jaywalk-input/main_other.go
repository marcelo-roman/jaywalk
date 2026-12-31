//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "jaywalk-input: only Windows needs this program")
	os.Exit(1)
}
