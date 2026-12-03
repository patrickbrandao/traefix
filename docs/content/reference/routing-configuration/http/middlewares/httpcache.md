---
title: "Traefik HTTPCache Documentation"
description: "Store the responses that the backend allows a shared cache to store, and serve them again without calling the backend, with the Traefix httpCache middleware."
---

The `httpCache` middleware stores the responses that the backend allows a shared cache to store ([RFC 9111](https://www.rfc-editor.org/rfc/rfc9111)) and serves them again without calling the backend. The middleware keeps the responses in a [cache store](../../../install-configuration/cache.md), which is declared in the install configuration. The middleware is specific to Traefix, the fork of Traefik Proxy, and takes the options of the Traefik Hub `httpCache` middleware where they apply.

## Configuration Examples

```yaml tab="Structured (YAML)"
# Stores the product responses for up to 10 minutes,
# and for 30 seconds when the backend sends no Cache-Control.
http:
  middlewares:
    api-cache:
      httpCache:
        maxTtl: 10m
        defaultTtl: 30s
        excludedResponseCodes:
          - "500-599"
        key:
          sortQuery: true
          ignoredQueryParams:
            - utm_source

  routers:
    products:
      rule: Host(`api.example.com`) && PathPrefix(`/v1/products`)
      middlewares:
        - api-cache
      service: api
```

```toml tab="Structured (TOML)"
# Stores the product responses for up to 10 minutes,
# and for 30 seconds when the backend sends no Cache-Control.
[http.middlewares.api-cache.httpCache]
  maxTtl = "10m"
  defaultTtl = "30s"
  excludedResponseCodes = ["500-599"]
  [http.middlewares.api-cache.httpCache.key]
    sortQuery = true
    ignoredQueryParams = ["utm_source"]

[http.routers.products]
  rule = "Host(`api.example.com`) && PathPrefix(`/v1/products`)"
  middlewares = ["api-cache"]
  service = "api"
```

```yaml tab="Labels"
# Stores the product responses for up to 10 minutes,
# and for 30 seconds when the backend sends no Cache-Control.
labels:
  - "traefik.http.middlewares.api-cache.httpcache.maxttl=10m"
  - "traefik.http.middlewares.api-cache.httpcache.defaultttl=30s"
  - "traefik.http.middlewares.api-cache.httpcache.excludedresponsecodes=500-599"
  - "traefik.http.middlewares.api-cache.httpcache.key.sortquery=true"
  - "traefik.http.middlewares.api-cache.httpcache.key.ignoredqueryparams=utm_source"
  - "traefik.http.routers.products.rule=Host(`api.example.com`) && PathPrefix(`/v1/products`)"
  - "traefik.http.routers.products.middlewares=api-cache"
```

The Kubernetes `Middleware` resource doesn't support this middleware yet.

To cache one group of endpoints, create a router for the group with `PathPrefix`, attach the middleware to it, and keep a router without the middleware for the other endpoints. Put `httpCache` before `compress` in the `middlewares` list of the router: the cache then stores the compressed responses, one per `Accept-Encoding`, and a stored response is not compressed again. When multiple routers share the same `httpCache` middleware instance, place `httpCache` before path-rewriting middlewares such as `StripPrefix` or `ReplacePath` so the original request path distinguishes their cached entries.

## Configuration Options

| Field | Description | Default | Required |
|:------|:------------|:--------|:---------|
| <a id="opt-store" href="#opt-store" title="#opt-store">`store`</a> | Name of the [cache store](../../../install-configuration/cache.md). An unknown name fails the middleware at load. Without a declared store named `default`, the `default` store keeps the responses in memory, with the default limits. | `default` | No |
| <a id="opt-maxTtl" href="#opt-maxTtl" title="#opt-maxTtl">`maxTtl`</a> | Longest freshness lifetime of a stored response, for example `10m`. A longer lifetime from the backend is cut to `maxTtl`, and a shorter one is kept. | `5m` | No |
| <a id="opt-defaultTtl" href="#opt-defaultTtl" title="#opt-defaultTtl">`defaultTtl`</a> | Freshness lifetime of a response without `Cache-Control: s-maxage` or `max-age` and without `Expires`, for example `30s`. It applies to the status codes `200`, `203`, `204`, `300`, `301`, `308`, `404`, `405`, `410`, `414` and `501`. When unset, these responses aren't stored. | `0` | No |
| <a id="opt-excludedResponseCodes" href="#opt-excludedResponseCodes" title="#opt-excludedResponseCodes">`excludedResponseCodes`</a> | Status codes, or ranges such as `500-599`, never stored. | | No |
| <a id="opt-methods" href="#opt-methods" title="#opt-methods">`methods`</a> | Methods whose responses are served from the cache: `GET`, `HEAD`, or both. A `HEAD` request is answered from the stored `GET` response. Any other method fails the middleware at load. The requests with the other methods reach the backend unchanged. | `GET`, `HEAD` | No |
| <a id="opt-key-sortQuery" href="#opt-key-sortQuery" title="#opt-key-sortQuery">`key.sortQuery`</a> | Makes `?a=1&b=2` and `?b=2&a=1` share a stored response. | `false` | No |
| <a id="opt-key-ignoredQueryParams" href="#opt-key-ignoredQueryParams" title="#opt-key-ignoredQueryParams">`key.ignoredQueryParams`</a> | Query parameters left out of the key, for example `utm_source` or `fbclid`. Set them only for parameters that don't change the response. | | No |
| <a id="opt-key-headers" href="#opt-key-headers" title="#opt-key-headers">`key.headers`</a> | Request headers whose values are part of the key, for example `X-Tenant`. Add a header the backend uses to build the response when the backend doesn't name it in `Vary`. | | No |
| <a id="opt-perUser-headers" href="#opt-perUser-headers" title="#opt-perUser-headers">`perUser.headers`</a> | Request headers identifying the user, for example `Authorization`. Each user gets a separate stored response, and the store keeps a keyed hash of the value, not the value. | | No |
| <a id="opt-perUser-cookies" href="#opt-perUser-cookies" title="#opt-perUser-cookies">`perUser.cookies`</a> | Names of the cookies identifying the user, for example `session`. Each user gets a separate stored response, and the other cookies don't change the key. | | No |
| <a id="opt-ignoreRequestCookies" href="#opt-ignoreRequestCookies" title="#opt-ignoreRequestCookies">`ignoreRequestCookies`</a> | Serves the requests with a `Cookie` header from the cache, as if they had none. Set it only when the cookies don't change the responses of the router. | `false` | No |
| <a id="opt-ignoreClientNoCache" href="#opt-ignoreClientNoCache" title="#opt-ignoreClientNoCache">`ignoreClientNoCache`</a> | Serves from the cache the requests with `Cache-Control: no-cache`, `max-age=0` or `Pragma: no-cache`. When unset, such a request reaches the backend and replaces the stored response, so any client can make the backend answer. | `false` | No |
| <a id="opt-lock-timeout" href="#opt-lock-timeout" title="#opt-lock-timeout">`lock.timeout`</a> | How long a request for a response being fetched waits for it, for example `5s`. The concurrent requests for a missing response then reach the backend once. Past the timeout, the request reaches the backend and its response isn't stored. `0` disables the collapsing. | `5s` | No |
| <a id="opt-disableCacheStatusHeader" href="#opt-disableCacheStatusHeader" title="#opt-disableCacheStatusHeader">`disableCacheStatusHeader`</a> | Removes the `Cache-Status` and `X-Cache-Status` headers from the responses. | `false` | No |

## Stored Responses

The middleware stores a `GET` response when all the following conditions hold:

- The request has no `Range` header, no conditional headers (`If-None-Match`, `If-Modified-Since`, `If-Match`, `If-Unmodified-Since`), and no `Cache-Control: no-store`.
- The request has no `Authorization` header, unless `perUser.headers` lists it.
- The request has no `Cookie` header, unless `ignoreRequestCookies` is set or `perUser.cookies` lists cookie names.
- The response status is final, and isn't `206`, `304` or listed in `excludedResponseCodes`.
- The response has no `Set-Cookie` header, no `Cache-Control: no-store`, `no-cache` or `private`, and no `Vary: *`. With `private="X-User"`, the response is stored without the named headers.
- The response has `Cache-Control: s-maxage` or `max-age`, or `Expires`, or `defaultTtl` applies to its status code.
- The stored entry (response body, headers, and metadata) fits the largest `maxObjectSize` of the tiers of the store.

The `Age` header of the backend is deducted from the freshness lifetime. The request headers named in `Vary` select a stored variant. The `Accept-Encoding` values are compared as a sorted set, so `gzip, br` and `br,gzip` share a variant.

A stored `200` response also answers the range requests and the conditional requests (`If-None-Match`, `If-Modified-Since`) for it. A protocol upgrade, such as a WebSocket, reaches the backend unchanged.

## Response Headers

| Header | Value |
|:-------|:------|
| <a id="opt-Cache-Status" href="#opt-Cache-Status" title="#opt-Cache-Status">`Cache-Status`</a> | [RFC 9211](https://www.rfc-editor.org/rfc/rfc9211) entry of the middleware, after the entries of the backend. A stored response sends `traefix; hit; ttl=<seconds>; detail=<tier>`. A response from the backend sends `traefix; fwd=<reason>; fwd-status=<status>`, where the reason is `uri-miss` (nothing stored), `vary-miss` (no stored variant for the request), `stale` (the stored response expired), `request` (the client asked for a fresh response) or `bypass` (the request is not cacheable). |
| <a id="opt-X-Cache-Status" href="#opt-X-Cache-Status" title="#opt-X-Cache-Status">`X-Cache-Status`</a> | `HIT`, `MISS` or `BYPASS`, as with the Traefik Hub `httpCache` middleware. |
| <a id="opt-Age" href="#opt-Age" title="#opt-Age">`Age`</a> | Seconds since the backend sent the stored response, with the `Age` it sent. |

## Metrics

| Metric | Labels |
|:-------|:-------|
| <a id="opt-traefik_cache_requests_total" href="#opt-traefik_cache_requests_total" title="#opt-traefik_cache_requests_total">`traefik_cache_requests_total`</a> | `middleware`, `store`, `result` (`hit`, `collapsed`, `miss` or `bypass`) and `tier` (the tier that answered, empty for the backend). `collapsed` counts the requests answered by the response of a concurrent request. |
| <a id="opt-traefik_cache_bytes" href="#opt-traefik_cache_bytes" title="#opt-traefik_cache_bytes">`traefik_cache_bytes`</a> | `store` and `tier`. Size of the stored responses. |
| <a id="opt-traefik_cache_objects" href="#opt-traefik_cache_objects" title="#opt-traefik_cache_objects">`traefik_cache_objects`</a> | `store` and `tier`. Count of the stored responses. |
| <a id="opt-traefik_cache_evictions_total" href="#opt-traefik_cache_evictions_total" title="#opt-traefik_cache_evictions_total">`traefik_cache_evictions_total`</a> | `store`, `tier` and `reason` (`ttl` or `size`). Responses that left a tier. |
