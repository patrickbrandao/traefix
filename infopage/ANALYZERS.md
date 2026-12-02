# Equivalência com os analisadores públicos de conexão

Conferência de 2026-12-02: cada parâmetro que três páginas públicas mostram sobre a conexão, onde ele está
no Traefix (cabeçalho `X-Traefix-*`) e no infopage (`/info.md`, `/info.json`, aba "Técnico"), e os erros
dessas páginas que o Traefix não repete. As três foram consultadas da mesma máquina (macOS, curl 8.7.1) com
minutos de diferença do infopage; os valores reais estão nos testes `derived_test.go` e
`pkg/fingerprint/tcp_test.go` (`TestParseSYN_fields`).

- Chaves `transport.*`, `tls.*`, `tls-hello.*`, `h2-detail.*`, `timing.*`: campos dos cabeçalhos
  `X-Traefix-Transport`, `-Tls`, `-Tls-Hello`, `-H2-Detail`, `-Timing`; no `/info.md` levam o prefixo `traefix.`.
- Chaves `derived.*` e `analysis.*`: calculadas pelo infopage (`derived.go`) a partir desses cabeçalhos.
- Os campos do SYN e do `TCP_INFO` exigem `fingerprint.tcp` no entrypoint (Linux).

## tcp4.ispfocus.net.br/api/analyze

Lê o `TCP_INFO` do servidor; não vê o SYN.

| Parâmetro | Aqui | Observação |
|---|---|---|
| `client_ip`, `client_port` | `X-Traefix-Src-Ip`, `X-Traefix-Src-Port` | |
| `is_ipv6`, `ip_version` | `transport.ipv`, `derived.ip.is_ipv6`, `derived.ip.version` | `ipv` agora sai também sem `fingerprint.tcp`. |
| `ipv6_type` | `derived.ip.kind` | `native`, `6to4`, `teredo`, `nat64`, `ula`, `link-local`; em IPv4, `public`, `private`, `cgnat`. |
| `protocol` | `X-Traefix-Proto` | `h1`, `h2`, `h3`: o protocolo do cliente, não o do backend. |
| `tcp_mss`, `raw_snd_mss` | `transport.mss_snd` | MSS de envio, já sem os 12 bytes dos timestamps. |
| `raw_rcv_mss` | `transport.mss_rcv` | Começa em 536 e só sobe com segmentos grandes: não é dado do cliente. |
| `raw_adv_mss` | `transport.mss_adv` | Dado do servidor. |
| `mtu_path`, `tcp_mss_grade.mtu_implied` | `transport.mtu_est`, `derived.mtu.estimate` | MSS do SYN + 40 (IPv4) ou + 60 (IPv6). |
| `tcp_mss_grade.percent`, `.label` | `derived.mtu.grade`, `derived.mtu.class`, `derived.mtu.reading` | Régua de [CRITERIA.md](CRITERIA.md). |
| `mtu_expected`, `mtu_gap` | `derived.mtu.expected`, `derived.mtu.gap` | Referência de 1500 e diferença para ela. |
| `mtu_server` | `derived.mtu.server` | **Erro do site**: responde 1488 (`advmss` + 40) para uma interface de 1500; faltam os 12 bytes dos timestamps, que ele soma no `mtu_path`. |
| `path_mtu_pmtud` | `transport.pmtu`, `derived.mtu.server_route` | MTU da rota do servidor ao cliente, não o do cliente. |
| `opt_timestamps`, `opt_sack`, `opt_wscale`, `opt_ecn` | `transport.opt_ts`, `opt_sack`, `opt_wscale`, `opt_ecn` | Negociadas; as oferecidas são `syn_ts`, `syn_sack`, `syn_wscale`, `syn_ecn`. |
| `client_wscale`, `server_wscale` | `transport.wscale_snd`, `transport.wscale_rcv` | |
| `client_rwin_max` | `derived.tcp.rwin_max`, `derived.tcp.wscale_factor` | 65535 × 2^escala: teto teórico e fator multiplicador. |
| `bdp_mbps` | `derived.tcp.rwin_ceiling_mbps` | **Erro do site**: o nome diz BDP, o valor é `rwin_max` × 8 ÷ RTT, um teto que nenhuma conexão alcança sozinha. |
| `rtt_us`, `rtt_ms` | `transport.rtt_us`, `derived.rtt.smoothed_ms` | RTT suavizado; o do caminho é `derived.rtt.path_us` (mínimo ou handshake). |
| `rttvar_us`, `rttvar_ms` | `transport.rttvar_us`, `derived.rtt.var_ms` | Não é jitter: o kernel o inicia em RTT/2. |
| `total_retrans` | `transport.retrans` | |
| `server_host` | `X-Traefix-Server-Ip` | |
| `tls_version`, `tls_cipher` | `tls.ver`, `tls.cipher` | |
| `findings[]` (MSS, Window, SACK, Timestamps, ECN) | `analysis.mtu`, `.window_scale`, `.sack`, `.timestamps`, `.ecn` e mais `.latency`, `.hops`, `.retrans`, `.df`, `.ip_options`, `.ip_ecn`, `.dscp`, `.tfo` | Cada um com `state`, `name`, `value`, `text`. |
| `tcp_mss_grade.description` | — | **Erro do site**: diz "timestamps OFF" com `opt_timestamps: true`. |
| `score` | — | Nota de qualidade de 0 a 100: não reproduzida. Quase nada no SYN e no `TCP_INFO` de uma conexão recém-aberta mede qualidade ([CRITERIA.md](CRITERIA.md)). |
| `fix_*`, `verify_*` | — | Comandos de ajuste para o usuário, não dados da conexão. |

