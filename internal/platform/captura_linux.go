//go:build linux

package platform

import "fmt"

// Uma placa em modo gadget nao tem teclado nem mouse proprios para observar:
// ela e o teclado e o mouse de outra maquina. Servidor, aqui, nao existe.
func newCapture() (Capture, error) {
	return nil, fmt.Errorf("esta máquina só sabe receber: não há entrada local para compartilhar")
}
