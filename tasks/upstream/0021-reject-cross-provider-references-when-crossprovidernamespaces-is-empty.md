# 0021 — Reject cross-provider references when crossProviderNamespaces is empty

- **Status:** aplicada `0f3fb2f90`
- **Tipo:** segurança
- **Prioridade:** alta
- **Upstream:** traefik/traefik#14384, traefik/traefik#14399 — commits `e1c7efe58` (branch v2.11), `40e6ef8a4` (branch v3.7, docs); versão v3 resolvida no merge `a8b6f57c0` / `e6ee1537e`
- **Aplica limpo:** não (arquivos em conflito: `pkg/provider/kubernetes/crd/kubernetes.go`, `pkg/provider/kubernetes/crd/kubernetes_http.go`, `pkg/provider/kubernetes/gateway/kubernetes.go`, `pkg/provider/kubernetes/gateway/kubernetes_test.go`, `pkg/provider/kubernetes/ingress/kubernetes.go`, `pkg/provider/kubernetes/ingress/kubernetes_test.go`)
- **Conflito com Traefix:** não

## O que mudou no oficial
- `#14384`: altera `CrossProviderNamespaces` para `*[]string` nos providers Kubernetes CRD, Ingress e Gateway API. Antes, `crossProviderNamespaces: []` (documentado como "rejeitar todas as referências cross-provider") era decodificado pelos loaders como slice `nil`, que os providers tratavam como "permitir todos os namespaces" — falha de isolamento/segurança onde deny-all virava allow-all. Também acrescenta cobertura em `pkg/cli/loader_test.go`.
- `#14399`: corrige o valor padrão documentado de `crossProviderNamespaces` em `kubernetes-{crd,gateway,ingress}.md`.
- **Atenção:** o commit `e1c7efe58` veio do branch `v2.11` e contém imports `github.com/traefik/traefik/v2/...` — **não** fazer cherry-pick direto de `e1c7efe58` sem substituir os imports ou extrair o diff da versão v3 (`git diff a8b6f57c0^1 a8b6f57c0 -- pkg/cli/loader_test.go pkg/provider/kubernetes/`).

## Impacto no Traefix
- Os arquivos dos providers Kubernetes têm alterações locais da task `0010` (`8618f77ba`) e de imports anteriores, causando conflitos textuais.
- Nenhuma alteração local contradiz esta correção de segurança; o módulo Go do Traefix é `v3`.

## Plano de implementação
1. **Não** fazer cherry-pick direto de `e1c7efe58` (imports `traefik/v2`). Extrair a mudança v3 de `git show a8b6f57c0 -- pkg/cli/loader_test.go pkg/provider/kubernetes/` (ou `git diff a8b6f57c0^1 a8b6f57c0 -- ...`) e aplicar nos providers `crd`, `ingress` e `gateway` e em `pkg/cli/loader_test.go`.
2. Aplicar também a correção de documentação de `40e6ef8a4` (`#14399`).
3. Conferir que nenhum import `github.com/traefik/traefik/v2` foi introduzido.
4. Testes: `go test ./pkg/cli/... ./pkg/provider/kubernetes/crd/... ./pkg/provider/kubernetes/ingress/... ./pkg/provider/kubernetes/gateway/...` e `make lint`.

## Critério de pronto
- `crossProviderNamespaces: []` rejeita todas as referências cross-provider em CRD, Ingress e Gateway API; unset (`nil`) mantém o comportamento padrão documentado.
- Zero imports `traefik/v2`; todos os testes dos loaders e providers Kubernetes passam.
