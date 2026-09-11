//go:build !windows

package main

import "fmt"

func runServico(args []string) error {
	return fmt.Errorf("o serviço é do Windows: é lá que a tela de bloqueio guarda a entrada")
}
