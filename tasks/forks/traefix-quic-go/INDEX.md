# traefix-quic-go

Fork de `github.com/quic-go/quic-go` (quic-go/quic-go). Agente: `.claude/agents/traefix-quic-go.md`.

| Data | Base anterior | Base nova | Tag | Tipo | Observação |
|---|---|---|---|---|---|
| 2026-11-18 | — | v0.65.0 | v0.65.0-traefix.1 | criação | SettingsFrame.Order no qlog do HTTP/3 |
| 2026-11-19 | v0.65.0 | v0.65.0 | v0.65.0-traefix.2 | feature | ConnectionState.FirstPacket: TTL e TOS do primeiro Initial (IP_RECVTTL, IPV6_RECVHOPLIMIT) |
| 2026-12-02 | v0.65.0 | v0.65.0 | v0.65.0-traefix.3 | feature | IPHeaderInfo: flow label (IPV6_FLOWINFO), cabeçalhos de extensão IPv6 (IPV6_RECVHOPOPTS, IPV6_RECVDSTOPTS, IPV6_RECVRTHDR) e opções IPv4 (IP_RECVOPTS) do primeiro Initial |
| 2026-12-30 | v0.65.0 | v0.66.0 | v0.66.0-traefix.1 | rebase | Rebase sobre quic-go v0.66.0 adaptando os ganchos de fingerprint IP/UDP ao refactor `internal/udp` (Import traefik/traefik#14373) |
