# 0014 — Track the Kubernetes origin of dynamic configuration objects

- **Status:** aplicada `76d13e1dc`
- **Tipo:** feature
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#14278 — commits `fa947e6bb` (branch v3.8)
- **Aplica limpo:** não (arquivos em conflito: `pkg/config/dynamic/http_config.go`, `pkg/config/dynamic/tcp_config.go`, `pkg/config/dynamic/udp_config.go`, `pkg/config/dynamic/zz_generated.deepcopy.go`, `pkg/provider/kubernetes/crd/kubernetes.go`, `pkg/provider/kubernetes/crd/kubernetes_http.go`, `pkg/provider/kubernetes/crd/kubernetes_tcp.go`, `pkg/provider/kubernetes/crd/kubernetes_udp.go`, `pkg/provider/kubernetes/gateway/kubernetes.go`, `pkg/provider/kubernetes/ingress/kubernetes.go`)
- **Conflito com Traefix:** não (conflitos são textuais pela densidade de alterações locais nos arquivos de config dinâmica e providers k8s)

Corresponde à task pendente `tasks/upstream-prs/14278-track-the-kubernetes-origin-of-dynamic-configuration-objects.md`.

## O que mudou no oficial
Adiciona metadados de origem Kubernetes (namespace, nome, kind/resource) aos objetos de configuração dinâmica gerados pelos providers `kubernetes/crd`, `kubernetes/ingress`, `kubernetes/ingress-nginx` e `kubernetes/gateway`, atualizando `pkg/config/dynamic/{http,tcp,udp}_config.go`, `zz_generated.deepcopy.go`, fixtures e testes de integração `integration/testdata/rawdata-*.json` (55 arquivos no total).

## Impacto no Traefix
- 37 dos 55 arquivos tocados possuem alterações locais no Traefix:
  - `pkg/config/dynamic/{http,tcp,udp}_config.go` e `middlewares.go` contêm os campos exclusivos do Traefix (anúncio de routers na malha `cluster.mesh`, WAF Coraza, cache HTTP, `forwardAuth.failOpen`/`requestHeaders`, `ipStrategy.ipv4Subnet`).
  - Os providers Kubernetes têm imports locais (`#12048`, `#12290`, `#14183`, `#14024`, etc.) e a refatoração da task `0010` (`8618f77ba`).
- Não há conflito conceitual com nenhuma decisão local do Traefix, mas a aplicação exige cuidado para não perder campos da malha ou de middlewares locais ao regenerar `zz_generated.deepcopy.go` e fixtures.

## Plano de implementação
1. Aplicar manualmente ou via `git cherry-pick -x fa947e6bb` resolvendo os conflitos em `pkg/config/dynamic/` e `pkg/provider/kubernetes/*` preservando todos os campos locais do Traefix (malha, Coraza, cache HTTP, forwardAuth, etc.).
2. Regenerar `zz_generated.deepcopy.go` com `make generate` em vez de editar manualmente.
3. Atualizar `integration/testdata/rawdata-*.json` preservando os campos extras do Traefix (ex.: timeout do ForwardAuth).
4. Testes: `go test ./pkg/config/dynamic/... ./pkg/provider/kubernetes/...` e `make lint`.
5. Marcar `tasks/upstream-prs/14278-track-the-kubernetes-origin-of-dynamic-configuration-objects.md` como absorvida.

## Critério de pronto
- Objetos dinâmicos gerados pelos providers Kubernetes carregam sua origem sem regressão nos campos da malha e middlewares do Traefix.
- `make generate` não deixa diff pendente; `go test ./pkg/provider/kubernetes/... ./pkg/config/dynamic/...` e `make lint` passam.
