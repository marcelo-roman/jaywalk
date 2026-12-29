//go:build !windows

package main

import "fmt"

func runService(args []string) error {
	return fmt.Errorf("the service was a Windows thing, and is not part of this version")
}
