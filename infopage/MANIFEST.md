# Manifesto dos protocolos

A seção `manifest` de `/info.md` e `/info.json` (e o cartão "Manifesto dos protocolos" da aba "Técnico")
lista **tudo o que os cabeçalhos IP, TCP, UDP, QUIC, TLS, HTTP/2 e HTTP/3 podem trazer na abertura de uma
conexão**, com o estado de cada item. As linhas são as mesmas para toda requisição (hoje 306), então a
diferença entre dois clientes é um `diff` de dois manifestos:

```bash
curl -s 'https://infopage.traefix.tmsoft.com.br/info.md?section=manifest' > a.md
# ... do outro cliente, ou com outra ferramenta ...
diff a.md b.md
```

`?section=` aceita vários nomes separados por vírgula (`manifest,derived`) e vale para `/info.json`.

## Estados

| Estado | Significado |
|---|---|
| `present` | O cliente enviou o item, ou ligou o bit. O valor vem em seguida quando é estável. |
| `absent` | O cliente não enviou o item, ou deixou o bit desligado. |
| `not_collected` | O Traefix não informou o item nesta conexão: opção desligada (`fingerprint.tcp`, `fingerprint.quicInitial`, `headerDetail`), Traefix antigo, cabeçalho cortado pelo tamanho, ou algo que nenhuma interface de socket entrega. |
| `not_applicable` | Item de outro protocolo: campo IPv6 num pacote IPv4, TCP numa conexão QUIC. |

Uma linha nunca traz valor que muda de uma conexão para outra do mesmo cliente (portas, números de
sequência, timestamps, bytes aleatórios, checksums, identificador de configuração do ECH): esses ficam nos
cabeçalhos do Traefix. Para eles o manifesto diz só `zero` ou `nonzero`, ou só `present`. Ficam de fora também
os tamanhos que seguem o site e não o cliente (`server_name`, `padding`, `session_ticket`, `pre_shared_key`,
`encrypted_client_hello`).

Linhas que mudam sozinhas, por desenho do cliente: `tls.extensions.order` (o Chrome embaralha as extensões a
cada conexão; `tls.extensions.sorted` não muda) e as de `tls.negotiated.*`, que dependem também do servidor.

## Inventário

Levantado das RFCs de cada camada e dos registros da IANA lidos em 2026-12-02 (`registry.go`, gerado dos CSVs
da IANA). Cada código de um registro tem a sua linha; um código fora do registro aparece na linha
`unregistered` do grupo.

| Grupo | Itens | Fonte |
|---|---|---|
| `ip4.*` | `version`, `ihl`, `dscp`, `ecn`, `total_length`, `identification`, `flag_reserved`, `flag_df`, `flag_mf`, `fragment_offset`, `ttl_initial`, `protocol`, `header_checksum`, `options` | RFC 791, 2474, 3168, 6864 |
| `ip4.option.*` | As 29 opções do registro (EOOL, NOP, SEC, LSR, TS, RR, SSR, Router Alert, Quick-Start, experimentais…), mais `unregistered` | IANA IP Option Numbers |
| `ip6.*` | `version`, `dscp`, `ecn`, `flow_label`, `payload_length`, `hop_limit_initial`, `extension_headers` | RFC 8200, 6437 |
| `ip6.extension.*` | Hop-by-Hop (0), Routing (43), Fragment (44), ESP (50), AH (51), Destination Options (60), Mobility (135), HIP (139), Shim6 (140), experimentais (253, 254) | IANA IPv6 Extension Header Types |
| `tcp.*` | `data_offset`, os 3 bits reservados, as 9 flags (AE, CWR, ECE, URG, ACK, PSH, RST, SYN, FIN), `window`, `sequence_number`, `acknowledgment_number`, `urgent_pointer`, `checksum`, `payload`, `options`, `options_order`, `options_padding` | RFC 9293, 3168, 9768; IANA TCP Header Flags |
| `tcp.option.*` | Os 43 tipos do registro: EOL, NOP, MSS, Window Scale, SACK Permitted, SACK, Timestamps, os obsoletos (Echo, CC, MD5…), User Timeout, TCP-AO, MPTCP, Fast Open, TCP-ENO, AccECN, experimentais (253, 254) e os reservados em uso sem registro (31 a 33, 70, 76 a 78), mais `unregistered` | IANA TCP Option Kind Numbers |
| `udp.*` | `length`, `checksum`, `options_rfc9868` | RFC 768, 9868 |
| `quic.*` | `version`, `initial_datagram_size`, `initial_datagrams`, `dcid_length`, `scid_length`, `token`, `packet_number_length`, `first_packet_number`, `reserved_bits`, `initial_frames`, `transport_parameters_order` | RFC 9000, 9001, 9369 |
| `quic.transport_parameter.*` | Os 33 parâmetros do registro (inclusive os provisórios do Google), `grease`, `unregistered` | IANA QUIC Transport Parameters |
| `tls.negotiated.*` | `version`, `cipher`, `group`, `alpn`, `resumed`, `ech_accepted`, `client_certificate`, `hello_retry_request` | RFC 8446 |
| `tls.record.*`, `tls.hello.*` | `version` e `count` dos records; `legacy_version`, `session_id`, `compression_methods`, `trailing_bytes`, `truncated_header` | RFC 8446 §4.1.2, §5.1 |
| `tls.ciphers.*`, `tls.grease.*` | `count`, `order`, as duas SCSV (`00ff`, `5600`); GREASE em cifras, extensões, grupos, key shares, algoritmos e versões | RFC 5746, 7507, 8701 |
| `tls.extensions.*` | `count`, `order`, `sorted` | |
| `tls.extension.*` | Os 66 tipos do registro (0 a 63, `trust_anchors`, `ech_outer_extensions`, `encrypted_client_hello`, `renegotiation_info`) e os 5 fora dele que os navegadores enviam (NPN, ALPS antigo e novo, Channel ID, parâmetros QUIC de rascunho), com `len=` e o conteúdo que o Traefix leu, mais `unregistered` | IANA TLS ExtensionType Values |
| `http2.*` | `settings_order`, `setting.*` (os 10 do registro, `grease`, `unregistered`), `window_update`, `priority_frames`, `headers_priority`, `first_headers_flags`, `pseudo_header_order`, `frames_order`, `first_stream` | RFC 9113, 9218; IANA HTTP/2 Settings |
| `http3.*` | `settings_order`, `setting.*` (os 6 do registro, `grease`, `unregistered`) | RFC 9114, 9204, 9220, 9297 |

