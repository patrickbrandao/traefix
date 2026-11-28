package cache

import (
	"sync/atomic"

	gokitmetrics "github.com/go-kit/kit/metrics"
	"github.com/go-kit/kit/metrics/discard"
	"github.com/traefik/traefik/v3/pkg/observability/metrics"
)

var (
	requestsCounter  atomic.Value
	bytesGauge       atomic.Value
	objectsGauge     atomic.Value
	evictionsCounter atomic.Value
)

// SetMetricsRegistry sets the registry of the cache metrics.
func SetMetricsRegistry(registry metrics.Registry) {
	if registry == nil {
		return
	}
	if c := registry.CacheRequestsCounter(); c != nil {
		requestsCounter.Store(c)
	}
	if g := registry.CacheBytesGauge(); g != nil {
		bytesGauge.Store(g)
	}
	if g := registry.CacheObjectsGauge(); g != nil {
		objectsGauge.Store(g)
	}
	if c := registry.CacheEvictionsCounter(); c != nil {
		evictionsCounter.Store(c)
	}
}

// RecordRequest counts a request the httpCache middleware handled. The tier is empty when no tier answered.
func RecordRequest(middleware, store, result, tier string) {
	counter(&requestsCounter).With("middleware", middleware, "store", store, "result", result, "tier", tier).Add(1)
}

func evictionsMetric(store, tier, reason string, n int) {
	counter(&evictionsCounter).With("store", store, "tier", tier, "reason", reason).Add(float64(n))
}

func sizeMetrics(store, tier string, bytes, objects int64) {
	gauge(&bytesGauge).With("store", store, "tier", tier).Set(float64(bytes))
	gauge(&objectsGauge).With("store", store, "tier", tier).Set(float64(objects))
}

func counter(v *atomic.Value) gokitmetrics.Counter {
	if c, ok := v.Load().(gokitmetrics.Counter); ok {
		return c
	}
	return discard.NewCounter()
}

func gauge(v *atomic.Value) gokitmetrics.Gauge {
	if g, ok := v.Load().(gokitmetrics.Gauge); ok {
		return g
	}
	return discard.NewGauge()
}