## tcpip.incolumitas.com/classify?detail=1

Captura o SYN e o compara com uma base de sistemas.

| Parâmetro | Aqui | Observação |
|---|---|---|
| `src_ip`, `src_port`, `dst_ip`, `dst_port` | `X-Traefix-Src-Ip`, `-Src-Port`, `-Server-Ip`, `-Dst-Port` | |
| `ip_version`, `ip_protocol` | `transport.ipv`, `derived.ip.protocol`, `derived.ip.protocol_name` | |
| `ip_hdr_length` | `derived.ip.ihl`, `derived.ip.header_len` | De `transport.ipopt`. |
| `ip_tos` | `transport.dscp`, `transport.ecn`, `derived.ip.tos` | |
| `ip_total_length` | `transport.syn_len` | |
| `ip_id` | `transport.ipid` | |
| `ip_df`, `ip_mf`, `ip_rf`, `ip_off` | `transport.df`, `transport.ip_frag`, `derived.ip.df`, `.mf`, `.rf`, `.frag_offset` | **Erro do site**: `ip_off` 16384 é a palavra inteira (o bit DF), não o deslocamento, que é zero. |
| `ip_ttl` | `X-Traefix-Ttl`, `transport.ttl`, `ttl_init`, `hops` | |
| `ip_checksum` | `transport.ip_csum` | |
| `ip_plen`, `ip_nxt` (IPv6) | `derived.ip.payload_len`, `derived.ip.next_header`, `derived.ip.next_header_name`, `transport.flow_label` | Com cabeçalhos de extensão (`ip6_ext`), `next_header` é o primeiro cabeçalho da cadeia. |
| `tcp_flags` | `transport.syn_flags`, `derived.tcp.flags`, `derived.tcp.flags_names` | 194 = SYN, ECE, CWR. |
| `tcp_seq`, `tcp_ack`, `tcp_urp`, `tcp_checksum` | `transport.syn_seq`, `syn_ack`, `syn_urg`, `syn_csum` | |
| `tcp_off`, `tcp_header_length` | `transport.syn_hdr_len`, `derived.tcp.data_offset` | **Erro do site**: `tcp_header_length` 20 ao lado de `tcp_off` 11; o cabeçalho tem 44 bytes. |
| `tcp_window_size`, `tcp_window_scaling`, `tcp_mss` | `transport.syn_win`, `syn_wscale`, `syn_mss` | |
| `tcp_timestamp`, `tcp_timestamp_echo_reply` | `transport.syn_tsval`, `transport.syn_tsecr` | |
| `tcp_options`, `tcp_options_ordered` | `transport.syn_opts`, `transport.syn_opts_hex`, `derived.tcp.options`, `derived.tcp.options_padding`, `X-Traefix-P0f` | **Diferença de leitura**: o site lista dois EOL (`E,E`); depois do EOL os bytes são preenchimento (RFC 9293). `syn_opts` segue o tshark do JA4T (`0-0`), o p0f e `derived.tcp.options` contam um EOL e 1 byte (`eol+1`). |
| `cap_len`, `header_len` | `transport.syn_len` | O site soma os 14 bytes do Ethernet, que o SYN salvo pelo kernel não tem. |
| `ts` | `derived.tcp.syn_time_est` | `accepted` menos `rtt_syn_us`: o kernel não guarda a hora do SYN. |
| `os_highest_class`, `avg_score_os_class`, `perfect_score`, `num_fingerprints` | `derived.os.tcp_stack`, `derived.os.ttl_family`, `X-Traefix-Ja4t`, `X-Traefix-P0f` | Método diferente: aqui o SYN é reconhecido pelas três pilhas medidas (Apple, Linux, Windows), sem base de pontuação. O site responde "iOS" para um macOS: a pilha é a mesma. |
| `os_mismatch` | `derived.os.mismatch`, regras `TCP-*` de [SCORE.md](SCORE.md) | Só com sistema no `User-Agent`. |

## tls.peet.ws/api/all

Código em `pagpeter/TrackMe`, lido para conferir os formatos.

