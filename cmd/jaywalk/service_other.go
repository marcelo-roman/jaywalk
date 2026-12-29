//go:build !windows

package main

import "fmt"

func runService(args []string) error {
	return fmt.Errorf("the service is a Windows thing: that is where the lock screen keeps input to itself")
}
