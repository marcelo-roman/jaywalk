package main

import (
	"os"

	"github.com/marcelo-roman/jaywalk/internal/assist"
	"github.com/marcelo-roman/jaywalk/internal/platform"
)

func main() {
	if len(os.Args) != 2 {
		os.Exit(2)
	}
	conn, err := assist.Dial(os.Args[1])
	if err != nil {
		os.Exit(1)
	}
	in, err := platform.NewInjector()
	if err != nil {
		os.Exit(1)
	}
	assist.Serve(conn, platform.NewCapture, in)
}
