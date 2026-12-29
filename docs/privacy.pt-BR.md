# Privacidade

[English](privacy.md) · **Português** · [Español](privacy.es.md)

O Jaywalk não tem conta nem anúncios. O mouse, o teclado, a área de transferência e os arquivos vão direto de uma máquina sua para a outra, criptografados, e nunca passam por um servidor nosso nem de ninguém.

O que ele sabe fica no seu computador, em `%APPDATA%\jaywalk`, ou em `%USERPROFILE%\.jaywalk` se você instalou pela Microsoft Store. O pacote da loja copia as configurações do programa instalado na primeira vez que abre. Desinstalar deixa essa pasta, que tem as chaves das suas máquinas: apague se não precisar mais dela.

## Estatísticas de uso

Elas ficam **desligadas até você dizer sim**. O instalador pergunta, ou a janela pergunta uma vez, e tudo funciona igual, qualquer que seja a resposta. Mude de ideia quando quiser em **Configurações > Estatísticas anônimas de uso**: desligar também descarta o que esperava para ser enviado. Só o programa com janela, no Windows, tem isso.

Elas respondem a três perguntas: quantas pessoas usam o Jaywalk, quais recursos vale a pena melhorar e quais problemas acontecem por aí.

### Tudo o que é enviado

| Evento | Detalhes | Valores |
| --- | --- | --- |
| `app_opened` | `role`: o que a máquina faz | `server`, `client` |
| `page_opened` | `page`: a página da janela | `screens`, `connection`, `settings`, `about` |
| `action` | `action`: o que você fez; `outcome`: como terminou | `machine_added`, `machine_deleted`, `files_sent`, `files_pasted`, `paused`, `role_changed`, `updated`; `done`, `failed`, `cancelled` |
| `in_use` | `machines`: quantas estão conectadas, uma vez por dia | `1` a `5`, em que 5 é 5 ou mais |
| `problem` | `problem`: o tipo do problema, sem a mensagem | `no_server`, `many_servers`, `server_silent`, `wrong_secret`, `other_version`, `not_accepted`, `stopped`, `update_failed`, `settings_failed` |

Cada evento também leva a hora, as versões do Jaywalk e do Windows, o idioma da janela e um número aleatório que vive na memória e muda cada vez que o Jaywalk abre.

### O que nunca é enviado

O que você digita, por onde o mouse passa, o que você copia, os nomes e o conteúdo dos arquivos, os nomes e os endereços das suas máquinas, chaves e segredos, mensagens de erro, um identificador seu ou do seu computador.

### Para onde vai

Para o [Aptabase](https://aptabase.com), um serviço de código aberto feito para estatísticas privadas, em servidores na União Europeia. Ele descobre o país e a região pelo endereço da conexão e não guarda o endereço. Para contar quantas pessoas usaram o programa em um dia, ele transforma o endereço em um código, com um segredo que muda todo dia e depois é apagado: a partir daí, o código não pode ser ligado a você nem a outro dia. Os eventos ficam guardados por até 5 anos e, como ninguém sabe de quem são, não podem ser apagados um a um. Veja a [política de privacidade](https://aptabase.com/legal/privacy) dele.

O código está em [internal/stats](../internal/stats). Um teste falha se faltar um evento nesta página. O programa que você compila do código-fonte não tem chave, então não pergunta nem envia nada.

## Outras conexões

| Para | Quando | Por quê |
| --- | --- | --- |
| Suas outras máquinas | Com o Jaywalk aberto | Para compartilhar o mouse, o teclado, a área de transferência e os arquivos |
| A rede local | Com o Jaywalk aberto | A máquina que tem o mouse anuncia o nome dela, para as outras a encontrarem. Desligue em **Conexão > Aparecer na rede** |
| O DNS da sua rede | Quando uma máquina procura o servidor | Para encontrar um servidor que a sua empresa ou você registrou lá |
| GitHub | A cada 12 horas, a não ser que você desligue as atualizações. Nunca no pacote da Microsoft Store | Para encontrar e baixar versões novas |

O GitHub conta quantas vezes cada instalador foi baixado. Esse número é público e não diz nada sobre quem baixou. A Microsoft Store dá ao autor os números dela de instalações e falhas, conforme a [política de privacidade da Microsoft](https://privacy.microsoft.com/privacystatement).

## Dúvidas

[Abra uma issue](https://github.com/marcelo-roman/jaywalk/issues).