## O que não é coletado, e por quê

| Item | Motivo |
|---|---|
| `udp.checksum`, `udp.options_rfc9868` | O kernel confere o checksum e descarta a área depois dos dados antes do socket. Só captura de pacotes (`AF_PACKET`, eBPF) daria isso. |
| `ip4.identification`, `flag_reserved`, `flag_df`, `flag_mf`, `fragment_offset`, `header_checksum`, `total_length` e `ip6.payload_length` em HTTP/3 | Do datagrama, o socket UDP entrega TTL, TOS e o que tem mensagem de controle (abaixo). DF, identificação, fragmentação e comprimentos não saem por nenhuma interface de socket. |
| `ip4.ihl`, `ip4.options`, `ip4.option.*` e `ip6.flow_label` em HTTP/3 com o Traefix fora do Linux | Vêm de `IP_RECVOPTS` e `IPV6_FLOWINFO`, que só o Linux entrega a um socket UDP. No Linux saem como `present`/`absent`. As opções IPv4 chegam depois de o kernel tratá-las: um Record Route já traz o endereço do servidor. |
| `ip6.extension.*` em HTTP/3, fora Hop-by-Hop (0), Routing (43) e Destination Options (60) | Só esses três têm mensagem de controle (`IPV6_RECVHOPOPTS`, `IPV6_RECVRTHDR`, `IPV6_RECVDSTOPTS`, no Linux, macOS e FreeBSD). O kernel remonta os fragmentos antes do socket, e ESP, AH e os demais não chegam a ele. `ip6.extension_headers` `absent` em HTTP/3 quer dizer "nenhum desses três". |
| Tudo de `tcp.*` e o IP completo sem `fingerprint.tcp` | Vêm do SYN salvo pelo kernel (`TCP_SAVE_SYN`), só no Linux. |
| `quic.packet_number_length`, `first_packet_number`, `reserved_bits`, `initial_frames`, `token`, `transport_parameter.*` sem `fingerprint.quicInitial` (ou `export.rawBytes`) | Exigem ler e decifrar o Initial. |
| Conteúdo das extensões TLS raras (`use_srtp`, `certificate_authorities`, `cookie`, `tls_flags`…) | O manifesto dá presença e `len=`; os bytes estão no `X-Traefix-Client-Hello` com `headerDetail: raw`. |
| Pacotes depois do SYN (janela e flags de cada ACK, retransmissões por pacote) | O Traefix não captura pacotes; do resto da conexão só o `TCP_INFO`. |
| SYN de fragmento IPv6 que não é o primeiro, ou com ESP | Sem o cabeçalho TCP legível, a conexão fica sem a visão TCP. |

## Como ler um diff

- Uma opção TCP, uma extensão TLS ou um SETTINGS que troca de `absent` para `present`: pilha ou biblioteca
  diferente. É o sinal mais forte, e o mais difícil de um cliente falsificar sem trocar de biblioteca.
- `tcp.options_order`, `tcp.options_padding`, `tcp.window`, `tcp.option.003_window_scale`: sistema operacional.
- `tls.grease.*` ausente num cliente que diz ser Chrome, `http2.headers_priority` ausente, ordem de
  pseudo-cabeçalhos trocada: biblioteca HTTP imitando um navegador.
- `tcp.reserved_bit_*`, `ip4.flag_reserved`, `tcp.urgent_pointer nonzero`, `tcp.acknowledgment_number nonzero`
  num SYN, `tls.hello.trailing_bytes`, `quic.reserved_bits` diferente de 0: pacote montado à mão ou pilha fora
  do padrão.
- Só `not_collected` de um lado: as duas medições não usaram as mesmas opções do entrypoint; não é diferença
  do cliente.