| Parâmetro | Aqui | Observação |
|---|---|---|
| `ip`, `http_version`, `method`, `user_agent` | `X-Traefix-Src-Ip`, `-Src-Port`, `X-Traefix-Proto`, `request.method`, `header.User-Agent` | |
| `tls.ciphers` | `tls-hello.ciphers`, `derived.tls.ciphers_names` | O site deixa `0x00C0` e `0x00C4` sem nome (Camellia) e chama `0x00FF` de `TLS_EMPTY_RENEGOTIATION_INFO`, sem o `_SCSV`. |
| `tls.extensions[].name` | `tls-hello.exts`, `derived.tls.exts_names` | |
| `supported_versions` | `tls-hello.versions`, `derived.tls.versions_names` | |
| `key_share` | `tls-hello.key_shares`, `tls-hello.key_share_lens`, `derived.tls.key_shares_names` | A chave pública em si só no ClientHello cru (`X-Traefix-Client-Hello`, `headerDetail: raw`). |
| `server_name` | `tls.sni` | |
| `ec_point_formats`, `supported_groups`, `signature_algorithms` | `tls-hello.point_formats`, `groups`, `sigalgs`, `derived.tls.point_formats_names`, `derived.tls.groups_names`, `derived.tls.sigalgs_names` | |
| `application_layer_protocol_negotiation` | `tls-hello.alpn`, `X-Traefix-Alpn` | |
| demais extensões | `tls-hello.psk_modes`, `cert_compress`, `record_limit`, `alps`, `sigalgs_cert`, `deleg_creds`, `status_req`, `ticket_len`, `padding`, `max_frag`, `heartbeat`, `ech_ext` e nomes em `derived.tls.*` | |
| `tls_version_record` | `tls-hello.legacy_ver`, `derived.tls.legacy_version_code` | **Erro do site**: é a versão do ClientHello (771), não a do record. A do record é `tls-hello.record_ver` (`0301`, 769 no curl). |
| `tls_version_negotiated` | `tls.ver`, `derived.tls.version_code` | |
| `ja3`, `ja3_hash` | `X-Traefix-Ja3-String`, `X-Traefix-Ja3` | Iguais. |
| `ja4`, `ja4_r` | `X-Traefix-Ja4`, `X-Traefix-Ja4r` | **Erro do site**: `t13d497h2` no lugar de `t13d4907h2` (contagens sem os dois dígitos); também usa sempre `d` e a versão negociada, onde a especificação da FoxIO manda a maior oferecida. Os dois hashes são iguais. |
| `peetprint`, `peetprint_hash` | `derived.tls.peetprint`, `derived.tls.peetprint_hash` | Iguais, com as manias do original (modo PSK `0` quando ausente). |
| `client_random`, `session_id` | `tls-hello.random`, `tls-hello.session_id`, `tls-hello.session_id_len` | Aleatórios por conexão. |
| `http2.akamai_fingerprint`, `_hash` | `X-Traefix-H2`, `derived.h2.akamai_hash` | Iguais. |
| `sent_frames[]` | `h2-detail.frames`, `h2-detail.first_stream`, `h2-detail.settings`, `window_update`, `priority`, `headers_priority`, `first_headers_flags`, `pseudo`, `derived.h2.settings_names`, `derived.h2.pseudo_names`, `derived.h2.first_headers_flags_names`, `header_order.*` | Os quadros até o primeiro `HEADERS`, com o tamanho e as flags por nome. |
| `http1.headers` (em HTTP/1.1) | `header_order.*`, `header.*` | Ordem original dos cabeçalhos em `X-Traefix-Header-Order`. |
| `tcpip.ip.ttl`, `tcpip.tcp.window` | `transport.ttl`, `transport.wnd_snd`, `derived.tcp.window_raw` | De um pacote posterior ao SYN. `tcpip.tcp.seq`, `ack` e `checksum` desse pacote não existem aqui: o Traefix não captura pacotes. |
| `tcp_syn.*` | `transport.syn_*`, `transport.df`, `transport.ipid` | `options_raw` é `syn_opts_hex`; `payload_len` é `syn_payload`. |
| `tcpip.p0f` | `X-Traefix-P0f` | **Diferença do site**: escreve `48+?` e a janela literal de propósito; o p0f calcula a distância (`48+16`) e a janela como múltiplo do MSS, e é isso que o Traefix segue, conferido com o p0f 3.09b. |

## O que mudou no Traefix por causa desta conferência

- `X-Traefix-Transport`: `ip_frag`, `ip_csum`, `syn_flags`, `syn_seq`, `syn_ack`, `syn_urg`, `syn_csum`,
  `syn_hdr_len`, `syn_payload`, `syn_tsval`, `syn_tsecr`, `syn_opts_hex`, `opt_wscale`, `wnd_snd`; `ipv` sem o SYN.
- `X-Traefix-Tls-Hello`: `record_ver`, `session_id_len`, `comp`, `key_share_lens`, `sigalgs_cert`, `deleg_creds`,
  `status_req`, `ticket_len`, `padding`, `random`, `session_id`.
- `X-Traefix-H2-Detail`: `frames`, `first_stream`.
- infopage: seções `derived` e `analysis` em `/info.md` e `/info.json`, cartão "Valores derivados" na aba
  "Técnico".

As medidas de cada site variam com o caminho: o tls.peet.ws viu MSS 1400 e TTL 48, o tcpip.incolumitas.com
1412 e 50, o Traefix 1412 e 47. Não é erro de ninguém.
