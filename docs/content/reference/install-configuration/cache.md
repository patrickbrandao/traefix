---
title: "Traefik Cache Documentation"
description: "Declare the cache stores of the Traefix httpCache middleware and their memory limits in the install configuration."
---

The `cache` option declares the stores of the [`httpCache` middleware](../routing-configuration/http/middlewares/httpcache.md). A store keeps the responses of every middleware that names it, within limits that apply to the whole store, whatever the number of middlewares. The option is specific to Traefix, the fork of Traefik Proxy.

The stores keep the responses in the memory of the instance. Each instance has its own copy, and a restart empties it.

## Configuration Examples

```yaml tab="File (YAML)"
# Up to 512 MiB of responses of up to 2 MiB each, kept for at most 1 minute.
cache:
  stores:
    default:
      memory:
        maxSize: 512Mi
        maxObjectSize: 2Mi
        maxTtl: 1m
```

```toml tab="File (TOML)"
# Up to 512 MiB of responses of up to 2 MiB each, kept for at most 1 minute.
[cache.stores.default.memory]
  maxSize = "512Mi"
  maxObjectSize = "2Mi"
  maxTtl = "1m"
```

```bash tab="CLI"
# Up to 512 MiB of responses of up to 2 MiB each, kept for at most 1 minute.
--cache.stores.default.memory.maxSize=512Mi
--cache.stores.default.memory.maxObjectSize=2Mi
--cache.stores.default.memory.maxTtl=1m
```

Without a declared store named `default`, the `default` store keeps the responses in memory with the default limits, so an `httpCache` middleware without `store` works without the `cache` option.

## Configuration Options

| Field | Description | Default | Required |
|:------|:------------|:--------|:---------|
| <a id="opt-cache-stores-name" href="#opt-cache-stores-name" title="#opt-cache-stores-name">`cache.stores.<name>`</a> | Store that the `store` option of an `httpCache` middleware names. A store without a tier fails Traefik at startup. | | No |
| <a id="opt-cache-stores-name-memory" href="#opt-cache-stores-name-memory" title="#opt-cache-stores-name-memory">`cache.stores.<name>.memory`</a> | Keeps the responses in the memory of the instance. Without other options, the tier uses the defaults. | | Yes |
| <a id="opt-cache-stores-name-memory-maxSize" href="#opt-cache-stores-name-memory-maxSize" title="#opt-cache-stores-name-memory-maxSize">`cache.stores.<name>.memory.maxSize`</a> | Memory of the stored responses, headers included, in bytes or with a suffix: `K`, `M`, `G`, `T` (powers of 1000) or `Ki`, `Mi`, `Gi`, `Ti` (powers of 1024), for example `512Mi`. When the limit is reached, the least recently used responses leave the tier. | `256Mi` | No |
| <a id="opt-cache-stores-name-memory-maxObjectSize" href="#opt-cache-stores-name-memory-maxObjectSize" title="#opt-cache-stores-name-memory-maxObjectSize">`cache.stores.<name>.memory.maxObjectSize`</a> | Size of the largest response the tier keeps, with the same suffixes, for example `2Mi`. A larger response reaches the client without being stored. It must not exceed `maxSize`. | `1Mi` | No |
| <a id="opt-cache-stores-name-memory-maxTtl" href="#opt-cache-stores-name-memory-maxTtl" title="#opt-cache-stores-name-memory-maxTtl">`cache.stores.<name>.memory.maxTtl`</a> | Longest time a response stays in the tier, for example `1m`, even when it stays fresh longer. When unset, a response stays until it expires or the tier needs its memory. | | No |
