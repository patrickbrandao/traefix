# 0020 — Fallback to ClusterIP when published service has no ExternalIPs

- **Status:** descartada (preserva decisão local `84d89bb65`)
- **Tipo:** bugfix
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#13357 — commits `9f9e5dee1` (branch v3.8)
- **Aplica limpo:** não (arquivos em conflito: `pkg/provider/kubernetes/ingress/kubernetes.go`)
- **Conflito com Traefix:** sim

## O que mudou no oficial
No provider `kubernetes/ingress`, quando `publishedService` aponta para um Service do tipo `ClusterIP` sem `ExternalIPs`, passa a fazer fallback automático para publicar o `ClusterIP` no status (`loadBalancer.ingress`) do Ingress.

## Impacto no Traefix
- **Conflito direto com decisão local registrada do Traefix:** o Traefix já havia importado o PR `#13357` e **reverteu explicitamente** no commit `84d89bb65` ("Revert import of traefik/traefik#13357: publish ClusterIPs in Ingress status", documentado em `tasks/upstream-prs/13357-kubernetes-ingress-fall-back-to-clusterip-when-published-ser.md`).
- Motivo da decisão local: antes, um `publishedService` do tipo ClusterIP sem `externalIPs` deixava o status do Ingress vazio. Publicar ClusterIPs (endereços privados, ex. `10.x`) por padrão no status faz ferramentas como `external-dns` criarem registros DNS públicos apontando para IPs internos, vazando endereçamento privado e quebrando quem conta com o status vazio.
- Pela regra de ouro do Traefix, a decisão local tem prioridade sobre o upstream: **não aplicar** o fallback incondicional. Só adotar se for protegido por uma opção explícita desligada por padrão (ex.: `ingressEndpoint.publishClusterIPs`, com suporte dual-stack via `clusterIPs`), ou marcar a task como `descartada`.

## Plano de implementação
1. **Não** fazer `git cherry-pick 9f9e5dee1`.
2. Decidir com o mantenedor entre:
   - **Opção A (recomendada, preserva comportamento seguro do Traefix):** descartar o fallback automático do upstream e marcar esta task como `descartada` (mantendo o revert `84d89bb65`).
   - **Opção B (adaptação opt-in):** adicionar flag explícita `ingressEndpoint.publishClusterIPs` (padrão `false`) no provider `kubernetes/ingress`, habilitando o fallback para `ClusterIP`/`ClusterIPs` apenas quando explicitamente ativado, com testes para ambos os modos.
3. Testes (se Opção B): `go test ./pkg/provider/kubernetes/ingress/...` e `make lint`.

## Critério de pronto
- Comportamento padrão do Traefix preservado (ClusterIP privado **nunca** é publicado automaticamente no status do Ingress sem opt-in explícito).
- Decisão registrada (task marcada como `descartada` ou implementada como opt-in com testes).
