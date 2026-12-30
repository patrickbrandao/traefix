# Tasks de sincronização com o upstream (traefik/traefik)

Geradas pelo agente `upstream-tracker` (`.claude/agents/upstream-tracker.md`).
Ponto de partida: tag `fork-point` (upstream `master` em 36b2bd1, base v3.8.0-rc.3).

| Nº | Título | Tipo | Prioridade | Status | PR upstream |
|----|--------|------|------------|--------|-------------|
| [0001](0001-keep-ocsp-staple-cache-janitor-alive.md) | Keep the OCSP staple cache janitor alive | bugfix | média | aplicada `35c665896` | [#14257](https://github.com/traefik/traefik/pull/14257) |
| [0002](0002-apply-upstream-vhost-after-auth-middleware.md) | Apply the upstream vhost after the auth middleware | bugfix | baixa | aplicada `6fbc69724` | [#13787](https://github.com/traefik/traefik/pull/13787) |
| [0003](0003-split-yaml-test-fixtures-on-crlf.md) | Split YAML test fixtures on CRLF document separators | bugfix | baixa | aplicada `2b558060d` | [#13866](https://github.com/traefik/traefik/pull/13866) |
| [0004](0004-detect-tls-options-conflicts-trailing-dot.md) | Detect TLS options conflicts on hosts with a trailing dot | bugfix | média | aplicada `e3f72b006` | [#14192](https://github.com/traefik/traefik/pull/14192) |
| [0005](0005-document-accesslog-entrypointname-traceid-spanid.md) | Document entryPointName, trace_id and span_id JSON access log fields | bugfix | baixa | aplicada `ceb036373` | [#14302](https://github.com/traefik/traefik/pull/14302) |
| [0006](0006-remove-duplicate-consul-catalog-address-check.md) | Remove duplicate Consul Catalog address check | refactor | baixa | aplicada `1770b4b70` | [#14298](https://github.com/traefik/traefik/pull/14298) |
| [0007](0007-redact-static-plugin-provider-and-provider-fields.md) | Redact the static plugin provider configuration + Redact static provider fields | segurança | média | aplicada `7cb758e39` | [#14304](https://github.com/traefik/traefik/pull/14304), [#14305](https://github.com/traefik/traefik/pull/14305) |
| [0008](0008-bump-otel-sdk-log-v1-47-0.md) | Bump go.opentelemetry.io/otel/sdk/log to v1.47.0 | deps | baixa | aplicada `956481d4f` | [#14315](https://github.com/traefik/traefik/pull/14315) |
| [0009](0009-log-gateway-api-informer-list-and-watch-errors.md) | Log Gateway API informer list and watch errors | bugfix | média | aplicada `06fd84adf` | [#14313](https://github.com/traefik/traefik/pull/14313) |
| [0010](0010-expose-configuration-building-kubernetes-providers.md) | Expose the configuration building of the Kubernetes providers | refactor | média | aplicada `8618f77ba` | [#14286](https://github.com/traefik/traefik/pull/14286) |
| [0011](0011-support-location-modifier-ingress-nginx-server-snippet.md) | Support the ^~ location modifier in ingress-nginx server-snippet | bugfix | baixa | aplicada `f738ad60e` | [#13904](https://github.com/traefik/traefik/pull/13904) |
| [0012](0012-support-gateway-api-listener-filters.md) | Support Gateway API listener filters | feature | baixa | aplicada `48bb2caec` | [#14320](https://github.com/traefik/traefik/pull/14320) |
| [0013](0013-update-yaegi-v2-filemapping-mounts.md) | Update Yaegi v2 and add fileMapping and mounts settings | feature | média | aplicada `97e317578` | [#14303](https://github.com/traefik/traefik/pull/14303) |
| [0014](0014-track-kubernetes-origin-of-dynamic-configuration-objects.md) | Track the Kubernetes origin of dynamic configuration objects | feature | baixa | aplicada `76d13e1dc` | [#14278](https://github.com/traefik/traefik/pull/14278) |
| [0015](0015-limit-brotli-writer-memory-in-compress-middleware.md) | Limit Brotli writer memory in the Compress middleware | segurança | alta | aplicada `2b006c636` | [#14324](https://github.com/traefik/traefik/pull/14324) |
| [0016](0016-bump-quic-go-to-v0-66-0.md) | Bump github.com/quic-go/quic-go to v0.66.0 *(fork)* | deps | média | aplicada `446c67848` | [#14373](https://github.com/traefik/traefik/pull/14373) |
| [0017](0017-fix-open-connections-gauge-with-statsd-and-influxdb2.md) | Fix open connections gauge with StatsD and InfluxDB2 | bugfix | baixa | aplicada `914b28013` | [#14374](https://github.com/traefik/traefik/pull/14374) |
| [0018](0018-add-open-connections-metrics-for-tcp-routers.md) | Add open connections metrics for TCP routers | feature | média | aplicada `af2853344` | [#12685](https://github.com/traefik/traefik/pull/12685) |
| [0019](0019-do-not-block-fastproxy-requests-waiting-for-response-headers.md) | Do not block FastProxy requests waiting for the response headers | bugfix | média | aplicada `8219fc5b6` | [#14308](https://github.com/traefik/traefik/pull/14308) |
| [0020](0020-fallback-to-clusterip-when-published-service-has-no-externalips.md) | Fallback to ClusterIP when published service has no ExternalIPs *(conflito)* | bugfix | baixa | descartada (preserva `84d89bb65`) | [#13357](https://github.com/traefik/traefik/pull/13357) |
| [0021](0021-reject-cross-provider-references-when-crossprovidernamespaces-is-empty.md) | Reject cross-provider references when crossProviderNamespaces is empty | segurança | alta | aplicada `0f3fb2f90` | [#14384](https://github.com/traefik/traefik/pull/14384), [#14399](https://github.com/traefik/traefik/pull/14399) |
| [0022](0022-add-connections-bytes-and-duration-metrics-for-tcp-routers.md) | Add connections, bytes and duration metrics for TCP routers | feature | média | aplicada `8f1881351` | [#14379](https://github.com/traefik/traefik/pull/14379) |
| [0023](0023-fix-tls-options-shared-across-routers-on-same-entry-point.md) | Fix TLS options shared across routers on the same entry point | segurança | alta | aplicada `a0ffbc582` | [#14421](https://github.com/traefik/traefik/pull/14421) |
| [0024](0024-warn-on-unlimited-body-buffering-in-mirroring-failover-and-forwardauth.md) | Warn on unlimited body buffering in mirroring, failover and forwardAuth | segurança | média | aplicada `b622a8647` | [#14416](https://github.com/traefik/traefik/pull/14416), [#14415](https://github.com/traefik/traefik/pull/14415) |
| [0025](0025-do-not-ignore-unreadable-ca-files.md) | Do not ignore unreadable CA files | segurança | alta | aplicada `4f10bf723` | [#14430](https://github.com/traefik/traefik/pull/14430) |
| [0026](0026-bump-etcd-modules-to-v3-7-4.md) | Bump go.etcd.io/etcd modules to v3.7.4 | deps | baixa | aplicada `7df990e4f` | [#14429](https://github.com/traefik/traefik/pull/14429) |
| [0027](0027-resolve-wasm-plugin-mounts-with-os-root.md) | Resolve WASM plugin mounts with os.Root | segurança | alta | aplicada `0b93255b9` | [#14435](https://github.com/traefik/traefik/pull/14435) |
| [0028](0028-support-post-quantum-curve-preferences-and-warn-when-none-is-set.md) | Support post-quantum curve preferences and warn when none is set | feature | média | aplicada `4f10bf723` | [#14453](https://github.com/traefik/traefik/pull/14453) |
| [0029](0029-fix-panic-when-serving-nil-default-tls-certificate.md) | Fix panic when serving a nil default TLS certificate | bugfix | alta | aplicada `905df8ef8` | [#14407](https://github.com/traefik/traefik/pull/14407) |
| [0030](0030-consider-endpoints-with-nil-ready-condition-as-ready.md) | Consider endpoints with a nil ready condition as ready | bugfix | baixa | aplicada `00960a602` | [#14223](https://github.com/traefik/traefik/pull/14223) |
| [0031](0031-update-to-alpine-3-25.md) | Update to Alpine 3.25 | deps | baixa | aplicada `edfdaa575` | [#14452](https://github.com/traefik/traefik/pull/14452) |
| [0032](0032-use-by-unit-for-opentelemetry-bytes-metrics.md) | Use By unit for OpenTelemetry bytes metrics | bugfix | baixa | aplicada `f037c8ed1` | [#14464](https://github.com/traefik/traefik/pull/14464) |
| [0033](0033-bump-go-toolchain-to-go1-27-5-and-yaegi-v2-to-v2-0-2.md) | Bump Go toolchain to go1.27.5 and yaegi/v2 to v2.0.2 | deps | média | aplicada `05682ec8a` | [#14371](https://github.com/traefik/traefik/pull/14371), [#14495](https://github.com/traefik/traefik/pull/14495), [#14496](https://github.com/traefik/traefik/pull/14496) |
| [0034](0034-add-tls-options-to-servers-transport.md) | Add TLS options to servers transport | feature | média | aplicada `bae59518b` | [#14468](https://github.com/traefik/traefik/pull/14468) |
| [0035](0035-add-tls-options-to-tcp-servers-transport.md) | Add TLS options to TCP servers transport | feature | média | aplicada `bed473daa` | [#14504](https://github.com/traefik/traefik/pull/14504) |
| [0036](0036-bump-wazero-to-v1-12-0.md) | Bump github.com/tetratelabs/wazero to v1.12.0 | bugfix | média | aplicada `8b22130c6` | [#14502](https://github.com/traefik/traefik/pull/14502) |
| [0037](0037-bump-lego-v5-to-v5-10-3-and-x-net-to-v0-65-0.md) | Bump github.com/go-acme/lego/v5 to v5.10.3 (e golang.org/x/net v0.65.0) *(fork)* | deps | média | aplicada `bc1a8993c` | [#14343](https://github.com/traefik/traefik/pull/14343), [#14413](https://github.com/traefik/traefik/pull/14413), [#14467](https://github.com/traefik/traefik/pull/14467), [#14510](https://github.com/traefik/traefik/pull/14510), [#14519](https://github.com/traefik/traefik/pull/14519), [#14537](https://github.com/traefik/traefik/pull/14537), [#14549](https://github.com/traefik/traefik/pull/14549) |
| [0038](0038-support-tls-options-on-backendtlspolicy.md) | Support TLS options on BackendTLSPolicy | feature | baixa | aplicada `57dc38310` | [#14532](https://github.com/traefik/traefik/pull/14532) |
| [0039](0039-bump-webui-dependencies.md) | Bump webui dependencies | deps | baixa | aplicada `11f6db382` | [#14518](https://github.com/traefik/traefik/pull/14518) |
| [0040](0040-support-tls-options-on-gateway-listeners.md) | Support TLS options on Gateway listeners | feature | baixa | aplicada `c5916922a` | [#14539](https://github.com/traefik/traefik/pull/14539) |
| [0041](0041-support-mldsa-certificate-key-types-in-acme-resolvers.md) | Support ML-DSA certificate key types in ACME resolvers | feature | baixa | aplicada `9720c1f4f` | `01c9b155c` (master) |
| [0042](0042-add-tlscurve-access-log-field.md) | Add TLSCurve access log field | feature | média | aplicada `0e1610601` | [#12714](https://github.com/traefik/traefik/pull/12714) |
| [0043](0043-change-log-level-from-error-to-debug-for-rejected-ips-in-tcp-ipallowlist.md) | Change log level from ERROR to DEBUG for rejected IPs in TCP IPAllowList | bugfix | baixa | aplicada `9516270e7` | [#13586](https://github.com/traefik/traefik/pull/13586) |
| [0044](0044-add-tcp-access-logging.md) | Add TCP access logging | feature | média | aplicada `210e8ef5b` | [#11998](https://github.com/traefik/traefik/pull/11998) |
| [0045](0045-use-s-unit-for-opentelemetry-last-config-reload-success-gauge.md) | Use s unit for the OpenTelemetry last config reload success gauge | bugfix | baixa | aplicada `f037c8ed1` | [#14545](https://github.com/traefik/traefik/pull/14545) |
| [0046](0046-bump-docker-cli-to-v29-10-2.md) | Bump github.com/docker/cli to v29.10.2 | deps | baixa | aplicada `de3cd6ded` | [#14514](https://github.com/traefik/traefik/pull/14514) |
| [0047](0047-bump-dependencies-flagged-by-vulnerability-scanners.md) | Bump dependencies flagged by vulnerability scanners (aws-sdk-go-v2, k8s.io v0.37.4, moby, oapi-codegen) | segurança | alta | aplicada `0d01f3cbf` | [#14559](https://github.com/traefik/traefik/pull/14559), [#14565](https://github.com/traefik/traefik/pull/14565), [#13927](https://github.com/traefik/traefik/pull/13927) |
| [0048](0048-avoid-per-token-allocations-when-parsing-accept-encoding.md) | Avoid per-token allocations when parsing Accept-Encoding | refactor | baixa | aplicada `321940805` | [#14414](https://github.com/traefik/traefik/pull/14414) |
| [0049](0049-derive-ingress-nginx-auth-identity-headers-from-request.md) | Derive the ingress-nginx auth identity headers from the request | segurança | média | aplicada `61de0ca13` | [#14367](https://github.com/traefik/traefik/pull/14367) |
| [0050](0050-apply-entrypoint-readtimeout-to-tls-handshake-of-tcp-routers.md) | Apply the entryPoint readTimeout to the TLS handshake of TCP routers | segurança | alta | aplicada `2167e868b` | [#14431](https://github.com/traefik/traefik/pull/14431) |
| [0051](0051-do-not-share-entrypoint-middlewares-across-routers.md) | Do not share entryPoint middlewares across routers | bugfix | alta | aplicada `a0ffbc582` | [#14481](https://github.com/traefik/traefik/pull/14481) |
| [0052](0052-redact-opentelemetry-exporter-headers.md) | Redact OpenTelemetry exporter headers | segurança | alta | aplicada `1f8758548` | [#14564](https://github.com/traefik/traefik/pull/14564) |
| [0053](0053-fix-limit-allowlist-rule-with-more-than-one-value.md) | Fix limit-allowlist rule with more than one value | bugfix | baixa | aplicada `0c646a7cd` | [#14489](https://github.com/traefik/traefik/pull/14489) |
| [0054](0054-fix-misleading-pathprefix-error-in-pathregexp.md) | Fix misleading PathPrefix error in PathRegexp | bugfix | baixa | aplicada `b83260119` | [#14598](https://github.com/traefik/traefik/pull/14598) |

Ordem de aplicação (lote 0001–0013, já aplicadas): a numeração segue a ordem do upstream. A 0010 depende da 0009, e a 0012 depende da 0009 e da 0010.
Na 0007, não faça cherry-pick dos commits do branch v2.11: eles trazem imports `traefik/v2` (veja a task).

Aplicadas em 2026-11-23, uma por commit, na ordem acima. O commit de documentação `4ded58e2f` (#14317, multi-tenancy e Traefik Operator) entrou também, sem task. A 0007 não é cherry-pick (adota `redactor.go` e `redactor_config_test.go` do oficial e acrescenta o teste dos segredos do `cluster`); a 0009 leva o ajuste de `WatchAll` nos testes importados; 0002, 0010 e 0011 carregam no próprio commit a resolução de conflito descrita na task.

---

### Lote 0014–0054 (sincronização `6f79f8c03..b66bd2d99`, até v3.8.3 + master em 2026-12-22)

- **Segurança prioritária (aplicar primeiro):** `0015`, `0021`, `0023`, `0025`, `0027`, `0047`, `0050`, `0052` (e bugfixes de alta prioridade `0029`, `0051`; segurança média `0024`, `0049`).
- **Dependências com fork (passam pelos agentes de fork):**
  - `0016` (`quic-go` `v0.65.0` → `v0.66.0`) → `.claude/agents/traefix-quic-go.md`.
  - `0037` (`lego/v5` `v5.10.3` + `golang.org/x/net` `v0.62.0` → `v0.65.0`) → `.claude/agents/traefix-net.md`.
- **Conflito com decisão local do Traefix:** `0020` (#13357 — fallback para ClusterIP no status do Ingress foi explicitamente revertido em `84d89bb65`; descartar ou adaptar como opt-in).
- **Dependências entre tasks:**
  - `0018` depende de `0017`; `0022` depende de `0017` e `0018`.
  - `0035` e `0038` dependem de `0034`; `0040` convém aplicar após `0038`.
  - `0041` (ML-DSA ACME) depende de `0037` (`lego/v5 >= v5.10`).
  - `0045` convém aplicar após `0032`; `0051` convém aplicar após `0023`; `0044` convém coordenar com `0018`, `0022` e `0050`.
- **Cuidado com commits do branch `v2.11`:** nas tasks `0021`, `0025`, `0028`, `0034` e `0050`, **não** fazer cherry-pick direto dos commits de `v2.11` (trazem imports `traefik/v2` ou caminhos v2) — usar os diffs dos merges v3 indicados em cada task.
