//go:build !windows

package setup

import "fmt"

func Restart(role string) error {
	return fmt.Errorf("reiniciar pela tela só está pronto no Windows; aqui, pare e suba o flit à mão")
}
