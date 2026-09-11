//go:build windows

package main

import (
	"flag"
	"fmt"
	"path/filepath"
	"time"

	"flit/internal/sessao"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const nomeDoServico = "flit"

// O servico existe por um motivo so: a tela de bloqueio. O Windows guarda a
// area de trabalho segura de processos comuns, e nenhum programa de usuario
// injeta teclado ou mouse nela. Um servico do sistema consegue -- mas servicos
// vivem na sessao 0, que nao ve a tela de ninguem. A saida e o servico criar um
// processo do sistema *dentro* da sessao da pessoa: esse processo alcanca as
// duas areas de trabalho, a normal e a segura.
func runServico(args []string) error {
	fs := flag.NewFlagSet("servico", flag.ExitOnError)
	cfgPath := fs.String("c", "", "arquivo de configuração que o trabalhador vai usar")
	fs.Parse(args)

	comando := "ajuda"
	if fs.NArg() > 0 {
		comando = fs.Arg(0)
	}
	switch comando {
	case "instalar":
		return instalarServico(*cfgPath)
	case "remover":
		return removerServico()
	case "rodar":
		return svc.Run(nomeDoServico, &servico{config: *cfgPath})
	case "estado":
		return estadoDoServico()
	}
	fmt.Println("uso: flit servico instalar | remover | estado")
	return nil
}

type servico struct{ config string }

func (s *servico) Execute(args []string, pedidos <-chan svc.ChangeRequest, estado chan<- svc.Status) (bool, uint32) {
	estado <- svc.Status{State: svc.StartPending}
	parar := make(chan struct{})
	go s.supervisionar(parar)
	estado <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}

	for p := range pedidos {
		switch p.Cmd {
		case svc.Interrogate:
			estado <- p.CurrentStatus
		case svc.Stop, svc.Shutdown:
			close(parar)
			estado <- svc.Status{State: svc.StopPending}
			return false, 0
		}
	}
	return false, 0
}

// supervisionar mantem um flit vivo dentro da sessao de quem esta na maquina,
// e o refaz quando a pessoa troca de usuario ou quando ele morre.
func (s *servico) supervisionar(parar <-chan struct{}) {
	exe := sessao.Eu()
	config := s.config
	if config == "" {
		config = filepath.Join(filepath.Dir(exe), "flit.yaml")
	}
	var pid uint32
	var onde uint32 = sessao.SemSessao

	for {
		select {
		case <-parar:
			sessao.Matar(pid)
			return
		case <-time.After(3 * time.Second):
		}

		atual := sessao.Ativa()
		if atual == sessao.SemSessao {
			continue
		}
		if pid != 0 && onde == atual && sessao.Vivo(pid) {
			continue
		}
		if pid != 0 {
			sessao.Matar(pid)
		}
		novo, err := sessao.Lancar(exe, []string{"app", "-c", config, "-background"}, atual, "Default")
		if err != nil {
			continue
		}
		pid, onde = novo, atual
	}
}

func instalarServico(config string) error {
	if !souAdministrador() {
		return reexecutarComoAdmin("servico", "instalar", "-c", config)
	}
	exe := sessao.Eu()
	if config == "" {
		config = filepath.Join(filepath.Dir(exe), "flit.yaml")
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	if velho, err := m.OpenService(nomeDoServico); err == nil {
		velho.Control(svc.Stop)
		velho.Delete()
		velho.Close()
		time.Sleep(time.Second)
	}
	novo, err := m.CreateService(nomeDoServico, exe, mgr.Config{
		DisplayName:      "flit",
		Description:      "Compartilha teclado e mouse, inclusive na tela de bloqueio.",
		StartType:        mgr.StartAutomatic,
		ServiceStartName: "LocalSystem",
	}, "servico", "rodar", "-c", config)
	if err != nil {
		return fmt.Errorf("criando o serviço: %w", err)
	}
	defer novo.Close()
	if err := novo.Start(); err != nil {
		return fmt.Errorf("iniciando o serviço: %w", err)
	}
	fmt.Println("serviço instalado e rodando")
	return nil
}

func removerServico() error {
	if !souAdministrador() {
		return reexecutarComoAdmin("servico", "remover")
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(nomeDoServico)
	if err != nil {
		fmt.Println("o serviço não está instalado")
		return nil
	}
	defer s.Close()
	s.Control(svc.Stop)
	time.Sleep(time.Second)
	if err := s.Delete(); err != nil {
		return err
	}
	fmt.Println("serviço removido")
	return nil
}

func estadoDoServico() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(nomeDoServico)
	if err != nil {
		fmt.Println("serviço: não instalado")
		return nil
	}
	defer s.Close()
	st, err := s.Query()
	if err != nil {
		return err
	}
	fmt.Printf("serviço: estado %d, pid %d\n", st.State, st.ProcessId)
	return nil
}

func souAdministrador() bool {
	var sid *windows.SID
	if err := windows.AllocateAndInitializeSid(&windows.SECURITY_NT_AUTHORITY, 2,
		windows.SECURITY_BUILTIN_DOMAIN_RID, windows.DOMAIN_ALIAS_RID_ADMINS,
		0, 0, 0, 0, 0, 0, &sid); err != nil {
		return false
	}
	defer windows.FreeSid(sid)
	membro, err := windows.Token(0).IsMember(sid)
	return err == nil && membro
}

// reexecutarComoAdmin pede elevacao e repete o comando, porque instalar servico
// exige administrador e nao ha como pedir isso depois de comecar.
func reexecutarComoAdmin(args ...string) error {
	exe := sessao.Eu()
	linha := ""
	for _, a := range args {
		if a == "" {
			continue
		}
		if linha != "" {
			linha += " "
		}
		linha += windows.EscapeArg(a)
	}
	err := windows.ShellExecute(0,
		windows.StringToUTF16Ptr("runas"),
		windows.StringToUTF16Ptr(exe),
		windows.StringToUTF16Ptr(linha),
		nil, 0)
	if err != nil {
		return fmt.Errorf("preciso de administrador e não consegui pedir: %w", err)
	}
	fmt.Println("pedido de administrador enviado")
	return nil
}
