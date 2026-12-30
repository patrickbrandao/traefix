# 0042 — Add TLSCurve access log field

- **Status:** aplicada `0e1610601`
- **Tipo:** feature
- **Prioridade:** média
- **Upstream:** traefik/traefik#12714 — commits `5ef983fdc` (branch v3.7)
- **Aplica limpo:** não (arquivos em conflito: `pkg/middlewares/accesslog/logger_test.go`)
- **Conflito com Traefix:** não

Corresponde à task pendente `tasks/upstream-prs/12714-add-tlskeyexchange-access-log-field.md` (no upstream o campo acabou padronizado como `TLSCurve`).

## O que mudou no oficial
Adiciona o campo `TLSCurve` ao access log HTTP (`pkg/middlewares/accesslog/logdata.go`, `logger.go`, `logger_test.go`, `logs-and-accesslogs.md`), registrando `req.TLS.CurveID.String()` (ex.: `X25519MLKEM768`) quando `req.TLS.CurveID != 0`. Em TLS 1.3 a cipher suite não indica o grupo de troca de chaves, tornando este campo útil para monitorar adoção pós-quântica.

## Impacto no Traefix
- `pkg/middlewares/accesslog/` tem alterações locais (imports `#13442`, `#13993`, `#14302`, anonimização de IP `#13526`, sampleRate OTLP `#13918`).
- `logdata.go`, `logger.go` e docs aplicam limpo; apenas `logger_test.go` tem conflito textual.
- Complementa bem a telemetria de fingerprint TLS (JA3/JA4) do Traefix sem conflitar com os cabeçalhos/campos locais.

## Plano de implementação
1. `git cherry-pick -x 5ef983fdc` e resolver o conflito em `pkg/middlewares/accesslog/logger_test.go` preservando os testes locais.
2. Testes: `go test -race ./pkg/middlewares/accesslog/...` e `make lint`.
3. Marcar `tasks/upstream-prs/12714-add-tlskeyexchange-access-log-field.md` como absorvida.

## Critério de pronto
- Campo `TLSCurve` emitido nos access logs HTTPS quando `req.TLS.CurveID != 0`.
- `go test -race ./pkg/middlewares/accesslog/...` e `make lint` passam.
