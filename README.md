<p align="center">
  <img alt="Traefix" title="Traefix" src="docs/traefix/traefix-logo.png" width="260">
</p>

<h1 align="center">Traefix</h1>

<p align="center">
  <strong>Proxy reverso e balanceador de carga com impressão digital dos clientes, WAF embutido,<br/>
  cluster de certificados, malha entre servidores, satélites atrás de NAT e cache HTTP.</strong>
</p>

<p align="center">
  <a href="https://hub.docker.com/r/tmsoftbrasil/traefix"><img alt="Docker" src="https://img.shields.io/badge/docker-tmsoftbrasil%2Ftraefix-2496ED?logo=docker&logoColor=white"></a>
  <img alt="Arquiteturas" src="https://img.shields.io/badge/arch-amd64%20%7C%20arm64-555">
  <img alt="Base" src="https://img.shields.io/badge/base-Traefik%20v3.8-24A1C1">
  <a href="LICENSE.md"><img alt="Licença" src="https://img.shields.io/badge/licen%C3%A7a-MIT-blue.svg"></a>
  <a href="https://infopage.traefix.tmsoft.com.br"><img alt="Infopage" src="https://img.shields.io/badge/demo-infopage-6DB33F"></a>
</p>

---

O **Traefix** é um fork do [Traefik Proxy](https://github.com/traefik/traefik). Tudo o que o Traefik faz
continua funcionando do mesmo jeito (os mesmos providers, labels, arquivos de configuração e painel), e o
Traefix acrescenta recursos de **segurança**, **alta disponibilidade** e **desempenho** que o oficial não
tem ou que só existem na versão paga.

Quem já usa o Traefik troca a imagem por `tmsoftbrasil/traefix` e continua com a mesma configuração; os
recursos novos só entram em ação quando ligados.

## O que o Traefix acrescenta

| Recurso | Para que serve | Capítulo |
|:--------|:---------------|:--------:|
| **Impressão digital (JA3, JA4, JA4H, JA4T, Akamai h2)** | Saber qual programa está do outro lado, mesmo quando ele mente no `User-Agent`; em h1, h2, h2c e h3 | [3](#3--impressão-digital-dos-clientes-fingerprint) |
| **Matchers e `fingerprintList`** | Rotear, bloquear ou liberar clientes pela impressão digital | [4](#4--usando-a-impressão-digital-regras-listas-e-logs) |
| **`forwardAuth` com `failOpen`** | O site continua no ar quando o serviço de autenticação cai | [5](#5--forwardauth-que-não-derruba-o-site-fail-open) |
| **WAF Coraza + OWASP CRS embutidos** | Barrar SQL injection, XSS e varreduras sem plugin nem WASM | [6](#6--waf-coraza-embutido) |
| **`rateLimit` com Valkey, Sentinel e `ipv4Subnet`** | Um limite por visitante, por rede ou por chave, somado entre servidores | [7](#7--rate-limit-um-limite-de-pedidos-por-visitante) |
| **`certStore`** | Certificados em `acme.json`, em diretórios `.pem` por domínio ou no Valkey | [8](#8--onde-os-certificados-ficam-guardados) |
| **Cluster de certificados** | Vários Traefix, um pedido só à CA, desafio HTTP-01 em qualquer servidor | [9](#9--cluster-vários-traefix-dividindo-os-certificados) |
| **Malha entre servidores** | Uma requisição que chega ao servidor errado é entregue ao certo, sem overlay nem VPN | [10](#10--malha-entre-servidores) |
| **Satélite atrás de NAT** | Publicar um servidor de casa ou atrás de CGNAT sem abrir porta | [11](#11--satélite-atrás-de-nat) |
| **Cache HTTP (`httpCache`)** | Respostas repetidas saem da RAM; pedidos simultâneos viram um só ao backend | [12](#12--cache-http) |
| **Infopage** | Uma página que mostra tudo o que o Traefix mediu do visitante | [13](#13--infopage-veja-o-que-o-traefix-enxerga) |
| **Matriz de testes de protocolo** | Registros de DNS para testar IPv4, IPv6, HTTP/1.1, HTTP/2 e HTTP/3 um a um | [14](#14--testando-ipv4-ipv6-tcp-e-udp-os-registros-de-dns) |
| **Métricas novas** | `traefik_fingerprint_*`, `traefik_waf_*`, `traefik_mesh_*`, `traefik_cache_*` e outras | [15](#15--métricas) |

## Início rápido

Para subir o Traefix com HTTPS automático num servidor com Docker, execute:

```Bash
docker network create -d bridge network_public 2>/dev/null;
mkdir -p /storage/traefix/letsencrypt;

docker run \
    -d --restart=always \
    --name traefix \
    --network network_public \
    -p 80:80/tcp -p 443:443/tcp -p 443:443/udp \
    -v /var/run/docker.sock:/var/run/docker.sock:ro \
    -v /storage/traefix/letsencrypt:/letsencrypt \
    tmsoftbrasil/traefix:latest \
        --entrypoints.web.address=:80 \
        --entrypoints.websecure.address=:443 \
        --entrypoints.websecure.http3=true \
        --entrypoints.websecure.fingerprint=true \
        --providers.docker=true \
        --providers.docker.exposedbydefault=false \
        --certificatesresolvers.letsencrypt.acme.email=admin@seudominio.com.br \
        --certificatesresolvers.letsencrypt.acme.storage=/letsencrypt/acme.json \
        --certificatesresolvers.letsencrypt.acme.httpchallenge.entrypoint=web;
```

O capítulo 2 traz a versão completa, com logs, painel, arquivos de configuração e um site de exemplo.

## Como ler este README

Cada capítulo explica um recurso para quem não vive de proxy reverso: primeiro a ideia, com uma
comparação e um desenho, depois os argumentos ou labels prontos para copiar, e por fim os cuidados. Os
exemplos partem do `docker run` do capítulo 2 e acrescentam linhas a ele. A referência completa de cada
opção fica na documentação em [`docs/content/`](docs/content/), indicada no fim de cada capítulo.

Capítulos:

1. [O que é um proxy reverso e onde o Traefix entra](#1--o-que-é-um-proxy-reverso-e-onde-o-traefix-entra)
2. [Rodando o Traefix no Docker](#2--rodando-o-traefix-no-docker)
3. [Impressão digital dos clientes (fingerprint)](#3--impressão-digital-dos-clientes-fingerprint)
4. [Usando a impressão digital: regras, listas e logs](#4--usando-a-impressão-digital-regras-listas-e-logs)
5. [forwardAuth que não derruba o site (fail-open)](#5--forwardauth-que-não-derruba-o-site-fail-open)
6. [WAF Coraza embutido](#6--waf-coraza-embutido)
7. [Rate limit: um limite de pedidos por visitante](#7--rate-limit-um-limite-de-pedidos-por-visitante)
8. [Onde os certificados ficam guardados](#8--onde-os-certificados-ficam-guardados)
9. [Cluster: vários Traefix dividindo os certificados](#9--cluster-vários-traefix-dividindo-os-certificados)
10. [Malha entre servidores](#10--malha-entre-servidores)
11. [Satélite atrás de NAT](#11--satélite-atrás-de-nat)
12. [Cache HTTP](#12--cache-http)
13. [Infopage: veja o que o Traefix enxerga](#13--infopage-veja-o-que-o-traefix-enxerga)
14. [Testando IPv4, IPv6, TCP e UDP: os registros de DNS](#14--testando-ipv4-ipv6-tcp-e-udp-os-registros-de-dns)
15. [Métricas](#15--métricas)
16. [Versões, imagens e manutenção do fork](#16--versões-imagens-e-manutenção-do-fork)
17. [Compilando a partir do código](#17--compilando-a-partir-do-código)
18. [Licença e créditos](#18--licença-e-créditos)

## 1 – O que é um proxy reverso e onde o Traefix entra

Pense num **prédio comercial com uma portaria só**. Os visitantes não sabem em que sala cada empresa
fica: eles chegam na portaria, dizem com quem querem falar e o porteiro os encaminha. O **proxy
reverso** é esse porteiro: todos os acessos da Internet chegam nele (portas 80 e 443), e ele decide,
pelo nome do site e pelo caminho, para qual container ou servidor cada pedido vai.

O Traefik é um porteiro que **lê sozinho a lista de empresas do prédio**: no Docker, cada container
diz nos seus **labels** qual nome atende, e o Traefik monta as rotas sem você editar arquivo nenhum.
O Traefix é esse mesmo porteiro com treinamento extra: ele **reconhece o jeito de cada visitante**,
**barra ataques conhecidos**, **guarda respostas repetidas** e **trabalha em equipe** com os porteiros
de outros prédios.

```mermaid
flowchart LR
    C["Visitante<br/>navegador, app, robo"] --> EP["EntryPoint<br/>porta 80 e 443"]
    subgraph TX["Traefix"]
        EP --> FP["Impressao digital<br/>JA3 JA4 JA4H JA4T"]
        FP --> R["Router<br/>regra Host e Path"]
        R --> MW["Middlewares<br/>WAF, auth, cache"]
        MW --> S["Service<br/>balanceamento"]
    end
    S --> B1["Container A"]
    S --> B2["Container B"]
    S -.->|"malha"| OUT["Outro servidor Traefix"]
```

_legenda: o caminho de uma requisição; as caixas de impressão digital, WAF, cache e malha são do Traefix._

Vocabulário mínimo:

- **EntryPoint**: a porta onde o Traefix escuta, por exemplo `web` na 80 e `websecure` na 443;
- **Router**: a regra que escolhe o destino, por exemplo ``Host(`api.seudominio.com.br`)``;
- **Middleware**: um tratamento no meio do caminho (autenticação, WAF, cache, cabeçalhos);
- **Service**: o grupo de containers que atende o router;
- **Configuração de instalação**: o que se passa ao iniciar o Traefix (os argumentos do `docker run`);
- **Configuração de roteamento**: o que os containers declaram nos labels, lido em tempo real.

## 2 – Rodando o Traefix no Docker

A imagem pública é `tmsoftbrasil/traefix`, para `linux/amd64` e `linux/arm64`. Todos os exemplos
deste README partem do comando abaixo e acrescentam argumentos a ele.

Para criar a rede dos containers e os diretórios persistentes, execute:

```Bash
# Variaveis
NAME=traefix;
DOMAIN=seudominio.com.br;
IMAGE=tmsoftbrasil/traefix:latest;
DATADIR=/storage/$NAME;

# Rede compartilhada entre o Traefix e os containers publicados
docker network create -d bridge network_public 2>/dev/null;

# Diretorios persistentes
mkdir -p $DATADIR/letsencrypt;
mkdir -p $DATADIR/config;
mkdir -p $DATADIR/logs;
```

Para rodar o Traefix com HTTPS automático (Let's Encrypt), HTTP/3 e o painel na porta 8081, execute:

```Bash
# Remover o container anterior
docker rm -f $NAME 2>/dev/null;

# Rodar o Traefix
docker run \
    -d --restart=always \
    --name $NAME -h $NAME.$DOMAIN \
    --network network_public \
    --memory=512m --cpus=2.0 \
    --read-only --tmpfs /tmp \
    -p 80:80/tcp \
    -p 443:443/tcp \
    -p 443:443/udp \
    -p 8081:8081/tcp \
    -v /var/run/docker.sock:/var/run/docker.sock:ro \
    -v $DATADIR/letsencrypt:/letsencrypt \
    -v $DATADIR/config:/config:ro \
    -v $DATADIR/logs:/logs \
    $IMAGE \
        --global.checkNewVersion=false \
        --global.sendAnonymousUsage=false \
        --api.dashboard=true \
        --api.insecure=true \
        --ping=true \
        --log.level=INFO \
        --log.format=json \
        --log.filePath=/logs/error.json \
        --accessLog=true \
        --accessLog.format=json \
        --accessLog.filePath=/logs/access.json \
        --entrypoints.traefik.address=:8081 \
        --entrypoints.web.address=:80 \
        --entrypoints.web.http.redirections.entryPoint.to=websecure \
        --entrypoints.web.http.redirections.entryPoint.scheme=https \
        --entrypoints.websecure.address=:443 \
        --entrypoints.websecure.http3=true \
        --providers.docker=true \
        --providers.docker.exposedbydefault=false \
        --providers.docker.network=network_public \
        --providers.file.directory=/config \
        --providers.file.watch=true \
        --certificatesresolvers.letsencrypt.acme.email=admin@$DOMAIN \
        --certificatesresolvers.letsencrypt.acme.storage=/letsencrypt/acme.json \
        --certificatesresolvers.letsencrypt.acme.httpchallenge.entrypoint=web;
```

**CUIDADO**: `--api.insecure=true` deixa o painel aberto na porta 8081 sem senha. Em produção, feche
a porta no firewall ou publique o painel por um router com autenticação.

Para publicar um site atrás do Traefix, suba o container na mesma rede e com os labels. O exemplo usa
o **infopage** (capítulo 13), que mostra o que o Traefix enxerga de você:

```Bash
# Container de exemplo publicado pelo Traefix
docker rm -f infopage 2>/dev/null;
docker run \
    -d --restart=always \
    --name infopage -h infopage.$DOMAIN \
    --network network_public \
    --label 'traefik.enable=true' \
    --label "traefik.http.routers.infopage.rule=Host(\`infopage.$DOMAIN\`)" \
    --label 'traefik.http.routers.infopage.entrypoints=websecure' \
    --label 'traefik.http.routers.infopage.tls.certresolver=letsencrypt' \
    --label 'traefik.http.services.infopage.loadbalancer.server.port=80' \
    tmsoftbrasil/traefix-infopage;
```

Para conferir a versão do binário dentro do container, execute:

```Bash
docker exec traefix /traefix version;
    # Version:      v3.8.0-rc.3-traefix.1-1-g081a992ba
```

## 3 – Impressão digital dos clientes (fingerprint)

Um porteiro experiente reconhece um visitante antes de ele dizer o nome: pelo **sotaque**, pelo
**jeito de andar**, pela **ordem em que fala as coisas**. Com a Internet é igual. Cada programa (Chrome,
Firefox, curl, um robô em Python) abre a conexão de um jeito próprio: oferece as cifras numa ordem,
manda as opções do TLS numa sequência, envia os cabeçalhos HTTP num formato. Juntando esses detalhes,
dá para dizer **qual programa está do outro lado**, mesmo quando ele mente no `User-Agent`.

O Traefix calcula essas impressões digitais em cada conexão, em cada camada:

```mermaid
flowchart TB
    SYN["Pacote SYN do TCP<br/>JA4T, assinatura p0f, TTL"] --> HELLO["ClientHello do TLS<br/>JA3, JA3N, JA4"]
    HELLO --> H2["Abertura do HTTP/2<br/>impressao Akamai"]
    H2 --> REQ["Requisicao HTTP<br/>JA4H, ordem dos cabecalhos"]
    REQ --> OUT["Cabecalhos X-Traefix-* para o backend<br/>registros exportados em lote"]
```

_legenda: as camadas de uma conexão e a impressão digital tirada de cada uma._

- **JA3 e JA3N**: resumo do ClientHello do TLS; o JA3N ordena as extensões, porque o Chrome as embaralha a cada conexão;
- **JA4**: a versão moderna e legível do JA3, da FoxIO, por exemplo `t13d1516h2_8daaf6152771_e5627efa2ab1`;
- **JA4H**: impressão da requisição HTTP, com a ordem real dos cabeçalhos;
- **Akamai h2**: as configurações que o cliente manda ao abrir o HTTP/2;
- **JA4T e p0f**: impressão do pacote SYN do TCP, que revela o sistema operacional (só no Linux);
- **ID da conexão**: um ULID de 26 caracteres, para juntar no log todas as requisições da mesma conexão;
- **HTTP/3 (QUIC)**: recebe JA3/JA4 com prefixo `q`, a ordem dos cabeçalhos e os SETTINGS do h3.

O backend recebe tudo isso em cabeçalhos com o prefixo `X-Traefix-`, por exemplo `X-Traefix-Ja4`,
`X-Traefix-Ja4h`, `X-Traefix-H2`, `X-Traefix-Conn-Id` e `X-Traefix-Src-Ip`. O Traefix **apaga** os
cabeçalhos com esse prefixo que o cliente mandar, então o backend pode confiar neles.

Para ligar a impressão digital no entrypoint `websecure`, acrescente ao `docker run` do capítulo 2:

```Bash
        --entrypoints.websecure.fingerprint=true \
        --entrypoints.websecure.fingerprint.tcp=true \
```

Para mandar os registros a um serviço de análise (em lotes, sem atrasar as requisições), acrescente:

```Bash
        --entrypoints.websecure.fingerprint.export.url=http://analise:9000/ingest \
        --entrypoints.websecure.fingerprint.export.headers.Authorization='Bearer senha-aqui' \
```

**CUIDADO**: o `fingerprint.tcp` só funciona no Linux, que guarda o SYN com `TCP_SAVE_SYN`. Em outro
sistema o Traefix avisa no log e segue sem o JA4T.

Documentação completa: [entrypoints-fingerprint.md](docs/content/reference/install-configuration/entrypoints-fingerprint.md);
esquema dos lotes exportados: [traefix-fingerprint-v1.schema.json](docs/content/reference/install-configuration/traefix-fingerprint-v1.schema.json).

## 4 – Usando a impressão digital: regras, listas e logs

Saber quem é o visitante só serve se der para agir. O Traefix oferece três jeitos:

- **Matchers nas regras**: `JA3()`, `JA4()`, `JA4H()` e `JA4T()` entram no `rule` do router, com `*` no fim para prefixo;
- **Middleware `fingerprintList`**: lista de permitidos (`allow`) ou de bloqueados (`deny`) por JA3, JA4, JA4H e JA4T;
- **Access log e trace**: os campos `Fingerprint*` no access log e os atributos no span do router.

Para mandar os clientes `curl` para um container separado (uma isca, um aviso, um backend mais
barato), use uma regra com prioridade maior:

```Bash
docker run \
    -d --restart=always \
    --name iscas --network network_public \
    --label 'traefik.enable=true' \
    --label "traefik.http.routers.iscas.rule=Host(\`api.$DOMAIN\`) && JA4(\`t13d4907h2_*\`)" \
    --label 'traefik.http.routers.iscas.priority=1000' \
    --label 'traefik.http.routers.iscas.entrypoints=websecure' \
    --label 'traefik.http.routers.iscas.tls.certresolver=letsencrypt' \
    tmsoftbrasil/traefix-infopage;
```

Para bloquear os mesmos clientes com `429` num router que já existe, use o `fingerprintList`:

```Bash
    --label 'traefik.http.middlewares.no-curl.fingerprintlist.mode=deny' \
    --label 'traefik.http.middlewares.no-curl.fingerprintlist.ja4=t13d4907h2_*' \
    --label 'traefik.http.middlewares.no-curl.fingerprintlist.rejectStatusCode=429' \
    --label 'traefik.http.routers.api.middlewares=no-curl' \
```

**CUIDADO**: um router com matcher de impressão digital num entrypoint sem `fingerprint` dá erro e
não é servido.

Documentação: [fingerprintlist.md](docs/content/reference/routing-configuration/http/middlewares/fingerprintlist.md).

## 5 – forwardAuth que não derruba o site (fail-open)

O `forwardAuth` do Traefik pergunta a um serviço externo, a cada requisição, se ela pode passar. É o
porteiro que **liga para a central de segurança** antes de liberar a entrada. O problema: se a
central cai, o porteiro do Traefik original não deixa **ninguém** entrar, e o site inteiro sai do ar
por causa de um serviço auxiliar (um detector de robôs, por exemplo).

Com o `failOpen` do Traefix, quando a central não atende (erro de rede, demora, erro 5xx), a
requisição **segue para o backend com um crachá marcado**: um cabeçalho dizendo que a verificação
não aconteceu. O backend decide o que fazer com quem chegou sem verificação.

```mermaid
sequenceDiagram
    participant V as Visitante
    participant T as Traefix
    participant A as Servico de auth
    participant B as Backend
    V->>T: GET /pagina
    T->>A: pode passar?
    alt auth responde 2xx
        A-->>T: sim, X-Verdict ok
        T->>B: requisicao com X-Verdict
    else auth fora do ar ou demorou
        A--xT: erro ou timeout
        T->>B: requisicao com X-Verdict unavailable
    end
    B-->>V: resposta
```

_legenda: com `failOpen`, uma falha do serviço de auth vira um cabeçalho, não um erro para o visitante._

O `requestHeaders` manda cabeçalhos fixos ao serviço de auth, como a chave de acesso; o Traefix os
trata como segredo e recusa mandá-los por `http://` para um endereço público. O
`denyRequiresResponseHeader` evita que um 4xx qualquer (de um proxy no meio, por exemplo) bloqueie o
visitante: só bloqueia o 4xx que trouxer aquele cabeçalho.

Para usar, coloque estes labels no container do site:

```Bash
    --label 'traefik.http.middlewares.bot.forwardauth.address=http://antibot:9000/auth' \
    --label 'traefik.http.middlewares.bot.forwardauth.timeout=200ms' \
    --label 'traefik.http.middlewares.bot.forwardauth.requestHeaders.Authorization=Bearer senha-aqui' \
    --label 'traefik.http.middlewares.bot.forwardauth.authResponseHeaders=X-Verdict,X-Score' \
    --label 'traefik.http.middlewares.bot.forwardauth.failOpen.denyRequiresResponseHeader=X-Verdict' \
    --label 'traefik.http.middlewares.bot.forwardauth.failOpen.header.name=X-Verdict' \
    --label 'traefik.http.middlewares.bot.forwardauth.failOpen.header.value=unavailable' \
    --label 'traefik.http.routers.site.middlewares=bot' \
```

Documentação: [forwardauth-failopen.md](docs/content/reference/routing-configuration/http/middlewares/forwardauth-failopen.md).

## 6 – WAF Coraza embutido

Um **WAF** (Web Application Firewall) é o **detector de metais** da portaria: ele olha o conteúdo de
cada requisição e barra as que parecem ataque (SQL injection, XSS, varredura de diretórios). O Traefix
traz o [Coraza](https://coraza.io) 3.8.1 e o [OWASP Core Rule Set](https://coreruleset.org) 4.25.0
**compilados no binário**: não precisa de plugin, de WASM nem de download na partida.

Para ligar o WAF em modo de observação (só registra, não bloqueia), coloque estes labels no container:

```Bash
    --label 'traefik.http.middlewares.waf.plugin.coraza.crsEnabled=true' \
    --label 'traefik.http.middlewares.waf.plugin.coraza.directives[0]=Include @coraza.conf-recommended' \
    --label 'traefik.http.middlewares.waf.plugin.coraza.directives[1]=Include @crs-setup.conf.example' \
    --label 'traefik.http.middlewares.waf.plugin.coraza.directives[2]=Include @owasp_crs/*.conf' \
    --label 'traefik.http.middlewares.waf.plugin.coraza.directives[3]=SecRuleEngine DetectionOnly' \
    --label 'traefik.http.routers.site.middlewares=waf' \
```

Os labels usam a forma `plugin.coraza` porque a lista indexada preserva as vírgulas das regras
`SecRule`; nos arquivos YAML o nome é só `coraza`. Recomendo começar com `DetectionOnly`, olhar o
log por alguns dias e só então trocar por `SecRuleEngine On`: todo WAF tem falsos positivos, e é
melhor descobri-los antes de bloquear cliente pagante.

**CUIDADO**: o Coraza precisa de `/tmp` gravável. Com `--read-only`, mantenha o `--tmpfs /tmp` do capítulo 2.

Documentação: [coraza.md](docs/content/reference/routing-configuration/http/middlewares/coraza.md).

## 7 – Rate limit: um limite de pedidos por visitante

O **rate limit** é a **catraca** da portaria: cada visitante ganha um punhado de fichas, gasta uma a
cada requisição, e as fichas voltam num ritmo fixo. Quem pede mais rápido do que as fichas voltam
recebe `429 Too Many Requests` em vez de chegar ao backend. Serve para segurar robôs de raspagem,
tentativas de senha em série e clientes com laço infinito, sem tirar o site do ar para os outros.

O middleware é o `rateLimit` do Traefik oficial, com as correções e opções que o Traefix importou dos
PRs abertos do oficial (Redis Sentinel, `denyOnError`, baldes que não expiram antes de encher). Três
números controlam a catraca:

- **`average`**: quantas requisições por `period` cada visitante pode fazer, em média; `0` desliga o limite;
- **`period`**: a janela da média, `1s` por padrão; `average=30` com `period=1m` dá meia requisição por segundo;
- **`burst`**: quantas fichas cabem no bolso, ou seja, quantas requisições seguidas passam de uma vez; o padrão é `1`.

```mermaid
sequenceDiagram
    participant V as Visitante
    participant T as Traefix rateLimit
    participant B as Backend
    Note over T: average 10 por segundo, burst 20
    V->>T: 20 requisicoes de uma vez
    T->>B: as 20 passam e o bolso esvazia
    V->>T: requisicao 21 no mesmo instante
    T-->>V: 429 com Retry-After 1
    Note over T: uma ficha volta a cada 100 ms
    V->>T: requisicao 22 depois de 100 ms
    T->>B: passa
```

_legenda: o `burst` absorve o pico; depois dele, o visitante anda no ritmo do `average`._

Quando falta só um instante para a próxima ficha (até metade do intervalo entre fichas), o Traefix
segura a requisição esse instante (no máximo 500 ms) e a deixa passar. Quando falta mais, responde `429` com os cabeçalhos
`Retry-After` (segundos) e `X-Retry-In` (o tempo exato).

Para limitar a API a 10 requisições por segundo por IP, com picos de 20, coloque estes labels no container:

```Bash
    --label 'traefik.http.middlewares.api-limit.ratelimit.average=10' \
    --label 'traefik.http.middlewares.api-limit.ratelimit.period=1s' \
    --label 'traefik.http.middlewares.api-limit.ratelimit.burst=20' \
    --label 'traefik.http.routers.api.middlewares=api-limit' \
```

Para limitar o formulário de login a 5 tentativas por minuto, crie um router só para ele, com
prioridade maior que a do site:

```Bash
    --label "traefik.http.routers.login.rule=Host(\`app.$DOMAIN\`) && Path(\`/login\`)" \
    --label 'traefik.http.routers.login.priority=1000' \
    --label 'traefik.http.routers.login.entrypoints=websecure' \
    --label 'traefik.http.routers.login.tls.certresolver=letsencrypt' \
    --label 'traefik.http.routers.login.middlewares=login-limit' \
    --label 'traefik.http.middlewares.login-limit.ratelimit.average=5' \
    --label 'traefik.http.middlewares.login-limit.ratelimit.period=1m' \
    --label 'traefik.http.middlewares.login-limit.ratelimit.burst=5' \
```

Para conferir, dispare 30 requisições ao mesmo tempo e conte as respostas:

```Bash
seq 1 30 | xargs -P 30 -I{} \
    curl -s -o /dev/null -w '%{http_code}\n' https://api.seudominio.com.br/v1/produtos | sort | uniq -c;
    #  20 200
    #  10 429
```

Os números variam um pouco: as requisições que chegam depois de uma ficha voltar também passam.

### Quem é "o visitante"

Cada visitante tem o seu balde de fichas, e o `sourceCriterion` diz o que identifica o visitante. Só um
critério vale por vez:

| Critério | Label | Quando usar |
|:---------|:------|:------------|
| IP da conexão (padrão) | nenhum | O Traefix recebe o visitante direto |
| IP no `X-Forwarded-For` | `ratelimit.sourcecriterion.ipstrategy.depth=1` | Há uma CDN ou outro proxy na frente, e o `forwardedHeaders.trustedIPs` do entrypoint confia nele |
| Primeiro IP fora de uma lista | `ratelimit.sourcecriterion.ipstrategy.excludedips=10.0.0.0/8` | Há vários proxies na frente, em número variável, todos em redes conhecidas |
| Rede IPv6 inteira | `ratelimit.sourcecriterion.ipstrategy.ipv6subnet=64` | Um visitante IPv6 troca de endereço dentro do mesmo `/64` |
| Rede IPv4 inteira (Traefix) | `ratelimit.sourcecriterion.ipstrategy.ipv4subnet=24` | Um abusador espalha os pedidos por um bloco IPv4 (`/28`, `/24`) |
| Cabeçalho da requisição | `ratelimit.sourcecriterion.requestheadername=X-Api-Key` | Limite por chave de API ou por usuário |
| Nome do site | `ratelimit.sourcecriterion.requesthost=true` | Um limite total por domínio, somando todos os visitantes |

Com o `fingerprint` ligado no entrypoint (capítulo 3), o Traefix coloca os cabeçalhos `X-Traefix-*`
**antes** de qualquer middleware, então dá para limitar pela impressão digital do cliente em vez do IP.
Um robô que troca de IP a cada pedido, mas sempre com o mesmo programa, cai no mesmo balde:

```Bash
    --label 'traefik.http.middlewares.bot-limit.ratelimit.average=50' \
    --label 'traefik.http.middlewares.bot-limit.ratelimit.burst=100' \
    --label 'traefik.http.middlewares.bot-limit.ratelimit.sourcecriterion.requestheadername=X-Traefix-Ja4' \
    --label 'traefik.http.routers.api.middlewares=api-limit,bot-limit' \
```

**CUIDADO**: um JA4 é o mesmo para todos os visitantes com o mesmo navegador na mesma versão, então
o limite por impressão digital precisa ser bem mais alto que o limite por IP. E requisições sem o
cabeçalho (HTTP sem TLS, por exemplo) caem todas num balde só: use esse limite só em routers HTTPS.

### Atrás de uma CDN ou de outro proxy

Atrás de uma CDN (Cloudflare, por exemplo), todas as conexões chegam dos IPs da CDN, e o limite pelo IP
da conexão juntaria todos os visitantes num balde só. O visitante de verdade está no `X-Forwarded-For`,
que a CDN preenche. Dois passos:

1. O entrypoint precisa **confiar** na CDN. Sem isso, o Traefix apaga o `X-Forwarded-For` que chega,
   para ninguém forjar o próprio IP. Acrescente ao `docker run` do Traefix as redes da CDN:

```Bash
        --entrypoints.websecure.forwardedHeaders.trustedIPs=173.245.48.0/20,103.21.244.0/22 \
```

2. O `rateLimit` lê o IP pela posição no `X-Forwarded-For`, contada da direita. Com uma CDN só na
   frente, o visitante é o último da lista, `depth=1`:

```Bash
    --label 'traefik.http.middlewares.cdn-limit.ratelimit.average=10' \
    --label 'traefik.http.middlewares.cdn-limit.ratelimit.burst=20' \
    --label 'traefik.http.middlewares.cdn-limit.ratelimit.sourcecriterion.ipstrategy.depth=1' \
    --label 'traefik.http.middlewares.cdn-limit.ratelimit.sourcecriterion.ipstrategy.ipv6subnet=64' \
    --label 'traefik.http.routers.api.middlewares=cdn-limit' \
```

Quando o número de proxies varia (uma CDN e às vezes um balanceador interno), use o `excludedIPs` no
lugar do `depth`: o Traefix percorre o `X-Forwarded-For` da direita para a esquerda e usa o primeiro IP
que **não** está na lista. Se todos estão na lista, usa o IP da conexão, desde que ele também não esteja:

```Bash
    --label 'traefik.http.middlewares.cdn-limit.ratelimit.sourcecriterion.ipstrategy.excludedips=173.245.48.0/20,103.21.244.0/22,10.0.0.0/8' \
```

O `depth` vence o `excludedIPs` quando os dois estão presentes, e o `ipv4Subnet` e o `ipv6Subnet` só
valem com o `depth` ou com o IP da conexão; com o `excludedIPs` eles são ignorados.

**CUIDADO**: quando o `X-Forwarded-For` não chega (o `trustedIPs` está errado, ou alguém acessa o
servidor direto, sem passar pela CDN), o `depth` não acha IP nenhum, e **todos esses visitantes caem
num balde só**. Feche no firewall o acesso direto às portas 80 e 443 para quem não é a CDN, ou crie
um segundo limite pelo IP da conexão.

### Por chave de API, por usuário e por domínio

Numa API com chave, o limite justo é por cliente, não por IP: um cliente grande usa vários servidores,
e vários clientes pequenos podem sair pelo mesmo IP. O `requestHeaderName` usa o valor de um
cabeçalho como identidade:

```Bash
    --label 'traefik.http.middlewares.key-limit.ratelimit.average=600' \
    --label 'traefik.http.middlewares.key-limit.ratelimit.period=1m' \
    --label 'traefik.http.middlewares.key-limit.ratelimit.burst=50' \
    --label 'traefik.http.middlewares.key-limit.ratelimit.sourcecriterion.requestheadername=X-Api-Key' \
    --label 'traefik.http.routers.api.middlewares=key-limit' \
```

Para conferir, a chave `cliente-a` esgota o seu balde e a `cliente-b` continua passando:

```Bash
seq 1 80 | xargs -P 80 -I{} \
    curl -s -o /dev/null -w '%{http_code}\n' -H 'X-Api-Key: cliente-a' https://api.seudominio.com.br/v1/produtos | sort | uniq -c;
    #  50 200
    #  30 429

curl -s -o /dev/null -w '%{http_code}\n' -H 'X-Api-Key: cliente-b' https://api.seudominio.com.br/v1/produtos;
    # 200
```

**CUIDADO**: o Traefix não confere se a chave existe; quem confere é o backend. Um abusador que
inventa uma chave nova a cada pedido ganha um balde novo a cada pedido. Por isso, encadeie o limite
por chave com um limite por IP (`routers.api.middlewares=por-ip,key-limit`), e todas as requisições
sem o cabeçalho dividem um balde só. Com um `forwardAuth` na frente que valida a chave e devolve o
cliente num cabeçalho (`authResponseHeaders=X-Cliente`), use `requestheadername=X-Cliente`: o
`forwardAuth` apaga o cabeçalho que o visitante mandou com esse nome, então ninguém o forja.

O `requestHost` faz o contrário: um balde por domínio, somando todos os visitantes. Serve para
proteger um backend frágil, que aguenta 50 requisições por segundo no total, não importa de quem:

```Bash
    --label 'traefik.http.middlewares.host-limit.ratelimit.average=50' \
    --label 'traefik.http.middlewares.host-limit.ratelimit.burst=100' \
    --label 'traefik.http.middlewares.host-limit.ratelimit.sourcecriterion.requesthost=true' \
    --label 'traefik.http.routers.legado.middlewares=por-ip,host-limit' \
```

Um `average` em `0` desliga o limite sem apagar o middleware, útil para tirar a catraca às pressas:

```Bash
    --label 'traefik.http.middlewares.host-limit.ratelimit.average=0' \
```

### Limite por IP e por rede ao mesmo tempo

Um abusador com um bloco `/24` tem 256 endereços IPv4, e com um limite só por IP ganha 256 baldes. O
`ipv4Subnet` é do Traefix (o Traefik oficial só tem o `ipv6Subnet`): ele troca o IP pelo início da rede
antes de procurar o balde, então todos os endereços do bloco gastam as mesmas fichas. Os dois podem ser
usados juntos, cada um na sua família de endereços.

Para ter um limite apertado por IP e um mais folgado por rede, encadeie dois middlewares; cada um conta
separado e o pedido precisa passar nos dois:

```Bash
    --label 'traefik.http.middlewares.por-ip.ratelimit.average=10' \
    --label 'traefik.http.middlewares.por-ip.ratelimit.burst=20' \
    --label 'traefik.http.middlewares.por-rede.ratelimit.average=100' \
    --label 'traefik.http.middlewares.por-rede.ratelimit.burst=200' \
    --label 'traefik.http.middlewares.por-rede.ratelimit.sourcecriterion.ipstrategy.ipv4subnet=24' \
    --label 'traefik.http.middlewares.por-rede.ratelimit.sourcecriterion.ipstrategy.ipv6subnet=48' \
    --label 'traefik.http.routers.api.middlewares=por-ip,por-rede' \
```

**CUIDADO**: no IPv4, muita gente legítima divide o mesmo IP ou o mesmo `/24` (CGNAT de operadora
móvel, empresas, universidades). O limite por rede precisa ser bem mais folgado que o limite por IP,
e nunca o único. O `ipv4Subnet` vale também no `ipAllowList` e no `inFlightReq`; no `ipAllowList`, a
lista precisa ter redes inteiras (`203.0.113.0/24`), porque o IP comparado vira o início da rede.

### Arquivo YAML

O mesmo limite pode ficar no provider file, no diretório `/config` do capítulo 2. Crie o arquivo
`$DATADIR/config/ratelimit.yml`:

```yaml
http:
  middlewares:
    api-limit:
      rateLimit:
        average: 10
        period: 1s
        burst: 20
        sourceCriterion:
          ipStrategy:
            ipv6Subnet: 64
```

E use o middleware no container com o sufixo `@file`:

```Bash
    --label 'traefik.http.routers.api.middlewares=api-limit@file' \
```

### Um limite só para vários Traefix (Valkey)

Sem configuração extra, cada Traefix conta as fichas **na sua memória**. Com dois servidores atrás do
mesmo DNS, o visitante ganha o dobro do limite, porque cada servidor tem o seu balde. Com o bloco
`redis`, os baldes ficam no Valkey (ou Redis) e todos os Traefix gastam as mesmas fichas:

```mermaid
flowchart LR
    V[Visitante] --> S1[Traefix srv1]
    V --> S2[Traefix srv2]
    S1 -- gasta ficha --> R[("Valkey<br/>rate:api-limit@file:IP")]
    S2 -- gasta ficha --> R
    S1 --> B1[Backend]
    S2 --> B2[Backend]
```

_legenda: os dois servidores consultam o mesmo balde, então o limite vale para o conjunto._

O `rateLimit` tem a **sua própria** conexão com o Valkey: ele não usa o `cluster.redis` do capítulo 9.
Pode ser o mesmo Valkey (o do capítulo 9 serve), mas o endereço e a senha precisam ser repetidos no
middleware. A política `volatile-lru` daquele Valkey funciona aqui, porque os baldes têm validade.

Como a senha fica no middleware, prefira o provider file, que não aparece no `docker inspect`. Em
cada servidor, crie o `$DATADIR/config/ratelimit.yml` com o mesmo conteúdo:

```yaml
http:
  middlewares:
    api-limit:
      rateLimit:
        average: 10
        period: 1s
        burst: 20
        redis:
          endpoints:
            - valkey:6379
          password: tulipa
          db: 0
          # false: com o Valkey fora, a requisição passa sem limite (fail-open)
          denyOnError: false
          dialTimeout: 2s
          readTimeout: 500ms
          writeTimeout: 500ms
```

Com labels, o equivalente é:

```Bash
    --label 'traefik.http.middlewares.api-limit.ratelimit.average=10' \
    --label 'traefik.http.middlewares.api-limit.ratelimit.burst=20' \
    --label 'traefik.http.middlewares.api-limit.ratelimit.redis.endpoints=valkey:6379' \
    --label 'traefik.http.middlewares.api-limit.ratelimit.redis.password=tulipa' \
    --label 'traefik.http.middlewares.api-limit.ratelimit.redis.denyonerror=false' \
    --label 'traefik.http.routers.api.middlewares=api-limit' \
```

As opções do bloco `redis`:

- **`endpoints`**: um endereço para Valkey único; vários endereços sem `masterName` viram Redis Cluster;
- **`masterName`**, **`sentinelUsername`**, **`sentinelPassword`**: com Sentinel, os `endpoints` são os sentinelas e o Traefix segue o mestre eleito;
- **`username`**, **`password`**, **`db`**, **`tls`**: acesso ao servidor;
- **`poolSize`**, **`minIdleConns`**, **`maxActiveConns`**, **`dialTimeout`**, **`readTimeout`**, **`writeTimeout`**: conexões e tempos;
- **`denyOnError`**: com `true` (padrão), um erro do Valkey vira `500` para o visitante; com `false`, a requisição segue sem limite e o erro vai para o log.

Para um Valkey com usuário próprio (ACL), dê ao usuário só o que o limite usa: o balde é atualizado
por um script Lua (`EVALSHA`, e `EVAL` na primeira vez), que lê e grava com `HMGET`, `HSET` e `EXPIRE`
nas chaves `rate:*`. A ACL confere também os comandos de dentro do script. No Valkey, execute:

```Bash
docker exec valkey valkey-cli -a tulipa --no-auth-warning \
    ACL SETUSER ratelimit on '>senha-do-ratelimit' '~rate:*' '+@connection' '+evalsha' '+eval' '+hmget' '+hset' '+expire';
```

E no middleware:

```yaml
        redis:
          endpoints:
            - valkey:6379
          username: ratelimit
          password: senha-do-ratelimit
```

Para um Valkey fora da rede local, com TLS e certificado de cliente (os arquivos ficam no `/config`
montado no capítulo 2):

```yaml
        redis:
          endpoints:
            - valkey.seudominio.com.br:6380
          password: tulipa
          tls:
            ca: /config/valkey-ca.pem
            cert: /config/valkey-client.pem
            key: /config/valkey-client.key
```

Com **Sentinel**, os `endpoints` são os sentinelas, e o Traefix segue o mestre que eles elegem; quando
o mestre cai, os limites continuam no novo mestre:

```yaml
        redis:
          endpoints:
            - sentinel1:26379
            - sentinel2:26379
            - sentinel3:26379
          masterName: mymaster
          sentinelUsername: sentinela
          sentinelPassword: senha-dos-sentinelas
          password: tulipa
```

Com **Redis Cluster** (ou Valkey Cluster), liste alguns nós, sem `masterName`; o Traefix descobre os
outros e cada balde vai para o nó dono da sua chave:

```yaml
        redis:
          endpoints:
            - valkey1:6379
            - valkey2:6379
            - valkey3:6379
          password: tulipa
```

Num site com muito tráfego, cada requisição limitada faz uma ida ao Valkey. Para segurar o número de
conexões e não esperar demais por um Valkey lento:

```yaml
        redis:
          endpoints:
            - valkey:6379
          password: tulipa
          poolSize: 50          # conexões abertas de início; o padrão é 10 por CPU
          minIdleConns: 5       # conexões ociosas mantidas de reserva
          maxActiveConns: 200   # teto de conexões; 0 é sem teto
          dialTimeout: 2s
          readTimeout: 200ms
          writeTimeout: 200ms
          denyOnError: false
```

Com `denyOnError: false` e tempos curtos, um Valkey lento ou fora do ar custa no máximo o
`readTimeout` por requisição, e ela segue sem limite; com o padrão (`true`), o visitante recebe `500`.

Para conferir os baldes no Valkey, execute:

```Bash
docker exec valkey valkey-cli -a tulipa --no-auth-warning --scan --pattern 'rate:*';
    # rate:api-limit@file:203.0.113.7
    # rate:api-limit@file:198.51.100.20
```

**CUIDADO**: a chave do balde leva o nome completo do middleware, com o provider
(`rate:<middleware>@<provider>:<visitante>`). Os servidores só dividem o limite quando o middleware
tem **o mesmo nome e o mesmo provider** em todos eles: `api-limit@file` num servidor e `api-limit@docker`
no outro são dois limites separados.

Na malha entre servidores (capítulo 10), uma requisição encaminhada roda os middlewares do router no
servidor dono, que enxerga o IP real do visitante; o limite por IP funciona igual, e o Valkey continua
sendo o jeito de somar os servidores donos.

Documentação: [ratelimit.md](docs/content/reference/routing-configuration/http/middlewares/ratelimit.md).
O `distributedRateLimit` dessa mesma pasta é do Traefik Hub e **não** existe no Traefix; o bloco
`redis` do `rateLimit` faz o papel dele.

## 8 – Onde os certificados ficam guardados

O Traefik original guarda todos os certificados do Let's Encrypt num arquivo só, o `acme.json`. Se
você precisa do certificado em outro programa (um servidor de e-mail, por exemplo), tem que extrair
do JSON. O Traefix permite escolher a **fonte da verdade** (`certStore.primary`) e as **cópias**
(`certStore.export`):

- **`file`**: o `acme.json` de sempre;
- **`dir`**: um diretório por domínio com `fullchain.pem`, `cert.pem`, `chain.pem` e `privkey.pem`, no layout do projeto `traefik-certs`;
- **`redis`**: o Valkey/Redis do cluster, compartilhado por vários Traefix (capítulo 9).

Para guardar em diretórios e manter o `acme.json` como cópia, acrescente:

```Bash
        --certificatesresolvers.letsencrypt.acme.certstore.primary=dir \
        --certificatesresolvers.letsencrypt.acme.certstore.dir=/letsencrypt/certs \
        --certificatesresolvers.letsencrypt.acme.certstore.export=file \
```

Para ver os arquivos de um domínio, execute:

```Bash
ls /storage/traefix/letsencrypt/certs/infopage.seudominio.com.br/;
    # cert.json  cert.md5  cert.pem  chain.pem  fullchain.pem  privkey.pem
```

Ao trocar para `dir`, um `acme.json` que já existe é importado uma vez, sem pedir certificado novo.

Documentação: [acme-certstore.md](docs/content/reference/install-configuration/tls/certificate-resolvers/acme-certstore.md).

## 9 – Cluster: vários Traefix dividindo os certificados

Com dois ou mais servidores atendendo o mesmo site, cada Traefix pediria o **seu** certificado ao
Let's Encrypt. Além do desperdício, o Let's Encrypt tem limite de pedidos, e o desafio HTTP-01 falha
quando a validação cai no servidor que não fez o pedido. No cluster do Traefix, as instâncias se
encontram num **Valkey** (ou Redis) e combinam o trabalho:

- **Eleição**: para cada certificado, só uma instância pede à CA, a de maior `cluster.priority`; `priority: 0` nunca pede;
- **Desafio compartilhado**: a resposta do HTTP-01 fica no Valkey, então qualquer instância responde à validação;
- **Distribuição**: o certificado obtido chega às outras instâncias em segundos;
- **Valkey fora do ar**: nada trava; os pedidos ficam pendentes e cada instância segue com a sua cópia em disco.

```mermaid
sequenceDiagram
    participant S1 as Traefix srv1 prioridade 100
    participant S2 as Traefix srv2 prioridade 50
    participant V as Valkey
    participant LE as Lets Encrypt
    S1->>V: preciso de api.seudominio.com.br
    S2->>V: preciso de api.seudominio.com.br
    Note over S1,S2: srv1 tem a maior prioridade e pega a trava
    S1->>LE: pedido do certificado
    LE->>S2: validacao HTTP-01 cai no srv2
    S2->>V: qual a resposta deste token?
    V-->>S2: resposta gravada pelo srv1
    S2-->>LE: resposta correta
    LE-->>S1: certificado emitido
    S1->>V: grava o certificado e avisa
    V-->>S2: evento com o certificado novo
```

_legenda: dois servidores, um pedido só à CA, e a validação funciona em qualquer um deles._

Para subir o Valkey, execute (a política `volatile-lru` só descarta chaves com validade, e as chaves
dos certificados não têm validade):

```Bash
mkdir -p /storage/valkey;
docker rm -f valkey 2>/dev/null;
docker run \
    -d --restart=always \
    --name valkey -h valkey.$DOMAIN \
    --network network_public \
    --memory=1g \
    -v /storage/valkey:/data \
    valkey/valkey:8-alpine \
        valkey-server \
        --requirepass tulipa \
        --maxmemory 768mb \
        --maxmemory-policy volatile-lru \
        --appendonly yes;
```

Para colocar cada Traefix no cluster, acrescente ao `docker run` do capítulo 2 (troque `srv1` e a
prioridade em cada servidor):

```Bash
        --cluster.nodeID=srv1 \
        --cluster.priority=100 \
        --cluster.redis.endpoints=valkey:6379 \
        --cluster.redis.password=tulipa \
        --certificatesresolvers.letsencrypt.acme.certstore.primary=redis \
        --certificatesresolvers.letsencrypt.acme.certstore.dir=/letsencrypt/certs \
        --certificatesresolvers.letsencrypt.acme.certstore.export=dir \
```

O `export=dir` deixa uma cópia em disco em cada servidor: se o Valkey estiver fora na partida, o
Traefix serve os certificados dessa cópia.

Documentação: [cluster.md](docs/content/reference/install-configuration/cluster.md).

## 10 – Malha entre servidores

Imagine três prédios da mesma empresa em cidades diferentes. Um visitante chega no prédio de São
Paulo procurando uma sala que só existe no do Rio. Em vez de mandar o visitante embora, o porteiro de
São Paulo **liga para o colega do Rio** e faz a conversa passar por ele. A **malha** do Traefix é
isso: cada Traefix conta aos outros quais routers ele tem, e uma requisição que chega a um servidor
sem o container é encaminhada ao servidor que o tem. **Sem rede overlay, sem VPN, sem Swarm.**

```mermaid
flowchart LR
    V["Visitante"] -->|"api.seudominio.com.br"| SP["Traefix srv1<br/>Sao Paulo"]
    SP -->|"malha QUIC porta 7443"| RJ["Traefix srv2<br/>Rio"]
    RJ --> APP["Container api<br/>so existe no srv2"]
    SP --- RJ
    SP --- BH["Traefix srv3<br/>Belo Horizonte"]
    RJ --- BH
```

_legenda: o srv1 não tem o container, recebe a rota anunciada pelo srv2 e encaminha a requisição pela malha._

Como funciona, em termos simples:

- **Identidade pelo token**: todos os servidores recebem o mesmo token (32 caracteres ou mais); dele cada um deriva a mesma autoridade certificadora, e as ligações usam TLS 1.3 mútuo, sem o token trafegar;
- **Ligação**: HTTP/3 sobre QUIC na porta 7443 (UDP), com reserva em HTTP/2 sobre TCP na mesma porta;
- **Descoberta**: uma lista de pares, o Valkey, registros DNS ou a troca entre pares; quem conhece um conhece todos;
- **Rotas**: cada servidor anuncia regra, prioridade, entrypoints e TLS dos seus routers HTTP, TCP e UDP;
- **Encaminhamento**: o dono do router recebe a requisição com o IP real do visitante e a impressão digital medida na entrada;
- **Prioridade e saúde**: vence o dono com maior `mesh.priority`; um dono sem container de pé sai da escolha, e três falhas seguidas põem um par em quarentena.

Para gerar o token (uma vez, e copiar o mesmo arquivo para todos os servidores), execute:

```Bash
openssl rand -hex 32 > /storage/traefix/cluster-token;
chmod 600 /storage/traefix/cluster-token;
```

Para ligar a malha, acrescente ao `docker run` do capítulo 2 (troque o `nodeID`, o endereço público
e os pares em cada servidor):

```Bash
    -p 7443:7443/tcp \
    -p 7443:7443/udp \
    -v /storage/traefix/cluster-token:/run/secrets/cluster-token:ro \
    ...
        --cluster.nodeID=srv1 \
        --cluster.tokenFile=/run/secrets/cluster-token \
        --cluster.mesh.address=:7443 \
        --cluster.mesh.advertise=203.0.113.10:7443 \
        --cluster.mesh.peers=srv2.$DOMAIN:7443,srv3.$DOMAIN:7443 \
```

Os `-p` e o `-v` vão antes da imagem, junto com os outros; os `--cluster.*` vão depois, junto com os
argumentos do Traefix. Para preferir um servidor para um router, use o label no container:

```Bash
    --label 'traefik.http.routers.api.mesh.priority=10' \
```

Para ver as ligações e as rotas da malha, consulte a API:

```Bash
curl -s http://127.0.0.1:8081/api/mesh | jq -c '.links[] | {nodeID, transport, up}';
    # {"nodeID":"srv2","transport":"quic","up":true}
    # {"nodeID":"srv3","transport":"quic","up":true}
```

**CUIDADO**: use os mesmos nomes de entrypoints em todos os servidores (`web`, `websecure`). Uma rota
anunciada só é criada nos entrypoints de mesmo nome.

Documentação: [cluster-mesh.md](docs/content/reference/install-configuration/cluster-mesh.md).

## 11 – Satélite atrás de NAT

E se o servidor estiver na **sua casa**, atrás do roteador da operadora, sem IP público e sem porta
aberta (CGNAT)? Ninguém de fora consegue chegar nele. O **satélite** resolve isso invertendo a
direção: ele **liga para os servidores centrais** da malha, e os centrais mandam o tráfego de volta
pela ligação que o satélite abriu. É como o funcionário que trabalha de casa e liga para a portaria
da empresa: a ligação fica aberta, e os visitantes da empresa falam com ele por ela.

```mermaid
flowchart LR
    V["Visitante na Internet"] --> C["Traefix central<br/>IP publico, porta 7443"]
    subgraph CASA["Casa ou escritorio, atras de NAT"]
        S["Traefix satelite"] --> APP["Container do site"]
    end
    S -->|"o satelite liga para o central"| C
    C -.->|"o trafego volta pela mesma ligacao"| S
```

_legenda: o satélite não precisa de porta aberta; o NAT deixa passar a resposta da ligação que ele abriu._

O que muda num satélite:

- **Não precisa de porta aberta**: funciona atrás de roteador doméstico, de CGNAT e de NAT simétrico;
- **Anuncia os seus routers e não importa nenhum**: ele só atende o que roda nele;
- **Não pede certificado**: o central pede ao Let's Encrypt e entrega ao satélite pela ligação;
- **Reserva por TCP**: se o UDP estiver bloqueado, o satélite abre uma segunda conexão TCP e o tráfego vem por ela;
- **Acompanha o NAT**: quando o roteador troca a porta do mapeamento, a ligação migra sozinha.

Para rodar o satélite, execute no servidor de casa:

```Bash
# Variaveis
NAME=traefix-casa;
DOMAIN=seudominio.com.br;
IMAGE=tmsoftbrasil/traefix:latest;
DATADIR=/storage/$NAME;

# Token copiado do central
mkdir -p $DATADIR;
# scp root@srv1.$DOMAIN:/storage/traefix/cluster-token $DATADIR/cluster-token;

docker rm -f $NAME 2>/dev/null;
docker run \
    -d --restart=always \
    --name $NAME -h $NAME.$DOMAIN \
    --network network_public \
    --read-only --tmpfs /tmp \
    -v /var/run/docker.sock:/var/run/docker.sock:ro \
    -v $DATADIR/cluster-token:/run/secrets/cluster-token:ro \
    $IMAGE \
        --global.checkNewVersion=false \
        --global.sendAnonymousUsage=false \
        --entrypoints.web.address=:80 \
        --entrypoints.websecure.address=:443 \
        --providers.docker=true \
        --providers.docker.exposedbydefault=false \
        --providers.docker.network=network_public \
        --certificatesresolvers.letsencrypt.acme.email=admin@$DOMAIN \
        --certificatesresolvers.letsencrypt.acme.httpchallenge.entrypoint=web \
        --cluster.nodeID=casa1 \
        --cluster.tokenFile=/run/secrets/cluster-token \
        --cluster.mesh.satellite=true \
        --cluster.mesh.peers=srv1.$DOMAIN:7443;
```

O resolver `letsencrypt` é declarado no satélite para os labels dos containers valerem, mas não
inicia: quem pede o certificado é o central, que precisa de um resolver com o mesmo nome. Nenhum `-p`
é necessário, porque o satélite não recebe conexão de fora.

**CUIDADO**: o satélite tem o token do cluster. Quem tomar o computador de casa entra na malha e pode
anunciar qualquer router; para remover um satélite, troque o token.

Documentação: [cluster-satellite.md](docs/content/reference/install-configuration/cluster-satellite.md).

## 12 – Cache HTTP

Muitas APIs respondem a mesma coisa milhares de vezes por minuto: a lista de produtos, a cotação, a
página inicial. O **cache** é o atendente que **anota a resposta** na primeira vez e repete a
anotação para os próximos, sem incomodar o backend. O middleware `httpCache` do Traefix:

- **Segue a RFC 9111**: só guarda o que o backend permite guardar (`Cache-Control`, `Expires`);
- **Corta o tempo do backend**: o `maxTtl` limita a validade, mesmo que o backend peça mais;
- **Tem tempo padrão**: o `defaultTtl` guarda respostas sem `Cache-Control`, para APIs que nunca mandam;
- **Protege os dados dos usuários**: requisições com `Authorization` ou `Cookie` passam direto, salvo `perUser`, que guarda uma resposta por usuário;
- **Junta pedidos iguais (coalescência)**: 50 pedidos simultâneos da mesma resposta ausente viram 1 pedido ao backend.

```mermaid
sequenceDiagram
    participant C1 as Cliente 1
    participant C2 as Cliente 2 a 50
    participant T as Traefix httpCache
    participant B as Backend
    C1->>T: GET /v1/produtos
    T->>B: busca, porque nao tem no cache
    C2->>T: GET /v1/produtos ao mesmo tempo
    Note over T: os 49 esperam a busca do primeiro
    B-->>T: 200 com Cache-Control max-age 60
    T-->>C1: resposta com X-Cache-Status MISS
    T-->>C2: mesma resposta, sem ir ao backend
    C1->>T: GET /v1/produtos 10 segundos depois
    T-->>C1: X-Cache-Status HIT, direto da RAM
```

_legenda: o backend trabalha uma vez; as repetições saem da memória do Traefix._

Para reservar 512 MiB de RAM para o cache, acrescente ao `docker run` do capítulo 2:

```Bash
        --cache.stores.default.memory.maxSize=512Mi \
        --cache.stores.default.memory.maxObjectSize=2Mi \
        --cache.stores.default.memory.maxTtl=5m \
```

Sem esses argumentos o cache funciona igual, com 256 MiB. Para ligar o cache no router da API, use os
labels no container:

```Bash
    --label 'traefik.http.middlewares.api-cache.httpcache.maxttl=1m' \
    --label 'traefik.http.middlewares.api-cache.httpcache.defaultttl=30s' \
    --label 'traefik.http.middlewares.api-cache.httpcache.excludedresponsecodes=500-599' \
    --label 'traefik.http.routers.api.middlewares=api-cache' \
```

Para conferir, peça a mesma URL duas vezes:

```Bash
curl -s -o /dev/null -D - https://api.seudominio.com.br/v1/produtos | grep -i cache-status;
    # cache-status: traefix; fwd=uri-miss; fwd-status=200
    # x-cache-status: MISS

curl -s -o /dev/null -D - https://api.seudominio.com.br/v1/produtos | grep -i cache-status;
    # cache-status: traefix; hit; ttl=58; detail=memory
    # x-cache-status: HIT
```

**CUIDADO**: o `defaultTtl` faz o Traefix guardar respostas que o backend não marcou. Use só em
rotas cujas respostas são iguais para todos os visitantes; para cachear só parte de uma API, crie um
router com `PathPrefix` para essa parte.

O cache existe a partir da imagem `v3.8.0-rc.3-traefix.1-1-g081a992ba`, que também é a `latest`.

Hoje o cache fica na RAM de cada instância. Valkey e disco como camadas extras, invalidação automática
nas escritas e API de purga estão especificados e entram nas próximas etapas.

Documentação: [httpcache.md](docs/content/reference/routing-configuration/http/middlewares/httpcache.md)
e [cache.md](docs/content/reference/install-configuration/cache.md).

## 13 – Infopage: veja o que o Traefix enxerga

O [infopage](infopage/) é um fork do `traefik/whoami` que mostra ao visitante tudo o que o Traefix
mediu: impressões digitais, cabeçalhos `X-Traefix-*`, versão do TLS, HTTP/2 ou HTTP/3, e uma
**pontuação de automação** que explica por que um acesso parece humano ou robô (coerência entre
`User-Agent`, TLS, HTTP/2 e TCP, listas de robôs e de nuvens).

- **Online**: https://infopage.traefix.tmsoft.com.br;
- **Imagem**: `tmsoftbrasil/traefix-infopage`, usada no exemplo do capítulo 2;
- **Regra**: todo recurso novo do Traefix transmitido em cabeçalho aparece no infopage.

O infopage é um espelho: ele devolve o que recebeu. Atrás do Traefix, isso inclui o que o Traefix mediu
da conexão (TLS, HTTP/2, TCP, tempos), que chega ao backend nos cabeçalhos `X-Traefix-*`. O mesmo
endereço responde de formas diferentes conforme quem pergunta:

| URL | Resposta | Para que serve |
|---|---|---|
| `/` no navegador | página HTML | Abas "Resumo" e "Técnico", pontuação de automação, linha do tempo da conexão |
| `/` no curl, ou `/?format=text` | texto | Servidor, endereço do visitante, pontuação e a requisição crua |
| `/info.md` | Markdown | **Todos os parâmetros**, um por linha (`- chave: valor`), agrupados por seção |
| `/info.json` | JSON | Os mesmos parâmetros, num objeto plano: o ideal para testes automatizados |
| `/api` | JSON | Os dados do `whoami` com os cabeçalhos como listas e a pontuação estruturada |
| `/api/session` | JSON | As últimas 30 requisições do navegador (cookie `infopage_sid`, 30 min) |
| `/data?size=10&unit=MB` | bytes | Corpo do tamanho pedido, para testar banda e cache |
| `/bench` | `1` | Resposta mínima, para medir vazão |
| `/health` | código HTTP | `GET` devolve o código atual (200); `POST` com `500` troca o código |
| `/echo` | WebSocket | Devolve cada mensagem recebida |
| `/openapi.yaml` | YAML | Especificação OpenAPI das rotas HTTP |

Qualquer outro caminho (`/qualquer/coisa`) responde como `/`. As rotas `/`, `/api`, `/info.md` e
`/info.json` aceitam `env=true`, que acrescenta as variáveis de ambiente do container; `/` aceita
`wait=2s`, que atrasa a resposta.

O `/info.md` e o `/info.json` trazem as seções `infopage`, `server`, `request` (com `query.*` e os nomes
dos cookies), `tls` (só quando o próprio infopage termina o TLS), `header` (todos os cabeçalhos),
`header_order` (a ordem em que o cliente enviou os cabeçalhos), `traefix` (cada `X-Traefix-*`, com os
campos `chave=valor` separados: `traefix.timing.tcp_rtt_us`), `client` (navegador ou programa lido do
`User-Agent`), `score` e `rule` (cada regra da pontuação), `session` (com o cookie) e `env`. As chaves são as
mesmas nos dois formatos, e quebras de linha num valor viram `\n`.

```Bash
URL=https://infopage.traefix.tmsoft.com.br

# Página em texto, como o whoami
curl -s $URL/

# Todos os parâmetros, um por linha
curl -s $URL/info.md

# Os mesmos parâmetros em JSON; um campo com jq
curl -s $URL/info.json | jq -r '.params["traefix.ja4"]'
curl -s $URL/info.json | jq '.params | with_entries(select(.key | startswith("traefix.tls.")))'

# JSON do whoami com a pontuação
curl -s $URL/api | jq '.score.passive'

# Forçar HTTP/1.1, HTTP/2 ou HTTP/3 e comparar o que o Traefix mediu
curl -s --http1.1 $URL/info.md | grep -E 'traefix\.(proto|ja4|alpn):'
curl -s --http2   $URL/info.md | grep -E 'traefix\.(proto|ja4|h2):'
curl -s --http3-only $URL/info.md | grep -E 'traefix\.(proto|ja4):'

# Página HTML, como um navegador a pediria
curl -s -H 'Accept: text/html' $URL/ | head

# Linha do tempo da sessão: a navegação cria o cookie, o /api/session o lê
curl -s -c /tmp/ip.cookies -H 'Accept: text/html' $URL/ >/dev/null
curl -s -b /tmp/ip.cookies $URL/info.md >/dev/null
curl -s -b /tmp/ip.cookies $URL/api/session | jq '.requests[] | {n, path, proto, timing}'

# Banda, vazão e saúde
curl -s -o /dev/null -w '%{size_download} bytes em %{time_total}s\n' "$URL/data?size=10&unit=MB"
curl -s $URL/bench
curl -s -o /dev/null -w '%{http_code}\n' $URL/health
```

Trocar o `User-Agent` mostra como a pontuação reage quando o programa **diz** ser outro cliente: o TLS,
o HTTP/2 e o TCP continuam sendo os do curl, e as regras apontam a contradição.

```Bash
UA_CHROME='Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36'
UA_IPHONE='Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1'
UA_GOOGLEBOT='Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)'

# curl dizendo ser o Chrome no Windows: navegador declarado, TLS de curl
curl -s -A "$UA_CHROME" $URL/info.md | grep -E '^- (client|score)\.'

# Só as regras que contradizem a declaração
curl -s -A "$UA_CHROME" $URL/info.json \
  | jq -r '.params | to_entries[] | select(.key | test("^rule\\..*\\.state$")) | select(.value == "contradicao") | .key'

# Um iPhone que chega com TTL e TCP de outro sistema
curl -s -A "$UA_IPHONE" $URL/info.json | jq '.params | {os: ."client.os", role: ."score.role", r: ."score.r", band: ."score.band"}'

# Googlebot de um endereço que não é do Google: robô não verificado
curl -s -A "$UA_GOOGLEBOT" $URL/info.md | grep -E 'score\.(role|r|band):'

# Versão em texto, com a pontuação e as regras que pesaram
curl -s -A "$UA_CHROME" $URL/ | grep '^Automation-'

# Sem User-Agent nenhum
curl -s -H 'User-Agent:' $URL/info.md | grep -E 'header\.User-Agent|score\.role'
```

Para um teste automatizado, o `/info.json` dispensa interpretar texto: cada parâmetro é uma chave de
`params`, com o valor sempre como texto (`"score.r": "88"`), e `sections` diz quais seções vieram. O
formato tem versão (`infopage.version: infopage.info/v1`), que muda quando uma chave muda de nome.

Documentação: [infopage/README.md](infopage/README.md), [infopage/SPEC.md](infopage/SPEC.md) e a
pontuação em [infopage/SCORE.md](infopage/SCORE.md).

## 14 – Testando IPv4, IPv6, TCP e UDP: os registros de DNS

Um site moderno é servido por **três versões do HTTP** (HTTP/1.1 e HTTP/2 sobre TCP, HTTP/3 sobre UDP
com QUIC) e por **duas famílias de IP** (IPv4 e IPv6). O navegador escolhe sozinho a combinação, e quase
sempre escolhe a melhor que encontrar. Isso é ótimo para o visitante e péssimo para quem quer testar: o
teste "funcionou", mas ninguém sabe por qual caminho.

A solução é ter **um nome para cada combinação**. Cada nome fixa a família de IP pelo registro `A`
(IPv4), `AAAA` (IPv6) ou os dois, e fixa o protocolo pelo registro `HTTPS` (RFC 9460), que avisa ao
cliente, antes da primeira conexão, quais protocolos o servidor fala. Do lado do Traefix, uma opção de
TLS e um middleware garantem que o servidor só aceite o protocolo combinado para aquele nome.

Pense em **portas de um mesmo prédio**: a entrada da frente aceita todo mundo, mas para testar cada
uma você precisa trancar as outras. O DNS é a placa que diz qual porta usar; a opção de TLS é a tranca.

### Como o cliente descobre o HTTP/3

Sem registro `HTTPS`, o cliente conecta por TCP (HTTP/2 ou HTTP/1.1), recebe o cabeçalho
`Alt-Svc: h3=":443"` e só **na conexão seguinte** tenta o HTTP/3. Com registro `HTTPS` e `alpn="h3"`,
ele já sabe de antemão e pode abrir o QUIC na primeira tentativa.

```mermaid
flowchart LR
    C["Cliente"] -->|"1. consulta A, AAAA e HTTPS"| DNS["DNS"]
    DNS -->|"sem HTTPS"| TCP["TCP 443<br/>HTTP/2 ou HTTP/1.1"]
    TCP -->|"resposta com Alt-Svc"| UDP["UDP 443<br/>HTTP/3 na proxima vez"]
    DNS -->|"HTTPS alpn=h3"| UDP2["UDP 443<br/>HTTP/3 ja na primeira"]
```

_legenda: os dois caminhos até o HTTP/3; o registro `HTTPS` dispensa a primeira ida pelo TCP._

Dois detalhes do registro `HTTPS` que pegam muita gente:

- **`alpn="h3"` sozinho não basta para forçar UDP**: a RFC 9460 acrescenta `http/1.1` à lista por conta
  própria. Para dizer "só HTTP/3", acrescente `no-default-alpn`;
- **O DNS não obriga nada**: ele só informa. Quem garante que o TCP não responde é o servidor (opção
  de TLS abaixo); sem isso, um navegador que falhe no QUIC volta para o TCP sem avisar.

### A matriz de testes

Os exemplos usam a zona `tmsoft.com.br`, o servidor `170.254.137.76` e `2804:3300:b1ff:ffff::76`, e os
nomes `whoNN.traefix`. Troque pelos seus.

| Grupo | Protocolo | Só IPv4 | Só IPv6 | IPv4 e IPv6 |
|:------|:----------|:-------:|:-------:|:-----------:|
| A | Automático: TCP, HTTP/3 pelo `Alt-Svc` | who01 | who02 | who03 |
| B | Automático: HTTP/3 anunciado no DNS | who05 | who06 | who04 |
| C | **Só HTTP/3** (UDP) | who07 | who08 | who09 |
| D | **Só HTTP/2** (TCP) | who10 | who11 | who12 |
| E | **Só HTTP/1.1** (TCP) | who13 | who14 | who15 |
| F | Variações do registro `HTTPS` | | | who16 a who20 |

Os grupos A e B mostram o que um visitante comum vive; os grupos C, D e E isolam cada protocolo; o grupo
F testa como cada cliente lida com registros `HTTPS` incompletos ou diferentes.

### Os registros de DNS

Para criar todos os nomes, acrescente ao arquivo da zona `tmsoft.com.br` (formato BIND):

```dns
; Grupo A - sem registro HTTPS: TCP primeiro, HTTP/3 so pelo Alt-Svc
who01.traefix   IN A      170.254.137.76
who02.traefix   IN AAAA   2804:3300:b1ff:ffff::76
who03.traefix   IN A      170.254.137.76
who03.traefix   IN AAAA   2804:3300:b1ff:ffff::76

; Grupo B - HTTPS com h3 e h2: o cliente escolhe, ja sabendo do HTTP/3
who04.traefix   IN HTTPS  1 . alpn="h3,h2" ipv4hint=170.254.137.76 ipv6hint=2804:3300:b1ff:ffff::76
who04.traefix   IN A      170.254.137.76
who04.traefix   IN AAAA   2804:3300:b1ff:ffff::76
who05.traefix   IN HTTPS  1 . alpn="h3,h2" ipv4hint=170.254.137.76
who05.traefix   IN A      170.254.137.76
who06.traefix   IN HTTPS  1 . alpn="h3,h2" ipv6hint=2804:3300:b1ff:ffff::76
who06.traefix   IN AAAA   2804:3300:b1ff:ffff::76

; Grupo C - so HTTP/3 (UDP); no-default-alpn tira o http/1.1 implicito
who07.traefix   IN HTTPS  1 . alpn="h3" no-default-alpn ipv4hint=170.254.137.76
who07.traefix   IN A      170.254.137.76
who08.traefix   IN HTTPS  1 . alpn="h3" no-default-alpn ipv6hint=2804:3300:b1ff:ffff::76
who08.traefix   IN AAAA   2804:3300:b1ff:ffff::76
who09.traefix   IN HTTPS  1 . alpn="h3" no-default-alpn ipv4hint=170.254.137.76 ipv6hint=2804:3300:b1ff:ffff::76
who09.traefix   IN A      170.254.137.76
who09.traefix   IN AAAA   2804:3300:b1ff:ffff::76

; Grupo D - so HTTP/2 (TCP)
who10.traefix   IN HTTPS  1 . alpn="h2" ipv4hint=170.254.137.76
who10.traefix   IN A      170.254.137.76
who11.traefix   IN HTTPS  1 . alpn="h2" ipv6hint=2804:3300:b1ff:ffff::76
who11.traefix   IN AAAA   2804:3300:b1ff:ffff::76
who12.traefix   IN HTTPS  1 . alpn="h2" ipv4hint=170.254.137.76 ipv6hint=2804:3300:b1ff:ffff::76
who12.traefix   IN A      170.254.137.76
who12.traefix   IN AAAA   2804:3300:b1ff:ffff::76

; Grupo E - so HTTP/1.1 (TCP)
who13.traefix   IN HTTPS  1 . alpn="http/1.1" ipv4hint=170.254.137.76
who13.traefix   IN A      170.254.137.76
who14.traefix   IN HTTPS  1 . alpn="http/1.1" ipv6hint=2804:3300:b1ff:ffff::76
who14.traefix   IN AAAA   2804:3300:b1ff:ffff::76
who15.traefix   IN HTTPS  1 . alpn="http/1.1" ipv4hint=170.254.137.76 ipv6hint=2804:3300:b1ff:ffff::76
who15.traefix   IN A      170.254.137.76
who15.traefix   IN AAAA   2804:3300:b1ff:ffff::76

; Grupo F - variacoes do registro HTTPS
; who16: HTTPS sem dicas de IP; o cliente busca A e AAAA (o caso mais comum na Internet)
who16.traefix   IN HTTPS  1 . alpn="h3,h2"
who16.traefix   IN A      170.254.137.76
who16.traefix   IN AAAA   2804:3300:b1ff:ffff::76
; who17: dicas incompletas; existe AAAA, mas o HTTPS so traz ipv4hint
who17.traefix   IN HTTPS  1 . alpn="h3,h2" ipv4hint=170.254.137.76
who17.traefix   IN A      170.254.137.76
who17.traefix   IN AAAA   2804:3300:b1ff:ffff::76
; who18: so o HTTPS com dicas, sem A nem AAAA; muitos clientes nao conectam
who18.traefix   IN HTTPS  1 . alpn="h3,h2" ipv4hint=170.254.137.76 ipv6hint=2804:3300:b1ff:ffff::76
; who19: AliasMode (prioridade 0), o HTTPS aponta para outro nome
who19.traefix   IN HTTPS  0 who04.traefix.tmsoft.com.br.
who19.traefix   IN A      170.254.137.76
who19.traefix   IN AAAA   2804:3300:b1ff:ffff::76
; who20: ordem invertida; o cliente deve preferir h2 e deixar o h3 de reserva
who20.traefix   IN HTTPS  1 . alpn="h2,h3" ipv4hint=170.254.137.76 ipv6hint=2804:3300:b1ff:ffff::76
who20.traefix   IN A      170.254.137.76
who20.traefix   IN AAAA   2804:3300:b1ff:ffff::76
```

**CUIDADO**: lembre de **aumentar o serial do SOA** antes de recarregar a zona (`rndc reload tmsoft.com.br`
no BIND). Painéis de DNS (Cloudflare, Route 53, registro.br) aceitam o tipo `HTTPS` com os mesmos campos:
prioridade, destino (`.` quer dizer "o próprio nome") e parâmetros.

**CUIDADO**: na Cloudflare, os nomes com proxy ligado (nuvem laranja) recebem `A`, `AAAA` e `HTTPS` da
própria Cloudflare, e o teste passa a medir a Cloudflare, não o seu servidor. Deixe esses nomes **só DNS**.

Para conferir o que o DNS publicou, execute:

```Bash
for n in $(seq -w 1 20); do
    H=who$n.traefix.tmsoft.com.br;
    echo "== $H";
    dig +short A $H;
    dig +short AAAA $H;
    dig +short HTTPS $H;
done;
```

O `dig` antigo mostra o tipo `HTTPS` como `TYPE65` em hexadecimal; a versão 9.16 ou mais nova do BIND
já mostra os campos por extenso.

### O lado do Traefix: trancar as outras portas

O DNS de cada grupo só **avisa**. Para o servidor **recusar** o que não pertence ao grupo, use duas peças:

- **Opção de TLS com `alpnProtocols`**: no TCP, o cliente e o servidor combinam o protocolo no handshake
  (ALPN). Se a lista do servidor só tem `http/1.1`, quem pede `h2` cai no HTTP/1.1; se só tem `h3`,
  nenhuma conexão TCP fecha o handshake, e o QUIC continua negociando `h3` por conta própria;
- **Middleware que apaga o `Alt-Svc`**: o entrypoint com `http3=true` anuncia o HTTP/3 em toda resposta.
  Nos grupos só TCP, o middleware `headers` com o valor vazio remove o anúncio, e o navegador não migra
  para o QUIC.

| Grupo | `alpnProtocols` no TCP | `Alt-Svc` | Resultado |
|:------|:-----------------------|:----------|:----------|
| A e B, F | padrão (`h2`, `http/1.1`) | anunciado | O cliente escolhe |
| C | `h3` | anunciado | TCP recusado no handshake; só QUIC |
| D | `h2` | apagado | HTTP/2 sobre TCP (veja a exceção abaixo) |
| E | `http/1.1` | apagado | Só HTTP/1.1 sobre TCP |

Para criar as rotas, salve em `$DATADIR/config/protocol-tests.yml` (o diretório `/config` do capítulo 2,
lido pelo provider de arquivo):

```yaml
http:
  middlewares:
    no-alt-svc:
      headers:
        customResponseHeaders:
          Alt-Svc: ""

  routers:
    who-auto:
      rule: >-
        Host(`who01.traefix.tmsoft.com.br`) || Host(`who02.traefix.tmsoft.com.br`) ||
        Host(`who03.traefix.tmsoft.com.br`) || Host(`who04.traefix.tmsoft.com.br`) ||
        Host(`who05.traefix.tmsoft.com.br`) || Host(`who06.traefix.tmsoft.com.br`) ||
        Host(`who16.traefix.tmsoft.com.br`) || Host(`who17.traefix.tmsoft.com.br`) ||
        Host(`who18.traefix.tmsoft.com.br`) || Host(`who19.traefix.tmsoft.com.br`) ||
        Host(`who20.traefix.tmsoft.com.br`)
      entryPoints: [websecure]
      service: infopage@docker
      tls:
        certResolver: letsencrypt

    who-h3:
      rule: >-
        Host(`who07.traefix.tmsoft.com.br`) || Host(`who08.traefix.tmsoft.com.br`) ||
        Host(`who09.traefix.tmsoft.com.br`)
      entryPoints: [websecure]
      service: infopage@docker
      tls:
        certResolver: letsencrypt
        options: only-h3

    who-h2:
      rule: >-
        Host(`who10.traefix.tmsoft.com.br`) || Host(`who11.traefix.tmsoft.com.br`) ||
        Host(`who12.traefix.tmsoft.com.br`)
      entryPoints: [websecure]
      middlewares: [no-alt-svc]
      service: infopage@docker
      tls:
        certResolver: letsencrypt
        options: only-h2

    who-h1:
      rule: >-
        Host(`who13.traefix.tmsoft.com.br`) || Host(`who14.traefix.tmsoft.com.br`) ||
        Host(`who15.traefix.tmsoft.com.br`)
      entryPoints: [websecure]
      middlewares: [no-alt-svc]
      service: infopage@docker
      tls:
        certResolver: letsencrypt
        options: only-h1

tls:
  options:
    only-h3:
      alpnProtocols: [h3]
    only-h2:
      alpnProtocols: [h2]
    only-h1:
      alpnProtocols: [http/1.1]
```

O serviço `infopage@docker` é o container de exemplo do capítulo 2; ele mostra, em cada resposta, o
protocolo e o endereço que o Traefix viu (capítulo 13). Como o provider de arquivo está com `watch=true`,
o Traefix lê o arquivo sem reiniciar.

**ATENÇÃO**: o Go, que faz o TLS do Traefix, tem uma exceção: quando o servidor só fala `h2` e o cliente
só pede `http/1.1`, a conexão é aceita sem ALPN e segue em HTTP/1.1. No grupo D, o navegador sempre pede
`h2` e fica no HTTP/2; só um cliente que peça exclusivamente `http/1.1` (`curl --http1.1`) entra em
HTTP/1.1. Não há opção de TLS que mude isso.

**CUIDADO**: o certificado de cada nome é pedido pelo desafio HTTP-01, que exige o nome resolvendo para o
servidor. Os nomes só IPv6 (`who02`, `who06`, `who08`, `who11`, `who14`) dependem de o servidor responder
na porta 80 pelo IPv6; o `who18`, sem `A` nem `AAAA`, **não passa** no HTTP-01. Para ele, use um
certificado curinga `*.traefix.tmsoft.com.br` emitido pelo desafio DNS-01.

### Conferindo cada combinação

O `curl` 8 com suporte a HTTP/3 testa cada caso sem depender do navegador: `-4` e `-6` fixam a família de
IP, `--http1.1`, `--http2` e `--http3-only` fixam o protocolo. Para percorrer a matriz e ver o que o
Traefix mediu, execute:

```Bash
D=traefix.tmsoft.com.br;

for n in 01 02 03 04 05 06 07 08 09 10 11 12 13 14 15; do
    for ip in -4 -6; do
        for p in --http1.1 --http2 --http3-only; do
            r=$(curl -s $ip $p -m 5 -o /dev/null \
                -w '%{http_version} %{remote_ip}' https://who$n.$D/bench) || r='falhou';
            printf 'who%s %s %-12s %s\n' "$n" "$ip" "$p" "$r";
        done;
    done;
done;
```

O que esperar:

- **who01, who05, who07, who10, who13**: tudo com `-6` falha (não há `AAAA`);
- **who02, who06, who08, who11, who14**: tudo com `-4` falha (não há `A`);
- **who07 a who09**: só `--http3-only` responde, com versão `3`;
- **who10 a who12**: `--http2` responde com versão `2`; `--http1.1` responde com `1.1` pela exceção do
  Go descrita acima; `--http3-only` também responde, porque o QUIC continua aberto na porta 443, mas o
  navegador nunca chega lá, já que não recebe `Alt-Svc` nem registro `h3`;
- **who13 a who15**: `--http1.1` e `--http2` respondem com versão `1.1` (o servidor não oferece `h2`), e o
  `--http3-only` tem a mesma ressalva do QUIC.

Para conferir que o `Alt-Svc` sumiu nos grupos só TCP, execute:

```Bash
curl -sI https://who03.traefix.tmsoft.com.br/ | grep -i alt-svc;
    # alt-svc: h3=":443"; ma=2592000
curl -sI https://who12.traefix.tmsoft.com.br/ | grep -i alt-svc;
    # (nada)
```

No navegador, o teste que vale é o **grupo B e o grupo F**, porque o `curl` comum não consulta o registro
`HTTPS`.
Abra cada nome com a aba "Técnico" do infopage, ou com as ferramentas do desenvolvedor (coluna
"Protocolo" na aba Rede), e compare:

- **Chrome, Edge e Firefox** em geral só consultam o registro `HTTPS` com o DNS seguro (DoH) ligado;
- **Safari** (macOS e iOS) consulta o registro `HTTPS` pelo DNS do sistema;
- O suporte muda de uma versão para outra: o grupo F existe justamente para medir cada navegador.

Na primeira visita ao `who03`, o protocolo aparece como `h2`; depois de recarregar, `h3`. No `who04`, já
aparece `h3` na primeira, e essa diferença é o registro `HTTPS` funcionando.

Referência: [RFC 9460 (registros SVCB e HTTPS)](https://www.rfc-editor.org/rfc/rfc9460),
[RFC 9114 (HTTP/3)](https://www.rfc-editor.org/rfc/rfc9114), opções de TLS em
[`docs/content/reference/routing-configuration/http/tls/tls-options.md`](docs/content/reference/routing-configuration/http/tls/tls-options.md).

## 15 – Métricas

Todas as métricas do Traefix saem nos mesmos backends do Traefik (Prometheus, Datadog, StatsD,
InfluxDB 2 e OTLP). Para ligar o Prometheus, servido no entrypoint `traefik` (porta 8081 do capítulo 2), acrescente:

```Bash
        --metrics.prometheus=true \
```

| Grupo | Prefixo | O que mede |
|:------|:--------|:-----------|
| Impressão digital | `traefik_fingerprint_*` | Registros e lotes exportados, descartados, fila e tempo de envio |
| forwardAuth | `traefik_forwardauth_failopen_total` | Requisições liberadas porque o auth falhou |
| WAF | `traefik_waf_*` | Requisições analisadas, regras acionadas e duração |
| Cluster | `traefik_cluster_*`, `traefik_acme_cluster_*` | Valkey de pé, nós vivos, eleições, emissões, desafios |
| Malha | `traefik_mesh_*` | Pares, ligações, RTT, rotas, requisições encaminhadas, satélites |
| Cache | `traefik_cache_*` | Acertos, coalescências, bytes e objetos guardados, descartes |

Para conferir as métricas do cache, execute:

```Bash
curl -s http://127.0.0.1:8081/metrics | grep ^traefik_cache_requests_total;
    # traefik_cache_requests_total{middleware="api-cache@docker",result="hit",store="default",tier="memory"} 1840
    # traefik_cache_requests_total{middleware="api-cache@docker",result="miss",store="default",tier=""} 31
```

## 16 – Versões, imagens e manutenção do fork

- **Ponto do fork**: tag `fork-point`, `master` do Traefik em `36b2bd1` (base `v3.8.0-rc.3`);
- **Versão**: a tag da imagem e o `traefik version` seguem o `git describe`: a última tag do Traefix, os commits desde ela e o commit, por exemplo `v3.8.0-rc.3-traefix.1-1-g081a992ba`; antes da primeira tag era `fork-point-<n>-g<commit>`;
- **Imagens**: `docker.io/tmsoftbrasil/traefix`, geradas por `scripts/traefix/docker-build.sh` a partir do `Dockerfile.traefix`, que compila a WebUI e o Go;
- **Oficial em dia**: o agente `upstream-tracker` lê as novidades do Traefik e gera tasks em `tasks/upstream/`; as mudanças locais têm prioridade;
- **Bibliotecas**: `quic-go`, `qpack` e `golang.org/x/net` são forks `traefix-*` ligados por `replace` no `go.mod`, conferidos por `scripts/traefix/check-forks.sh`;
- **Testes de ponta a ponta**: `scripts/traefix/e2e-cluster.sh`, `e2e-mesh.sh` e `e2e-satellite.sh` rodam com o binário real.

Os detalhes técnicos de cada recurso (arquivos, ganchos no código do Traefik) ficam no
[TRAEFIX.md](TRAEFIX.md).

## 17 – Compilando a partir do código

O Go exigido está no [`go.mod`](go.mod). Para compilar o binário na sua máquina (a WebUI é gerada
num container, então o Docker precisa estar de pé), execute:

```Bash
git clone https://github.com/patrickbrandao/traefix.git;
cd traefix;
make binary;
./dist/*/*/traefik version;
```

Para gerar a imagem multi-arquitetura (`linux/amd64` e `linux/arm64`) sem depender de nada além do
Docker, use o `Dockerfile.traefix`, que compila a WebUI e o Go dentro do build:

```Bash
docker buildx build -f Dockerfile.traefix \
    --platform linux/amd64,linux/arm64 \
    -t seu-usuario/traefix:dev --push .;
```

Os testes seguem os do Traefik, mais os de ponta a ponta do Traefix:

```Bash
make test-unit;
scripts/traefix/e2e-cluster.sh;
scripts/traefix/e2e-mesh.sh;
scripts/traefix/e2e-satellite.sh;
```

O `e2e-cluster.sh` precisa do `redis-server` e do Pebble
(`go install github.com/letsencrypt/pebble/v2/cmd/pebble@latest`); o `e2e-satellite.sh` usa namespaces
de rede e `iptables` no Linux e, fora dele, roda num container privilegiado do Docker.

Onde fica o código do Traefix dentro do repositório:

| Caminho | Conteúdo |
|:--------|:---------|
| `pkg/fingerprint/` | JA3, JA4, JA4H, JA4T, Akamai h2, QUIC e exportação |
| `pkg/middlewares/coraza/` | WAF Coraza |
| `pkg/middlewares/httpcache/`, `pkg/cache/` | Cache HTTP |
| `pkg/cluster/` | Cluster no Valkey: nós, travas e eventos |
| `pkg/mesh/` | Malha entre servidores e satélites |
| `pkg/provider/acme/store_*.go`, `coordinator.go` | `certStore` e eleição dos pedidos à CA |
| `scripts/traefix/` | Build, deploy e testes de ponta a ponta |
| `infopage/` | Página que mostra o que o Traefix mediu |

## 18 – Licença e créditos

O Traefix é distribuído sob a mesma [licença MIT](LICENSE.md) do Traefik. Ele é um fork do
[Traefik](https://github.com/traefik/traefik), de Containous SAS e Traefik Labs, a quem pertence o
núcleo do proxy; a documentação oficial do Traefik, em [doc.traefik.io](https://doc.traefik.io/traefik),
continua valendo para tudo o que não é exclusivo do Traefix.

O binário inclui o [OWASP Coraza](https://github.com/corazawaf/coraza) e o
[OWASP Core Rule Set](https://coreruleset.org), sob a licença Apache 2.0. A lista completa de
terceiros está no [NOTICE](NOTICE).

O Traefix não é afiliado à Traefik Labs; "Traefik" é marca dos seus donos e aparece aqui só para
indicar a origem do código.
