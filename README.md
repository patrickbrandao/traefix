# Traefix

O **Traefix** é um fork do [Traefik Proxy](https://github.com/traefik/traefik) mantido em
`github.com/patrickbrandao/traefix`. Ele faz tudo o que o Traefik faz e acrescenta recursos de
**segurança**, **alta disponibilidade** e **desempenho**: impressão digital dos clientes, WAF embutido,
certificados compartilhados entre servidores, uma malha que liga vários servidores sem rede overlay,
satélites atrás de NAT e cache HTTP.

Este começo do README explica cada mudança do Traefix para quem não vive de proxy reverso, com
desenhos e exemplos de `docker run`. A documentação original do Traefik continua logo abaixo, em
[Traefik (projeto original)](#traefik-projeto-original).

Capítulos:

1. [O que é um proxy reverso e onde o Traefix entra](#1--o-que-é-um-proxy-reverso-e-onde-o-traefix-entra)
2. [Rodando o Traefix no Docker](#2--rodando-o-traefix-no-docker)
3. [Impressão digital dos clientes (fingerprint)](#3--impressão-digital-dos-clientes-fingerprint)
4. [Usando a impressão digital: regras, listas e logs](#4--usando-a-impressão-digital-regras-listas-e-logs)
5. [forwardAuth que não derruba o site (fail-open)](#5--forwardauth-que-não-derruba-o-site-fail-open)
6. [WAF Coraza embutido](#6--waf-coraza-embutido)
7. [Onde os certificados ficam guardados](#7--onde-os-certificados-ficam-guardados)
8. [Cluster: vários Traefix dividindo os certificados](#8--cluster-vários-traefix-dividindo-os-certificados)
9. [Malha entre servidores](#9--malha-entre-servidores)
10. [Satélite atrás de NAT](#10--satélite-atrás-de-nat)
11. [Cache HTTP](#11--cache-http)
12. [Infopage: veja o que o Traefix enxerga](#12--infopage-veja-o-que-o-traefix-enxerga)
13. [Métricas](#13--métricas)
14. [Versões, imagens e manutenção do fork](#14--versões-imagens-e-manutenção-do-fork)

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
o **infopage** (capítulo 12), que mostra o que o Traefix enxerga de você:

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
docker exec traefix /traefik version;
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

## 7 – Onde os certificados ficam guardados

O Traefik original guarda todos os certificados do Let's Encrypt num arquivo só, o `acme.json`. Se
você precisa do certificado em outro programa (um servidor de e-mail, por exemplo), tem que extrair
do JSON. O Traefix permite escolher a **fonte da verdade** (`certStore.primary`) e as **cópias**
(`certStore.export`):

- **`file`**: o `acme.json` de sempre;
- **`dir`**: um diretório por domínio com `fullchain.pem`, `cert.pem`, `chain.pem` e `privkey.pem`, no layout do projeto `traefik-certs`;
- **`redis`**: o Valkey/Redis do cluster, compartilhado por vários Traefix (capítulo 8).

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

## 8 – Cluster: vários Traefix dividindo os certificados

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

## 9 – Malha entre servidores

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

## 10 – Satélite atrás de NAT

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

## 11 – Cache HTTP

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

## 12 – Infopage: veja o que o Traefix enxerga

O [infopage](infopage/) é um fork do `traefik/whoami` que mostra ao visitante tudo o que o Traefix
mediu: impressões digitais, cabeçalhos `X-Traefix-*`, versão do TLS, HTTP/2 ou HTTP/3, e uma
**pontuação de automação** que explica por que um acesso parece humano ou robô (coerência entre
`User-Agent`, TLS, HTTP/2 e TCP, listas de robôs e de nuvens).

- **Online**: https://infopage.traefix.tmsoft.com.br;
- **Imagem**: `tmsoftbrasil/traefix-infopage`, usada no exemplo do capítulo 2;
- **Regra**: todo recurso novo do Traefix transmitido em cabeçalho aparece no infopage.

## 13 – Métricas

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

## 14 – Versões, imagens e manutenção do fork

- **Ponto do fork**: tag `fork-point`, `master` do Traefik em `36b2bd1` (base `v3.8.0-rc.3`);
- **Versão**: a tag da imagem e o `traefik version` seguem o `git describe`: a última tag do Traefix, os commits desde ela e o commit, por exemplo `v3.8.0-rc.3-traefix.1-1-g081a992ba`; antes da primeira tag era `fork-point-<n>-g<commit>`;
- **Imagens**: `docker.io/tmsoftbrasil/traefix`, geradas por `scripts/traefix/docker-build.sh` a partir do `Dockerfile.traefix`, que compila a WebUI e o Go;
- **Oficial em dia**: o agente `upstream-tracker` lê as novidades do Traefik e gera tasks em `tasks/upstream/`; as mudanças locais têm prioridade;
- **Bibliotecas**: `quic-go`, `qpack` e `golang.org/x/net` são forks `traefix-*` ligados por `replace` no `go.mod`, conferidos por `scripts/traefix/check-forks.sh`;
- **Testes de ponta a ponta**: `scripts/traefix/e2e-cluster.sh`, `e2e-mesh.sh` e `e2e-satellite.sh` rodam com o binário real.

Os detalhes técnicos de cada recurso (arquivos, ganchos no código do Traefik) ficam no
[TRAEFIX.md](TRAEFIX.md).

---

# Traefik (projeto original)

O texto a seguir é o README do Traefik oficial, sem alterações.


<p align="center">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/content/assets/img/traefik.logo-dark.png">
      <source media="(prefers-color-scheme: light)" srcset="docs/content/assets/img/traefik.logo.png">
      <img alt="Traefik" title="Traefik" src="docs/content/assets/img/traefik.logo.png">
    </picture>
</p>

[![Docs](https://img.shields.io/badge/docs-current-brightgreen.svg)](https://doc.traefik.io/traefik)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](https://github.com/traefik/traefik/blob/master/LICENSE.md)
[![Join the community support forum at https://community.traefik.io/](https://img.shields.io/badge/style-register-green.svg?style=social&label=Discourse)](https://community.traefik.io/)
[![Twitter](https://img.shields.io/twitter/follow/traefik.svg?style=social)](https://twitter.com/intent/follow?screen_name=traefik)

Traefik (pronounced _traffic_) is a modern HTTP reverse proxy and load balancer that makes deploying microservices easy.
Traefik integrates with your existing infrastructure components ([Docker](https://www.docker.com/), [Swarm mode](https://docs.docker.com/engine/swarm/), [Kubernetes](https://kubernetes.io), [Consul](https://www.consul.io/), [Etcd](https://coreos.com/etcd/), [Rancher v2](https://rancher.com), [Amazon ECS](https://aws.amazon.com/ecs), ...) and configures itself automatically and dynamically.
Pointing Traefik at your orchestrator should be the _only_ configuration step you need.

---

. **[Overview](#overview)** .
**[Features](#features)** .
**[Supported backends](#supported-backends)** .
**[Quickstart](#quickstart)** .
**[Web UI](#web-ui)** .
**[Documentation](#documentation)** .

. **[Support](#support)** .
**[Release cycle](#release-cycle)** .
**[Contributing](#contributing)** .
**[Maintainers](#maintainers)** .
**[Credits](#credits)** .

---

:warning: When migrating to a new major version of Traefik, please refer to the [migration guide](https://doc.traefik.io/traefik/migrate/v2-to-v3/) to ensure a smooth transition and to be aware of any breaking changes.


## Overview

Imagine that you have deployed a bunch of microservices with the help of an orchestrator (like Swarm or Kubernetes) or a service registry (like etcd or consul).
Now you want users to access these microservices, and you need a reverse proxy.

Traditional reverse-proxies require that you configure _each_ route that will connect paths and subdomains to _each_ microservice. 
In an environment where you add, remove, kill, upgrade, or scale your services _many_ times a day, the task of keeping the routes up to date becomes tedious. 

**This is when Traefik can help you!**

Traefik listens to your service registry/orchestrator API and instantly generates the routes so your microservices are connected to the outside world -- without further intervention from your part. 

**Run Traefik and let it do the work for you!** 
_(But if you'd rather configure some of your routes manually, Traefik supports that too!)_

![Architecture](docs/content/assets/img/traefik-architecture.png)

## Features

- Continuously updates its configuration (No restarts!)
- Supports multiple load balancing algorithms
- Provides HTTPS to your microservices by leveraging [Let's Encrypt](https://letsencrypt.org) (wildcard certificates support)
- Circuit breakers, retry
- See the magic through its clean web UI
- WebSocket, HTTP/2, gRPC ready
- Provides metrics (Rest, Prometheus, Datadog, Statsd, InfluxDB 2.X)
- Keeps access logs (JSON, CLF)
- Fast
- Exposes a Rest API
- Packaged as a single binary file (made with :heart: with go) and available as an [official](https://hub.docker.com/r/traefik/traefik/) docker image

## Supported Backends

- [Docker](https://doc.traefik.io/traefik/providers/docker/) / [Swarm mode](https://doc.traefik.io/traefik/providers/docker/)
- [Kubernetes](https://doc.traefik.io/traefik/providers/kubernetes-crd/)
- [ECS](https://doc.traefik.io/traefik/providers/ecs/)
- [File](https://doc.traefik.io/traefik/providers/file/)

## Quickstart

To get your hands on Traefik, you can use the [5-Minute Quickstart](https://doc.traefik.io/traefik/getting-started/quick-start/) in our documentation (you will need Docker).

## Web UI

You can access the simple HTML frontend of Traefik.

![Web UI Providers](docs/content/assets/img/webui-dashboard.png)

## Documentation

You can find the complete documentation of Traefik v3 at [https://doc.traefik.io/traefik/](https://doc.traefik.io/traefik/).

## Support

To get community support, you can:

- join the Traefik community forum: [![Join the chat at https://community.traefik.io/](https://img.shields.io/badge/style-register-green.svg?style=social&label=Discourse)](https://community.traefik.io/)

If you need commercial support, please contact [Traefik.io](https://traefik.io) by mail: <mailto:support@traefik.io>.

## Download

- Grab the latest binary from the [releases](https://github.com/traefik/traefik/releases) page and run it with the [sample configuration file](https://raw.githubusercontent.com/traefik/traefik/master/traefik.sample.toml):

```shell
./traefik --configFile=traefik.toml
```

- Or use the official tiny Docker image and run it with the [sample configuration file](https://raw.githubusercontent.com/traefik/traefik/master/traefik.sample.toml):

```shell
docker run -d -p 8080:8080 -p 80:80 -v $PWD/traefik.toml:/etc/traefik/traefik.toml traefik
```

- Or get the sources:

```shell
git clone https://github.com/traefik/traefik
```

## Introductory Videos

You can find high level and deep dive videos on [videos.traefik.io](https://videos.traefik.io).

## Maintainers

We are strongly promoting a philosophy of openness and sharing, and firmly standing against the elitist closed approach. Being part of the core team should be accessible to anyone who is motivated and want to be part of that journey!
This [document](docs/content/contributing/maintainers-guidelines.md) describes how to be part of the [maintainers' team](docs/content/contributing/maintainers.md) as well as various responsibilities and guidelines for Traefik maintainers.
You can also find more information on our process to review pull requests and manage issues [in this document](https://github.com/traefik/contributors-guide/blob/master/issue_triage.md).

## Contributing

If you'd like to contribute to the project, refer to the [contributing documentation](CONTRIBUTING.md).

Please note that this project is released with a [Contributor Code of Conduct](CODE_OF_CONDUCT.md).
By participating in this project, you agree to abide by its terms.

## Release Cycle

- We usually release 3/4 new versions (e.g. 1.1.0, 1.2.0, 1.3.0) per year.
- Release Candidates are available before the release (e.g. 1.1.0-rc1, 1.1.0-rc2, 1.1.0-rc3, 1.1.0-rc4, before 1.1.0).
- Bug-fixes (e.g. 1.1.1, 1.1.2, 1.2.1, 1.2.3) are released as needed (no additional features are delivered in those versions, bug-fixes only).

Each version is supported until the next one is released (e.g. 1.1.x will be supported until 1.2.0 is out).

We use [Semantic Versioning](https://semver.org/).

## Mailing Lists

- General announcements, new releases: mail at news+subscribe@traefik.io or on [the online viewer](https://groups.google.com/a/traefik.io/forum/#!forum/news).
- Security announcements: mail at security+subscribe@traefik.io or on [the online viewer](https://groups.google.com/a/traefik.io/forum/#!forum/security).

## Credits

Kudos to [Peka](https://www.instagram.com/pierroks/) for his awesome work on the gopher's logo!

The gopher's logo of Traefik is licensed under the Creative Commons 3.0 Attributions license.

The gopher's logo of Traefik was inspired by the gopher stickers made by [Takuya Ueda](https://twitter.com/tenntenn).
The original Go gopher was designed by [Renee French](https://reneefrench.blogspot.com/).
