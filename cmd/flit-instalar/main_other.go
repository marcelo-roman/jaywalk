//go:build !windows

// Command flit-instalar is the Windows installer. Everywhere else it only says
// so, because there is nothing here for it to do.
package main

import "fmt"

func main() { fmt.Println("o instalador do flit é para Windows") }
