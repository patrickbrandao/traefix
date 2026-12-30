# 0030 — Consider endpoints with a nil ready condition as ready

- **Status:** aplicada `00960a602`
- **Tipo:** bugfix
- **Prioridade:** baixa (a correção funcional já está aplicada no Traefix desde `2496445f2`; falta apenas alinhar fixtures/testes com a versão final do oficial)
- **Upstream:** traefik/traefik#14223 — commits `26fde365e` (branch v3.8)
- **Aplica limpo:** sim
- **Conflito com Traefix:** não

Corresponde à task `tasks/upstream-prs/14223-fix-nil-endpointslice-ready-condition.md` (status: "importado com ajustes", commit `2496445f2`).

## O que mudou no oficial
Trata `endpoint.Conditions.Ready == nil` como pronto (`!ptr.Deref(endpoint.Conditions.Ready, true)`) em `pkg/provider/kubernetes/crd/kubernetes_tcp.go`, `kubernetes_udp.go` e `pkg/provider/kubernetes/gateway/kubernetes.go`, adicionando fixtures YAML dedicadas (`with_nil_endpointslice_ready.yml`) e casos de teste em `crd/kubernetes_test.go` e `gateway/kubernetes_test.go`.

## Impacto no Traefix
- **A correção funcional já está no Traefix e é idêntica à do oficial** nos 3 pontos (`kubernetes_tcp.go:356`, `kubernetes_udp.go:221`, `gateway/kubernetes.go:1882`).
- O cherry-pick aplica limpo, adicionando apenas as fixtures YAML oficiais e casos de teste complementares, mantendo `TestEndpointSliceReadyCondition` já presente localmente.

## Plano de implementação
1. `git cherry-pick -x 26fde365e` (conferindo que não duplica nem quebra `TestEndpointSliceReadyCondition`).
2. Testes: `go test ./pkg/provider/kubernetes/crd/... ./pkg/provider/kubernetes/gateway/...` e `make lint`.
3. Marcar `tasks/upstream-prs/14223-fix-nil-endpointslice-ready-condition.md` como absorvida.

## Critério de pronto
- Fixtures e testes alinhados com `upstream/master`.
- `go test ./pkg/provider/kubernetes/crd/... ./pkg/provider/kubernetes/gateway/...` passa.
