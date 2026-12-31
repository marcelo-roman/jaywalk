# Privacidade

[English](privacy.md) · **Português** · [Español](privacy.es.md)

O Jaywalk não tem conta nem anúncios. Os dados do mouse, do teclado, da área de transferência e dos arquivos vão diretamente de uma máquina para a outra, criptografados, sem servidor externo.

As configurações, o segredo, as chaves e o log ficam no seu computador, em `%APPDATA%\jaywalk`, ou em `%USERPROFILE%\.jaywalk` no pacote da Microsoft Store. Na primeira execução, o pacote copia as configurações do programa instalado. Essa pasta não é removida na desinstalação. Ela contém as chaves das suas máquinas: apague-a se não precisar mais dela.

## Estatísticas de uso

As estatísticas ficam **desativadas por padrão**. O instalador ou a janela pergunta uma vez. Todos os recursos funcionam com as duas respostas. Para alterar a escolha: **Configurações > Privacidade > Estatísticas anônimas de uso**. Desativar também descarta os dados que aguardavam envio. Somente o programa com janela, no Windows, tem estatísticas.

Finalidade: número de usuários, recursos mais usados e problemas mais frequentes.

### Dados enviados

| Evento | Detalhes | Valores |
| --- | --- | --- |
| `app_opened` | `role`: função da máquina | `server`, `client` |
| `page_opened` | `page`: página da janela | `screens`, `connection`, `settings`, `privacy`, `diagnostics`, `about`, `files` |
| `action` | `action`: ação executada; `outcome`: resultado | `machine_added`, `machine_deleted`, `files_sent`, `files_pasted`, `paused`, `role_changed`, `updated`; `done`, `failed`, `cancelled` |
| `in_use` | `machines`: número de máquinas conectadas, uma vez por dia | `1` a `5`, em que 5 significa 5 ou mais |
| `problem` | `problem`: tipo do problema, sem a mensagem | `no_server`, `many_servers`, `server_silent`, `wrong_secret`, `other_version`, `not_accepted`, `stopped`, `update_failed`, `settings_failed` |

Cada evento também contém a hora, as versões do Jaywalk e do Windows, o idioma da janela e um número aleatório. O número fica na memória e muda a cada execução do Jaywalk.

### Dados nunca enviados

Texto digitado, posição do ponteiro, conteúdo da área de transferência, nomes e conteúdo de arquivos, nomes e endereços das máquinas, chaves e segredos, mensagens de erro e qualquer identificador do usuário ou do computador.

### Destino

[Aptabase](https://aptabase.com), um serviço de estatísticas de código aberto, em servidores na União Europeia. O Aptabase usa o endereço da conexão para determinar o país e a região, e não armazena o endereço. Para contar os usuários por dia, ele converte o endereço em um código, com um segredo que muda todos os dias e depois é apagado. Depois disso, o código não pode ser associado a uma pessoa nem a outro dia. Os eventos são armazenados por até 5 anos. Como são anônimos, não podem ser apagados individualmente. Veja a [política de privacidade](https://aptabase.com/legal/privacy) do Aptabase.

O código está em [internal/stats](../internal/stats). Um teste falha se um evento não estiver nesta página. Um programa compilado do código-fonte não tem a chave do serviço e não envia nada.

## Outras conexões

| Destino | Quando | Finalidade |
| --- | --- | --- |
| Suas outras máquinas | Com o Jaywalk em execução | Compartilhar o mouse, o teclado, a área de transferência e os arquivos |
| Rede local | Com o Jaywalk em execução | O servidor anuncia o nome dele para a descoberta. Para desativar: **Configurações > Conexão > Descoberta na rede** |
| DNS da sua rede | Quando um cliente procura o servidor | Encontrar um servidor registrado no DNS |
| GitHub | A cada 12 horas, se as atualizações estiverem ativadas. Nunca no pacote da Microsoft Store | Encontrar e baixar novas versões |
| `marceloroman.com.br` e GitHub | Quando você executa o comando de instalação | Baixar o script e o programa |

O GitHub publica o número de downloads de cada arquivo, sem dados de quem baixou. Cada script de instalação baixa a própria lista de hashes, então esse número mostra quantas vezes o script foi usado. Os scripts não enviam outros dados. A Microsoft informa ao autor o número de instalações e falhas da loja, conforme a [política de privacidade da Microsoft](https://privacy.microsoft.com/privacystatement).

## Dados mantidos na máquina

As configurações, as chaves, o log e a lista dos últimos 200 arquivos enviados e recebidos ficam na máquina. A lista está em `files.json`, ao lado das configurações. Para limpar: **Arquivos**, botão da lixeira. Os arquivos não são excluídos.

## Dúvidas

[Abra uma issue](https://github.com/marcelo-roman/jaywalk/issues).
