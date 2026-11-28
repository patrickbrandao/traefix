package dynamic

import ptypes "github.com/traefik/paerser/types"

// +k8s:deepcopy-gen=true

// HTTPCache holds the httpCache middleware configuration (Traefix).
// This middleware stores the responses the backend allows a shared cache to store (RFC 9111) and serves them again
// without calling the backend. It takes the options of the Traefik Hub httpCache middleware where they apply.
type HTTPCache struct {
	// Store is the name of the cache store, declared in the install configuration. Default: default.
	Store string `json:"store,omitempty" toml:"store,omitempty" yaml:"store,omitempty" export:"true"`
	// MaxTTL caps the freshness lifetime the backend gives. Default: 5m.
	MaxTTL ptypes.Duration `json:"maxTtl,omitempty" toml:"maxTtl,omitempty" yaml:"maxTtl,omitempty" export:"true"`
	// DefaultTTL is the freshness lifetime of a response without Cache-Control max-age, s-maxage or Expires,
	// for the status codes a cache may store heuristically. Default: 0, such responses are not stored.
	DefaultTTL ptypes.Duration `json:"defaultTtl,omitempty" toml:"defaultTtl,omitempty" yaml:"defaultTtl,omitempty" export:"true"`
	// ExcludedResponseCodes lists the status codes, or ranges such as 500-599, never stored.
	ExcludedResponseCodes []string `json:"excludedResponseCodes,omitempty" toml:"excludedResponseCodes,omitempty" yaml:"excludedResponseCodes,omitempty" export:"true"`
	// Methods lists the methods whose responses are stored. Default: GET and HEAD. A HEAD request is answered
	// from the stored GET response.
	Methods []string `json:"methods,omitempty" toml:"methods,omitempty" yaml:"methods,omitempty" export:"true"`
	// Key changes what tells two requests apart.
	Key *HTTPCacheKey `json:"key,omitempty" toml:"key,omitempty" yaml:"key,omitempty" export:"true"`
	// PerUser keeps a separate copy for each user, identified by request headers or cookies. Without it, a request
	// with an Authorization header, or a Cookie header unless IgnoreRequestCookies is set, is not served from the cache.
	PerUser *HTTPCachePerUser `json:"perUser,omitempty" toml:"perUser,omitempty" yaml:"perUser,omitempty" export:"true"`
	// IgnoreRequestCookies lets a request with a Cookie header be served from the cache.
	// The cookies do not change the response; use it only for routes that do not depend on them.
	IgnoreRequestCookies bool `json:"ignoreRequestCookies,omitempty" toml:"ignoreRequestCookies,omitempty" yaml:"ignoreRequestCookies,omitempty" export:"true"`
	// IgnoreClientNoCache serves from the cache a request with Cache-Control no-cache or max-age=0, which otherwise
	// goes to the backend and refreshes the stored response.
	IgnoreClientNoCache bool `json:"ignoreClientNoCache,omitempty" toml:"ignoreClientNoCache,omitempty" yaml:"ignoreClientNoCache,omitempty" export:"true"`
	// Lock collapses the concurrent requests for a missing response into one backend request.
	Lock *HTTPCacheLock `json:"lock,omitempty" toml:"lock,omitempty" yaml:"lock,omitempty" export:"true"`
	// DisableCacheStatusHeader removes the Cache-Status and X-Cache-Status headers from the responses.
	DisableCacheStatusHeader bool `json:"disableCacheStatusHeader,omitempty" toml:"disableCacheStatusHeader,omitempty" yaml:"disableCacheStatusHeader,omitempty" export:"true"`
}

// +k8s:deepcopy-gen=true

// HTTPCacheKey changes the key of the httpCache middleware.
type HTTPCacheKey struct {
	// SortQuery makes the order of the query parameters irrelevant.
	SortQuery bool `json:"sortQuery,omitempty" toml:"sortQuery,omitempty" yaml:"sortQuery,omitempty" export:"true"`
	// IgnoredQueryParams lists the query parameters left out of the key, such as utm_source.
	IgnoredQueryParams []string `json:"ignoredQueryParams,omitempty" toml:"ignoredQueryParams,omitempty" yaml:"ignoredQueryParams,omitempty" export:"true"`
	// Headers lists request headers whose values are part of the key, such as X-Tenant.
	Headers []string `json:"headers,omitempty" toml:"headers,omitempty" yaml:"headers,omitempty" export:"true"`
}

// +k8s:deepcopy-gen=true

// HTTPCachePerUser identifies the user of a request, so that each user gets a separate copy.
type HTTPCachePerUser struct {
	// Headers lists the request headers identifying the user, such as Authorization.
	Headers []string `json:"headers,omitempty" toml:"headers,omitempty" yaml:"headers,omitempty" export:"true"`
	// Cookies lists the names of the cookies identifying the user. The other cookies are ignored.
	Cookies []string `json:"cookies,omitempty" toml:"cookies,omitempty" yaml:"cookies,omitempty" export:"true"`
}

// +k8s:deepcopy-gen=true

// HTTPCacheLock sets the request collapsing of the httpCache middleware.
type HTTPCacheLock struct {
	// Timeout is how long a request waits for the response of the request in flight before calling the backend
	// itself, without storing the response. Default: 5s. 0 disables the collapsing.
	Timeout *ptypes.Duration `json:"timeout,omitempty" toml:"timeout,omitempty" yaml:"timeout,omitempty" export:"true"`
}
