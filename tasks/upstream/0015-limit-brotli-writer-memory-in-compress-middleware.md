# 0015 — Limit Brotli writer memory in the Compress middleware

- **Status:** aplicada `2b006c636`
- **Tipo:** segurança
- **Prioridade:** alta
- **Upstream:** traefik/traefik#14324 — commits `b339c1a8d` (branch v3.7)
- **Aplica limpo:** não (arquivos em conflito: `pkg/middlewares/compress/compress.go`, `pkg/middlewares/compress/compress_test.go`)
- **Conflito com Traefix:** não

## O que mudou no oficial
Em `pkg/middlewares/compress/compress.go`, `newBrotliWriter` deixa de usar `brotli.NewWriter(rw)` (padrão quality 6, janela de 4 MiB, que consome >12 MiB por writer em andamento e cresce até ~40 MiB para respostas de 8 MiB) e passa a usar `brotli.NewWriterOptions(rw, brotli.WriterOptions{Quality: 5, LGWin: 18})`, limitando o consumo a <4 MiB por resposta simultânea com impacto <10% no tamanho comprimido. Mitiga risco de exaustão de memória (OOM/DoS) sob tráfego concorrente com Brotli.

## Impacto no Traefix
- `pkg/middlewares/compress/compress.go` e `compress_test.go` foram alterados localmente pelos imports `#13206` (`fbaf62602`, `ExcludeRequestContentType`) e `#12066`.
- A mudança do upstream é localizada em `newBrotliHandler` (apenas 1 linha de código + comentário) e não conflita com `ExcludeRequestContentType` nem com o cache HTTP em RAM do Traefix (na verdade reduz pressão de RAM no conjunto).

## Plano de implementação
1. `git cherry-pick -x b339c1a8d` e resolver o conflito trivial em `pkg/middlewares/compress/compress.go` e `compress_test.go` preservando `ExcludeRequestContentType` e testes locais.
2. Conferir que `brotli.NewWriterOptions(rw, brotli.WriterOptions{Quality: 5, LGWin: 18})` é usado em `newBrotliHandler`.
3. Testes: `go test -race ./pkg/middlewares/compress/...` e `make lint`.

## Critério de pronto
- Writers Brotli limitados com `Quality: 5, LGWin: 18`; opção local `ExcludeRequestContentType` preservada.
- `go test -race ./pkg/middlewares/compress/...` passa sem erros.
