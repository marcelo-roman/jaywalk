# flit

Um teclado e um mouse para várias máquinas. O ponteiro sai pela borda de uma
tela e entra na outra, e o que você digita vai junto. Windows e macOS, sem
interface: um binário e um arquivo de configuração.

É o que o Synergy faz, na parte que se usa todo dia.

## Como funciona

Uma máquina é o **servidor**: a que tem o teclado e o mouse de verdade. Ela
observa a entrada com um gancho do sistema (`SetWindowsHookEx` no Windows,
`CGEventTap` no macOS). Enquanto o ponteiro está na tela dela, ela só olha.

Quando o ponteiro encosta numa borda que tem vizinho, a coisa vira: o servidor
passa a **engolir** a entrada local, esconde o ponteiro daqui, e manda cada
movimento, clique e tecla para o cliente do outro lado. O cliente reinjeta
tudo (`SendInput` no Windows, `CGEventPost` no macOS). O ponteiro do servidor
fica parado no meio da tela o tempo todo; o que anda é a posição virtual que o
servidor mantém dentro da tela do cliente.

Teclas viajam como **usage HID**, não como caractere nem como scancode de uma
plataforma só. A tecla física é a mesma dos dois lados, qualquer que seja o
layout instalado em cada máquina.

O tráfego é selado com AES-GCM a partir de um segredo compartilhado. Sem isso,
qualquer um na mesma rede digitaria na sua máquina.

## Instalação

```bash
go build -o flit ./cmd/flit
```

No macOS precisa de cgo, então compile no próprio Mac
(`CGO_ENABLED=1 go build ./cmd/flit`). Para Windows dá para cruzar de qualquer
lugar: `make dist`.

## Uso

Em uma máquina só, para gerar o segredo:

```bash
flit keygen
```

Copie o arquivo que ele escreveu para todas as máquinas (ou exporte o mesmo
valor em `FLIT_SECRET`).

No servidor, um `flit.yaml` como o de `flit.example.yaml`, e:

```bash
flit server
```

Em cada cliente, com o mesmo segredo:

```bash
flit client -name dell
```

O nome do cliente precisa existir no layout do servidor. Sem `-name`, vale o
hostname. Sem `-connect`, ele procura o servidor na rede.

```
flit discover   # os servidores que responderam na rede
flit doctor     # o que está configurado, e se o sistema deixa ler a entrada
flit version
```

## Achando o servidor

O servidor se anuncia como `_flit._tcp` por mDNS, e o cliente sem endereço vai
atrás:

```
$ flit discover
mba              192.168.0.55:24801    mba,dell,studio
```

Isso vale principalmente onde o nome não ajuda: um Mac responde por
`nome.local` de fábrica, mas um Windows não anuncia o próprio nome — com o
`flit` anunciando, tanto faz de que lado está o servidor.

O responder é do próprio `flit` e só responde por nomes abaixo de
`_flit._tcp`, então convive com o Bonjour do macOS e com o que o Windows já
tiver. Quando mais de um servidor responde, `client.server: <nome>` escolhe.
`advertise: false` desliga o anúncio.

Descobrir não é confiar: quem responde só diz um endereço, e quem não tem o
segredo não passa do aperto de mão. Um servidor falso na rede faz o cliente
tentar e desistir, nada além disso.

Nem toda rede deixa. Duas armadilhas que aparecem na prática:

- **Um túnel rouba a rota do multicast.** Com Tailscale, Zscaler e afins, a
  rota de `224.0.0.0/4` costuma apontar para a `utun`, e a pergunta some
  dentro do túnel. O `flit` manda por todas as interfaces justamente por isso,
  mas um Wi-Fi que filtra multicast de cliente ainda derruba a de ida.
- **Multicast costuma ser assimétrico.** Dá para uma máquina ser encontrada e
  não conseguir encontrar ninguém. Quando isso acontecer, `connect: <ip>`
  resolve, e `flit server -v` mostra em quais interfaces o anúncio entrou.

## Layout

```yaml
server:
  screens:
    mba:
      right: dell
    dell:
      down: studio
```

Cada vizinhança é dita uma vez: o caminho de volta é preenchido sozinho, e o
servidor recusa um layout onde alguma tela não tem como ser alcançada. A altura
em que o ponteiro sai é a altura em que ele entra, proporcional ao tamanho das
duas telas, então telas de resoluções diferentes se alinham.

## Saídas de emergência

- **`ctrl+alt+f12`** traz o ponteiro de volta para o servidor. Funciona mesmo
  com o ponteiro em outra máquina, porque o servidor vê todas as teclas antes
  de mandá-las adiante. Configurável em `home_hotkey`.
- **`lock_hotkey`** trava o ponteiro na tela em que ele está.
- Cliente que cai, trava ou para de responder devolve o ponteiro sozinho: o
  servidor faz ping a cada 2s e desiste em 8s.
- O ponteiro não atravessa com botão apertado, a não ser que
  `switch_while_held` diga o contrário.

## Permissões

**macOS** pede Acessibilidade para ler e injetar entrada: Ajustes do Sistema >
Privacidade e Segurança > Acessibilidade, e marque o binário (ou o terminal
que o executa). Sem isso o `flit` avisa e sai.

**Windows** não pede nada, mas um gancho de baixo nível de um processo comum
não enxerga o que roda como administrador. Se o servidor precisa mandar teclas
para uma janela elevada, rode o `flit` elevado também. `ctrl+alt+del` e
`win+l` nunca podem ser interceptados: são do sistema.

## O que não faz

Área de transferência, arrastar arquivo entre máquinas, TLS com certificado, e
nada de interface gráfica.

## Layout do código

```
cmd/flit            a linha de comando
internal/wire       o protocolo: quadros selados e as mensagens
internal/geom       retângulos, bordas e a conta de onde o ponteiro entra
internal/layout     o grafo de quem é vizinho de quem
internal/hid        as tabelas de tecla: usage HID <-> scancode <-> virtual key
internal/platform   os ganchos e a injeção de cada sistema
internal/server     quem decide para qual tela a entrada vai
internal/client     quem recebe e reinjeta
```

`internal/platform/fake` é um teclado e um mouse de mentira, o que deixa o
servidor e o cliente serem testados inteiros, um contra o outro, sem desktop
nenhum: `go test ./...`.
