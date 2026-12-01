package metrics

import (
	"github.com/go-kit/kit/metrics"
	"github.com/go-kit/kit/metrics/dogstatsd"
	"github.com/go-kit/kit/metrics/influx"
	"github.com/go-kit/kit/metrics/multi"
	"github.com/go-kit/kit/metrics/statsd"
	stdprometheus "github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel/metric"
)

const (
	cacheRequestsName  = MetricNamePrefix + "cache_requests_total"
	cacheBytesName     = MetricNamePrefix + "cache_bytes"
	cacheObjectsName   = MetricNamePrefix + "cache_objects"
	cacheEvictionsName = MetricNamePrefix + "cache_evictions_total"

	// The StatsD and Datadog clients add the "traefik." prefix themselves.
	statsdCacheRequestsName  = "cache.requests.total"
	statsdCacheBytesName     = "cache.bytes"
	statsdCacheObjectsName   = "cache.objects"
	statsdCacheEvictionsName = "cache.evictions.total"

	cacheRequestsHelp  = "How many requests an httpCache middleware handled, partitioned by middleware, store, result and tier."
	cacheBytesHelp     = "How much memory or disk the entries of a cache tier take, partitioned by store and tier."
	cacheObjectsHelp   = "How many entries a cache tier holds, partitioned by store and tier."
	cacheEvictionsHelp = "How many entries left a cache tier, partitioned by store, tier and reason."

	labelStore = "store"
	labelTier  = "tier"
)

// cacheRegistry is the part of Registry holding the metrics of the HTTP cache.
type cacheRegistry interface {
	// CacheRequestsCounter counts the requests of the httpCache middlewares, by middleware, store, result and tier.
	CacheRequestsCounter() metrics.Counter
	// CacheBytesGauge is the size of the entries of a tier, by store and tier.
	CacheBytesGauge() metrics.Gauge
	// CacheObjectsGauge is the count of entries of a tier, by store and tier.
	CacheObjectsGauge() metrics.Gauge
	// CacheEvictionsCounter counts the entries that left a tier, by store, tier and reason.
	CacheEvictionsCounter() metrics.Counter
}

type cacheMetrics struct {
	requests  metrics.Counter
	bytes     metrics.Gauge
	objects   metrics.Gauge
	evictions metrics.Counter
}

func (r *standardRegistry) CacheRequestsCounter() metrics.Counter {
	return r.traefix.cache.requests
}

func (r *standardRegistry) CacheBytesGauge() metrics.Gauge {
	return r.traefix.cache.bytes
}

func (r *standardRegistry) CacheObjectsGauge() metrics.Gauge {
	return r.traefix.cache.objects
}

func (r *standardRegistry) CacheEvictionsCounter() metrics.Counter {
	return r.traefix.cache.evictions
}

func newMultiCacheMetrics(registries []Registry) cacheMetrics {
	var bytes, objects []metrics.Gauge
	var requests, evictions []metrics.Counter

	for _, r := range registries {
		if c := r.CacheRequestsCounter(); c != nil {
			requests = append(requests, c)
		}
		if g := r.CacheBytesGauge(); g != nil {
			bytes = append(bytes, g)
		}
		if g := r.CacheObjectsGauge(); g != nil {
			objects = append(objects, g)
		}
		if c := r.CacheEvictionsCounter(); c != nil {
			evictions = append(evictions, c)
		}
	}

	return cacheMetrics{
		requests:  multi.NewCounter(requests...),
		bytes:     multi.NewGauge(bytes...),
		objects:   multi.NewGauge(objects...),
		evictions: multi.NewCounter(evictions...),
	}
}

func newPrometheusCacheMetrics() (cacheMetrics, []vector) {
	requests := newCounterFrom(stdprometheus.CounterOpts{Name: cacheRequestsName, Help: cacheRequestsHelp},
		[]string{labelMiddleware, labelStore, labelResult, labelTier})
	bytes := newGaugeFrom(stdprometheus.GaugeOpts{Name: cacheBytesName, Help: cacheBytesHelp}, []string{labelStore, labelTier})
	objects := newGaugeFrom(stdprometheus.GaugeOpts{Name: cacheObjectsName, Help: cacheObjectsHelp}, []string{labelStore, labelTier})
	evictions := newCounterFrom(stdprometheus.CounterOpts{Name: cacheEvictionsName, Help: cacheEvictionsHelp},
		[]string{labelStore, labelTier, "reason"})

	m := cacheMetrics{requests: requests, bytes: bytes, objects: objects, evictions: evictions}

	return m, []vector{requests.cv, bytes.gv, objects.gv, evictions.cv}
}

func newDatadogCacheMetrics(client *dogstatsd.Dogstatsd) cacheMetrics {
	return cacheMetrics{
		requests:  client.NewCounter(statsdCacheRequestsName, 1.0),
		bytes:     client.NewGauge(statsdCacheBytesName),
		objects:   client.NewGauge(statsdCacheObjectsName),
		evictions: client.NewCounter(statsdCacheEvictionsName, 1.0),
	}
}

func newStatsdCacheMetrics(client *statsd.Statsd) cacheMetrics {
	return cacheMetrics{
		requests:  client.NewCounter(statsdCacheRequestsName, 1.0),
		bytes:     client.NewGauge(statsdCacheBytesName),
		objects:   client.NewGauge(statsdCacheObjectsName),
		evictions: client.NewCounter(statsdCacheEvictionsName, 1.0),
	}
}

func newInfluxDB2CacheMetrics(store *influx.Influx) cacheMetrics {
	return cacheMetrics{
		requests:  store.NewCounter(influxDBFingerprintPrefix + statsdCacheRequestsName),
		bytes:     store.NewGauge(influxDBFingerprintPrefix + statsdCacheBytesName),
		objects:   store.NewGauge(influxDBFingerprintPrefix + statsdCacheObjectsName),
		evictions: store.NewCounter(influxDBFingerprintPrefix + statsdCacheEvictionsName),
	}
}

func newOTLPCacheMetrics(meter metric.Meter) cacheMetrics {
	return cacheMetrics{
		requests:  newOTLPCounterFrom(meter, cacheRequestsName, cacheRequestsHelp, "1"),
		bytes:     newOTLPGaugeFrom(meter, cacheBytesName, cacheBytesHelp, "By"),
		objects:   newOTLPGaugeFrom(meter, cacheObjectsName, cacheObjectsHelp, "1"),
		evictions: newOTLPCounterFrom(meter, cacheEvictionsName, cacheEvictionsHelp, "1"),
	}
}
