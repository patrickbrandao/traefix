# 0028 — Support post-quantum curve preferences and warn when none is set

- **Status:** aplicada `4f10bf723`
- **Tipo:** feature
- **Prioridade:** média
- **Upstream:** traefik/traefik#14453 — commits `73ce71b4d` (branch v2.11); versão v3 no merge `a8b6f57c0`
- **Aplica limpo:** não (arquivos em conflito: `docs/content/https/tls.md`, `docs/content/migration/v2.md`, `docs/mkdocs.yml`, `pkg/tls/certificate.go`, `pkg/tls/tlsmanager_test.go`)
- **Conflito com Traefix:** não

## O que mudou no oficial
- Adiciona suporte em `curvePreferences` aos grupos híbridos/pós-quânticos `X25519MLKEM768`, `SecP256r1MLKEM768`, `SecP384r1MLKEM1024` e `MLKEM1024` (`pkg/tls/certificate.go`, `pkg/tls/tlsmanager.go`).
- Loga aviso quando uma TLS option define `curvePreferences` sem incluir nenhuma curva pós-quântica.
- Adiciona página de referência `docs/content/security/tls-algorithms.md` (e entrada em `docs/mkdocs.yml`).
- Complemento opcional: o PR `#14102` (`3ee26d0e8`, ignorado como docs/teste) adiciona testes mTLS com ML-DSA em `pkg/tls/tlsmanager_test.go` e 1 linha em `tls-algorithms.md`.

## Impacto no Traefix
- `pkg/tls/tlsmanager.go` e `tlsmanager_test.go` foram tocados localmente pelo import `#14213` (`2531051d8`, OCSP intermediate issuer).
- `docs/mkdocs.yml` tem entradas locais do Traefix (cache HTTP, WAF Coraza, fingerprint, malha, etc.).
- O Traefix captura fingerprint JA3/JA4 dos ClientHellos TLS no entrypoint — as novas curvas PQ são aceitas pelo `crypto/tls` padrão do Go 1.27 e compatíveis com o parser de fingerprint (verificar testes de fingerprint com `X25519MLKEM768` se necessário).
- Como `73ce71b4d` veio do `v2.11`, os arquivos de docs v3 corretos estão no merge `a8b6f57c0`.

## Plano de implementação
1. Extrair o diff da versão v3 a partir de `git diff a8b6f57c0^1 a8b6f57c0 -- pkg/tls/ docs/content/security/tls-algorithms.md docs/content/reference/routing-configuration/http/tls/tls-options.md docs/content/reference/routing-configuration/kubernetes/crd/tls/tlsoption.md docs/content/migrate/v3.md docs/mkdocs.yml`.
2. Aplicar em `pkg/tls/certificate.go`, `pkg/tls/tlsmanager.go` e `pkg/tls/tlsmanager_test.go` preservando o import `#14213`.
3. Atualizar `docs/mkdocs.yml` preservando todas as páginas exclusivas do Traefix.
4. Testes: `go test ./pkg/tls/... ./pkg/fingerprint/...` e `make lint`.

## Critério de pronto
- Curvas PQ (`X25519MLKEM768`, `SecP256r1MLKEM768`, `SecP384r1MLKEM1024`, `MLKEM1024`) aceitas em `curvePreferences`, com aviso quando ausentes.
- `go test ./pkg/tls/... ./pkg/fingerprint/...` e `make lint` passam.
