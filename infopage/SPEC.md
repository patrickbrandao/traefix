# Traefix Infopage — especificação

Página que mostra a quem acessa tudo o que o navegador e a conexão revelam a um site: o que o próprio
navegador informa (APIs JavaScript) e o que o Traefix calcula da conexão e envia ao backend nos
cabeçalhos `X-Traefix-*`. Serve de vitrine e de ferramenta de teste para o fingerprint do Traefix.

- Código: esta pasta (`infopage/`), módulo Go próprio `github.com/patrickbrandao/traefix/infopage`,
  fora do módulo do Traefix (não entra no `go test ./...` da raiz).
- Origem: fork de [traefik/whoami](https://github.com/traefik/whoami) @ `1ce75d0`, renomeado de
  `whoami` para `infopage` em tudo (binário, módulo, serviço gRPC `infopage.Infopage`, variáveis
  `INFOPAGE_*`). Licença Apache 2.0 mantida; origem e alterações em `NOTICE`.
- Imagem: `docker.io/tmsoftbrasil/traefix-infopage` (pública), `linux/amd64` + `linux/arm64`.
- Produção de teste: https://infopage.traefix.tmsoft.com.br, container `traefix-infopage` no servidor
  de testes (script `setup-917-traefix-infopage.sh` em `tmsoft-servers/tmsoft-traefix`).

## Comportamento do servidor

Mantém todas as rotas do whoami (`/`, `/api`, `/bench`, `/data`, `/echo`, `/health`, `/openapi.yaml`,
gRPC). Acrescenta:

| Rota | Comportamento |
|---|---|
| `/` | `GET` com `Accept` contendo `text/html` (navegador) recebe a página; os demais (curl, scripts) recebem o texto do whoami. `?format=html` ou `?format=text` força um dos dois. |
| `/assets/*` | `app.js` e `style.css` embutidos no binário (`static/`, `go:embed`). Sem listagem de diretório. |
| `/api` | JSON do whoami com os campos novos `proto`, `prefix`, `time` (RFC 3339 UTC) e `score` (pontuação passiva). |
| `/api/session` | Requisições da sessão do cookie `infopage_sid` (veja "Requisições da sessão"), em JSON: número, horário, método, caminho, `Sec-Fetch-Dest`, status, protocolo, ID da conexão, `accepted`, `req_seq`, transporte e o `X-Traefix-Timing`. Nunca devolve o identificador da sessão. `no-store`. |
| `/info.md` | Todos os parâmetros da requisição em Markdown, uma linha `- chave: valor` por parâmetro sob `## seção`: `infopage`, `server`, `request` (com `query.*` e os nomes dos cookies), `tls` (só com TLS no próprio infopage), `header`, `header_order` (do `<prefixo>Header-Order`), `traefix` (cada cabeçalho com o prefixo, em minúsculas, e os campos `chave=valor` separados: `traefix.timing.tcp_rtt_us`), `client`, `derived` (o que o infopage calcula desses cabeçalhos: nomes, somas e leituras, em `derived.go`), `analysis` (a avaliação TCP/IP, com `state`, `name`, `value` e `text` por item), `manifest` (todo atributo possível de IP, TCP, UDP, QUIC, TLS, HTTP/2 e HTTP/3 com o estado `present`, `absent`, `not_collected` ou `not_applicable`, as mesmas linhas em toda requisição, veja [MANIFEST.md](MANIFEST.md)), `score`, `rule` (cada regra da pontuação), `session` (com o cookie) e `env` (só com `env=true`). Quebras de linha viram `\n`. Formato `infopage.info/v1`; código em `info.go`. |
| `/info.json` | Os mesmos parâmetros, em `{version, sections, params}`, com `params` plano (`"traefix.tls.ver": "1.3"`). |
| texto (curl) | Acrescenta `Automation-Score`, `Automation-Known-TLS` e uma linha `Automation-Rule` por regra com pontos. |

- A página recebe os dados da **própria requisição de navegação**, embutidos no HTML como JSON
  (`<script id="infopage-data" type="application/json">`), e não de um `fetch` posterior: o `fetch` tem
  outros `Accept`, `Sec-Fetch-*` e outro JA4H.
- Opção `-prefix` / `INFOPAGE_HEADER_PREFIX` (padrão `X-Traefix-`): o mesmo valor de
  `fingerprint.headerPrefix` do entrypoint.
- Segurança: CSP `default-src 'none'` com `script-src`/`style-src 'self'`, `no-store`, `nosniff`,
  `Referrer-Policy: no-referrer`. O JSON escapa `<`, `>` e `&`; o JavaScript escreve tudo com
  `textContent`, nunca `innerHTML`.

## Página

HTML, CSS e JavaScript simples e estáticos, sem framework nem build, sem recursos externos. Largura
fixa de 880 px centralizada (fluida abaixo disso), tema claro/escuro por `prefers-color-scheme`. Textos
em português do Brasil. A aba ativa fica no fragmento (`#tecnico`, `#links`).

### Aba "Resumo" (para pessoas)

1. **Destaque**: IP, navegador (nome e versão principal) e sistema operacional.
2. **Pontuação de automação** ([SCORE.md](SCORE.md)): índice 0–100 não calibrado, faixa, papel (navegador,
   navegador por proxy ou SOCKS, automação declarada, robô verificado ou não), cobertura, TLS reconhecido, relay/datacenter/robô pelo
   endereço; tabela com **todos** os itens analisados, agrupados por família (valor observado, esperado,
   resultado e pontos), a soma bruta e a soma com teto de cada família, o total `S`, o índice `R` com a fórmula
   e a cobertura; no fim, a **avaliação completa** (resultado, papel, itens com e sem dado, o que pesou para cada
   lado, tetos aplicados).
3. **Sua conexão**: endereço e família (IPv4/IPv6), porta de origem, protocolo HTTP (`X-Traefix-Proto`),
   TLS (versão, cifra, grupo, SNI), latência (`rtt_us` do Transport ou `tcp_rtt_us` do Timing),
   saltos, sistema sugerido pelo TTL inicial, tipo de rede do navegador, ID da conexão.
4. **Linha do tempo da conexão** (TCP): SYN (estimado: aceite menos a volta TCP), ACK, primeiro byte do
   ClientHello, ClientHello completo, resposta do servidor, Finished do cliente, fim do handshake e a requisição,
   cada um com o horário UTC em microssegundos (`accepted` do `X-Traefix-Transport` mais os tempos do
   `X-Traefix-Timing`), a distância desde o SYN e a diferença para o marco anterior; barra proporcional; volta TCP,
   volta TLS, diferença e atraso do primeiro byte com os limiares; tempos do navegador (Navigation Timing) só para
   comparação; diagnóstico "Conexão direta", "Indício fraco", "Indício de proxy (em observação)", "Proxy ou SOCKS
   no caminho" ou "Relay de privacidade" pela regra TIME-RELAY ([SCORE.md](SCORE.md) §4.5). Com `rtt_min_us`, a
   menor volta dos dados e a sua diferença para a volta do handshake, com o limiar da regra TIME-HANDSHAKE, que
   também leva ao diagnóstico "Indício de proxy (em observação)" quando o TIME-RELAY nada acusa. Em HTTP/3, o
   Initial, o fim do handshake QUIC e a requisição.
   Na tabela da pontuação, a regra TIME-RELAY mostra embaixo uma barra com a duração de cada parte (handshake TCP,
   ACK → ClientHello, ClientHello → resposta, volta TLS, fim do handshake → requisição). O que denuncia proxy fica
   em vermelho: a espera do ClientHello acima de 5 ms e o que a volta TLS passou da volta TCP; com só um dos dois
   sinais, em laranja. Na régua da linha do tempo, os mesmos trechos ficam vermelhos ou laranja.
   Pílulas: verde = ideal/OK, azul = normal/informativo, âmbar = atípico, laranja = contradição/atenção,
   vermelho = declarado/alerta, cinza = sem dado.
5. **Requisições desta sessão**: as requisições que o servidor recebeu deste navegador nos últimos 30 minutos
   (`/api/session`, lido depois do `load`, com botão "Atualizar"), agrupadas por conexão (protocolo, TCP ou QUIC,
   horário de abertura, ID). Cada requisição mostra número, horário, método e caminho, tipo, status, posição na
   conexão (`req_seq`) e o tempo após o aceite; aberta, mostra a **própria linha do tempo**, com a mesma régua
   numerada do item 4. Numa conexão reaproveitada os marcos do handshake são os da abertura e o último é a
   requisição. A requisição da página atual vem aberta e marcada.
6. **MTU estimado** ([CRITERIA.md](CRITERIA.md), "MTU estimado"): base (MSS do SYN ou `max_udp_payload` do
   QUIC), + TCP 20 ou UDP 8, + IPv4 20 ou IPv6 40, nota de 0 a 100 pela régua (1500 = 100, PPPoE 1480–1492 =
   90–95, 1340 = 0) e a régua desenhada. Não entra na pontuação de automação.
7. **Seu navegador e dispositivo**: navegador, sistema, dispositivo/modelo, arquitetura, idiomas, fuso,
   tela, janela, tema, toque, núcleos, memória, GPU (WebGL), cookies. A latência é a do caminho
   (`rtt_min_us`, `tcp_rtt_us`…), não o RTT suavizado. Em TCP com `rtt_min_us`, o cartão "Sua conexão" mostra as
   duas voltas, "nos dados" (`rtt_min_us`) e "no handshake" (`tcp_rtt_us`): um proxy que segura o ACK do handshake
   deixa a segunda maior.
8. **Avaliação TCP/IP**: latência, latência do handshake, MTU estimado, escala de janela, SACK, timestamps, ECN, saltos, DF, opções IP,
   DSCP e reenvios, com `OK` / `Info` / `Atenção` / `Alerta` pelos critérios de
   [CRITERIA.md](CRITERIA.md). A maior parte é `Info`: descreve o sistema, não a qualidade.
9. **Sinais** (`OK` / `Atenção` / `Alerta`), coerência entre o que o navegador diz e o que a conexão
   mostra:
   - `navigator.webdriver` (automação);
   - versão do TLS; troca de chaves pós-quântica (`MLKEM`); sessão retomada; ECH aceito;
   - sistema do `User-Agent` contra `ttl_init` (64 = Linux/Android/macOS/iOS, 128 = Windows);
   - relay/proxy TCP: `rtt_gap_us` > 30 ms e > 50% de `tcp_rtt_us`, mais estrito que a regra da página
     *Fingerprint Signals* (15–20 ms e 30%, pensada para várias conexões agregadas);
   - Chromium sem Client Hints; GPC/DNT; cookies desativados; relógio com mais de 60 s de diferença
     (`Alerta` acima de 5 min).
10. **Impressões digitais**: JA4, JA3, JA4H, Akamai H2, JA4T, com explicação leiga (identificam o tipo
   de cliente, não a pessoa). Sem cabeçalhos do Traefix, explica que o fingerprint não está ativo.

### Aba "Técnico" (todos os detalhes)

- **Requisição**: método, URL, host, protocolo no backend, no proxy e no navegador (`nextHopProtocol`),
  RemoteAddr.
- **Cabeçalhos do Traefix** (`<prefixo>*`, ordem alfabética): todo cabeçalho com o prefixo aparece,
  mesmo os que a página ainda não conhece. Valores no formato `chave=valor,…` (Tls, Transport, Timing,
  H2-Detail, H3, Tls-Hello) viram sub-tabela automaticamente.
- **Demais cabeçalhos**: na ordem enviada pelo cliente quando há `<prefixo>Header-Order`.
- **Valores derivados**: as chaves `derived.*` do `/info.md`, calculadas no servidor e embutidas na página
  (`derived` em `infopage-data` e em `/api`; `analysis` traz a avaliação TCP/IP).
- **Manifesto dos protocolos**: as linhas `manifest.*`, com o estado de cada uma em destaque (`manifest` em
  `infopage-data` e em `/api`). Só aparece com cabeçalhos do Traefix.
- **Navegador**: `navigator`, Client Hints de alta entropia, `Intl`, tela, media queries, Network
  Information, Navigation Timing, WebGL, recursos, armazenamento, relógio (diferença para o servidor).
- **Servidor infopage**: nome, hostname, IPs.
- **Regras da pontuação**: todas as regras avaliadas, com valor, esperado, estado e pontos.
- Botões **Copiar JSON** e **Baixar JSON** (`{server, browser, score}`).

### Aba "Links" (endpoints e comandos prontos)

Montada no navegador com o **endereço detectado** (`location.origin`: esquema, host e porta pelos quais o
visitante chegou), para que cada URL e cada comando sirva como está. Todo item tem um botão **Copiar**
(`navigator.clipboard`, com reserva por `execCommand` em HTTP sem TLS).

- **Endereço detectado**: a origem, esquema, host, porta e o endereço do visitante.
- **Páginas**: `/`, `/#tecnico`, `/#links`, `/?format=text`.
- **Endpoints para testes**: `/info.md`, `/info.json`, `section=`, o manifesto, `/api`, `/api/session`, `wait`,
  `/data`, `/bench`, `/health`, `/openapi.yaml` e o WebSocket `/echo` (`wss://` ou `ws://`). O `POST /health`,
  que muda o estado do servidor, fica de fora.
- **Exemplos de curl**, em quatro grupos: o básico (texto, Markdown, seções, `jq`), protocolo e família de
  endereço (`--http1.1`, `--http2`, `--http3-only`, `-4`, `-6`, `--tls-max`, `-A`), comparação de dois clientes
  (`diff` do manifesto) e tempo, vazão e saúde (`-w`, `/data`, `wait`, `/health`). URLs com `?` ou `&` saem
  entre aspas simples.

Um endpoint novo ou um parâmetro novo de consulta pede a linha correspondente em `renderLinks` (`app.js`).

## Requisições da sessão

- Cookie `infopage_sid`: 16 bytes aleatórios em base64url, `HttpOnly`, `SameSite=Lax`, `Secure` em HTTPS, `Path=/`,
  30 minutos. Só uma navegação de página (`text/html`) abre sessão: cliente sem cookie (curl) não ocupa a memória.
  Cookie com formato inválido é ignorado.
- Guarda na memória, por requisição, só o que a linha do tempo usa (campos de até 512 bytes): no máximo 500
  sessões (expiradas saem primeiro, depois a usada há mais tempo) e as 30 requisições mais recentes de cada uma;
  reiniciar o container apaga tudo. Pior caso de alguns MB, dentro dos 64 MB.
- Ficam de fora `/health`, o próprio `/api/session` e o gRPC.

## Pontuação de automação

Especificação e pesos em [SCORE.md](SCORE.md). O servidor calcula as regras passivas (`score.go`) sobre os
cabeçalhos da requisição e as embute em `infopage-data`; o `app.js` acrescenta a família `js` e agrega com os
mesmos tetos e a mesma calibração.

Listas de endereços (`lists.go`), baixadas no início e a cada 24 h (1 h após falha), mantendo a cópia anterior
quando o download falha ou encolhe mais da metade; desligadas com `INFOPAGE_LISTS=0`:

- robôs verificáveis: Google (3 listas), Bing, Apple, OpenAI (GPTBot, OAI-SearchBot, ChatGPT-User),
  DuckDuckGo, Perplexity (2), Common Crawl; Google, Bing e Apple também por DNS reverso e direto (cache 24 h);
- nuvens: AWS, Google Cloud, Oracle, DigitalOcean, Cloudflare;
- iCloud Private Relay (exceção: TCP, TTL e tempo do relay não contam).

Memória: as faixas ficam em 16 bytes por endereço (285 mil só no Private Relay), os downloads são lidos em
streaming e o processo usa `GOMEMLIMIT` de 40 MiB por padrão; no container de 64 MB, pico de 46 MB na
atualização e 37 MB estável (medido com `docker run --memory=64m`). Para proteger o container contra exaustão
remota, o servidor HTTP usa `ReadHeaderTimeout` de 10 s e `IdleTimeout` de 60 s, `/?wait=` tem teto de 30 s e
interrompe ao cancelar o contexto do cliente, `/echo` limita mensagens WebSocket a 64 KiB e `/data` rejeita
(`400 Bad Request`) payloads acima de 100 MB.

Clientes medidos (JA4) vêm da base própria do finger-sniffer (`known_clients.json`) e dos goldens.

## Manifesto dos protocolos

`manifest.go` escreve uma linha para cada atributo que os cabeçalhos IP, TCP, UDP, QUIC, TLS, HTTP/2 e HTTP/3
podem trazer, presente ou não, a partir dos registros da IANA (`registry.go`, gerado dos CSVs). O inventário, os
estados, o que não é coletado e como ler um diff estão em [MANIFEST.md](MANIFEST.md). `/info.md?section=manifest`
(e `/info.json`) responde só essa seção; `section` aceita vários nomes separados por vírgula.

Um registro da IANA que ganha um código novo pede regenerar `registry.go`; um campo novo do Traefix que descreve
um atributo do manifesto pede a linha correspondente em `manifest.go`.

## Valores derivados e avaliação

`derived.go` calcula, só a partir dos cabeçalhos do Traefix, o que as páginas públicas de análise de conexão
mostram prontas; nada é medido de novo. A tabela de equivalência, parâmetro por parâmetro, e os erros dessas
páginas que o infopage não repete estão em [ANALYZERS.md](ANALYZERS.md).

| Grupo | Chaves | De onde |
|---|---|---|
| `derived.ip.*` | `version`, `is_ipv6`, `kind`, `tos`, `dscp_name`, `ecn_name`, `protocol`, `protocol_name`, `header_len`, `ihl`, `payload_len`, `next_header`, `next_header_name`, `rf`, `df`, `mf`, `frag_offset` | `Src-Ip`; `dscp`, `ecn`, `ipopt`, `ip_frag`, `ip6_ext`, `syn_len` do `Transport` |
| `derived.tcp.*` | `flags`, `flags_names`, `data_offset`, `options_len`, `options`, `options_padding`, `wscale_factor`, `rwin_max`, `rwin_ceiling_mbps`, `win_mss_multiple`, `window_raw`, `syn_time_est` | `syn_flags`, `syn_hdr_len`, `syn_opts_hex`, `syn_win`, `syn_wscale`, `syn_mss`, `wnd_snd`, `wscale_snd`, `accepted`, `rtt_syn_us` |
| `derived.mtu.*` | `estimate`, `base`, `payload`, `overhead`, `expected`, `gap`, `grade`, `class`, `reading`, `server`, `server_route` | `syn_mss` ou `max_udp_payload` do `H3`; `mss_adv`, `opt_ts`, `pmtu` |
| `derived.rtt.*` | `path_us`, `path_ms`, `path_source`, `smoothed_ms`, `var_ms` | `rtt_min_us`, `tcp_rtt_us`, `rtt_syn_us`, `quic_min_rtt_us`, `quic_rtt_us`, `rtt_us`, `rttvar_us` |
| `derived.os.*` | `ttl_family`, `tcp_stack`, `user_agent`, `mismatch` | `ttl_init`, `syn_win`, `syn_opts`, `User-Agent` |
| `derived.tls.*` | `version_code`, `legacy_version_code`, `record_version_code`, `ciphers_names`, `exts_names`, `groups_names`, `key_shares_names`, `sigalgs_names`, `sigalgs_cert_names`, `deleg_creds_names`, `versions_names`, `comp_names`, `point_formats_names`, `psk_modes_names`, `cert_compress_names`, `status_req_name`, `max_frag_bytes`, `heartbeat_name`, `peetprint`, `peetprint_hash` | `Tls`, `Tls-Hello` (nomes da IANA em `tlsnames.go`; valor sem nome fica `0xNNNN`) |
| `derived.h2.*` | `akamai_hash`, `settings_names`, `window_update`, `pseudo_names`, `first_headers_flags_names` | `H2`, `H2-Detail` |
| `derived.h3.*` | `settings_names` | `H3` |
| `analysis.<item>.*` | `latency`, `mtu`, `window_scale`, `sack`, `timestamps`, `ecn`, `tfo`, `hops`, `df`, `ip_options`, `ip_ecn`, `dscp`, `retrans` | Critérios de [CRITERIA.md](CRITERIA.md), os mesmos do cartão "Avaliação TCP/IP" |

Uma chave só aparece quando o cabeçalho de origem veio: sem `fingerprint.tcp` não há `derived.tcp.*`.
`derived.tls.peetprint` não sai de um `Tls-Hello` cortado (`truncated=1`).

## Regra de propagação

**Todo recurso novo do Traefix transmitido em cabeçalhos deve ser propagado para o infopage** no mesmo
trabalho que o cria:

1. Aba "Técnico": já aparece sozinho (cabeçalhos com o prefixo). Conferir se o formato é legível; um
   formato novo de valor precisa de parser em `app.js`.
2. Aba "Resumo": quando o valor interessa a uma pessoa, acrescentar a linha amigável (cartão "Sua
   conexão" ou "Impressões digitais"); se ele tem avaliação, a regra em "Avaliação TCP/IP" com o critério
   e a fonte registrados em [CRITERIA.md](CRITERIA.md); se for um sinal de coerência, a regra em
   "Sinais", com o critério da documentação `entrypoints-fingerprint-signals.md`.
3. Atualizar esta especificação, publicar a imagem (`scripts/traefix/infopage-build.sh`) e recriar o
   container no servidor de testes.

## Build e publicação

```bash
cd infopage && make test check               # testes e golangci-lint
make run                                     # local em http://localhost:8080
scripts/traefix/infopage-build.sh            # multi-arch, push :<versão> e :latest
```

No servidor: `bash /root/setup-917-traefix-infopage.sh` (puxa `:latest` e recria o container com as
labels do Traefik).

## Próximos passos

- Sinais que dependem de várias conexões (TCP contra HTTP/3 do mesmo cliente).
- Botão para repetir a medição em HTTP/3 (o navegador só usa h3 após o `Alt-Svc`).
- Medir Windows, Linux, Android, iOS, Safari e Edge para a base de clientes conhecidos.
- ASN, Tor e reputação (iptoasn, lista de saídas Tor, Spamhaus DROP) na família `net`.
