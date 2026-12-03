package cache

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/rs/zerolog/log"
	"github.com/traefik/traefik/v3/pkg/middlewares/ratelimiter/ttlmap"
)

const (
	// passTTL is how long a key whose response was not storable skips the request collapsing, in seconds.
	// Otherwise every request to an uncacheable URL would wait for the previous one (the stall of the Squid
	// collapsed_forwarding).
	passTTL      = 10
	maxPassMarks = 65536
)

// Store is a named chain of tiers, looked up in order.
type Store struct {
	name   string
	tiers  []Tier
	secret []byte

	flightMu sync.Mutex
	flights  map[string]*Flight

	pass *ttlmap.Map[struct{}]
}

// Hit is an entry found in a store.
type Hit struct {
	Variants []*Entry
	Tier     string
}

// NewStore creates a store outside of the registry; the middlewares use Lookup.
func NewStore(name string, conf *StoreConfig) (*Store, error) {
	s := &Store{name: name, flights: make(map[string]*Flight)}

	// The secret only has to outlive the entries it keys, and the memory tier does not outlive the process.
	s.secret = make([]byte, 32)
	if _, err := rand.Read(s.secret); err != nil {
		return nil, fmt.Errorf("generating the store secret: %w", err)
	}

	var err error
	if s.pass, err = ttlmap.New[struct{}](maxPassMarks); err != nil {
		return nil, err
	}

	if conf.Memory != nil {
		mem, err := newMemoryTier(name, conf.Memory)
		if err != nil {
			return nil, fmt.Errorf("memory: %w", err)
		}
		s.tiers = append(s.tiers, mem)
	}

	if len(s.tiers) == 0 {
		return nil, fmt.Errorf("cache store %q: at least one tier must be enabled", name)
	}

	return s, nil
}

// Name is the name of the store.
func (s *Store) Name() string { return s.name }

// MaxObjectSize is the size of the largest entry one of the tiers keeps.
func (s *Store) MaxObjectSize() int64 {
	var n int64
	for _, t := range s.tiers {
		n = max(n, t.MaxObjectSize())
	}
	return n
}

// Get looks the key up in each tier, in order, and copies an entry found below the first tier to the tiers above.
func (s *Store) Get(ctx context.Context, key string) *Hit {
	for i, t := range s.tiers {
		variants, err := t.Get(ctx, key)
		if err != nil {
			log.Ctx(ctx).Debug().Err(err).Str("store", s.name).Str("tier", t.Name()).Msg("Cache lookup failed")
			continue
		}
		if len(variants) == 0 {
			continue
		}

		if i > 0 {
			s.promote(ctx, s.tiers[:i], variants)
		}
		return &Hit{Variants: variants, Tier: t.Name()}
	}
	return nil
}

// Set stores the entry in every tier it fits in and reports whether at least one tier accepted it.
func (s *Store) Set(ctx context.Context, entry *Entry) bool {
	return s.set(ctx, s.tiers, entry)
}

// Delete removes the key from every tier.
func (s *Store) Delete(ctx context.Context, key string) {
	for _, t := range s.tiers {
		if err := t.Delete(ctx, key); err != nil {
			log.Ctx(ctx).Debug().Err(err).Str("store", s.name).Str("tier", t.Name()).Msg("Cache delete failed")
		}
	}
}

// UserHash keys the values identifying a user, so that the tiers never hold the credentials themselves.
func (s *Store) UserHash(values []string) string {
	mac := hmac.New(sha256.New, s.secret)
	for _, v := range values {
		mac.Write([]byte(v))
		mac.Write([]byte{0})
	}
	return hex.EncodeToString(mac.Sum(nil))
}

// MarkPass remembers for a short time that the response of the key was not storable.
func (s *Store) MarkPass(key string) {
	_ = s.pass.Set(key, struct{}{}, passTTL)
}

// Pass reports whether the response of the key was recently not storable.
func (s *Store) Pass(key string) bool {
	_, ok := s.pass.Get(key)
	return ok
}

// Flight collapses the concurrent requests for a key missing from the store.
type Flight struct {
	done chan struct{}
}

// Done is closed when the request that leads the flight ends.
func (f *Flight) Done() <-chan struct{} { return f.done }

// Join returns the flight of the key and whether the caller leads it. The leader must call Land when its response
// is stored, or known not to be storable.
func (s *Store) Join(key string) (*Flight, bool) {
	s.flightMu.Lock()
	defer s.flightMu.Unlock()

	if f, ok := s.flights[key]; ok {
		return f, false
	}
	f := &Flight{done: make(chan struct{})}
	s.flights[key] = f
	return f, true
}

// Land ends the flight of the key, releasing the requests waiting for it.
func (s *Store) Land(key string, f *Flight) {
	s.flightMu.Lock()
	if s.flights[key] == f {
		delete(s.flights, key)
	}
	s.flightMu.Unlock()

	close(f.done)
}

func (s *Store) promote(ctx context.Context, tiers []Tier, variants []*Entry) {
	ctx = context.WithoutCancel(ctx)
	go func() {
		for _, e := range variants {
			s.set(ctx, tiers, e)
		}
	}()
}

func (s *Store) set(ctx context.Context, tiers []Tier, entry *Entry) bool {
	size := entry.Size()
	var stored bool
	for _, t := range tiers {
		if size > t.MaxObjectSize() {
			continue
		}
		if err := t.Set(ctx, entry); err != nil {
			log.Ctx(ctx).Debug().Err(err).Str("store", s.name).Str("tier", t.Name()).Msg("Cache write failed")
			continue
		}
		stored = true
	}
	return stored
}

// Registry holds the stores by name.
type Registry struct {
	stores map[string]*Store
}

var (
	current         atomic.Pointer[Registry]
	implicitDefault = sync.OnceValues(func() (*Store, error) {
		conf := &MemoryConfig{}
		conf.SetDefaults()
		return NewStore(DefaultStoreName, &StoreConfig{Memory: conf})
	})
)

// Configure creates the stores of the configuration and makes them available to the middlewares.
func Configure(conf *Configuration) error {
	if err := conf.Validate(); err != nil {
		return err
	}

	r := &Registry{stores: make(map[string]*Store)}
	if conf != nil {
		for _, name := range slices.Sorted(maps.Keys(conf.Stores)) {
			store, err := NewStore(name, conf.Stores[name])
			if err != nil {
				return fmt.Errorf("cache store %q: %w", name, err)
			}
			r.stores[name] = store
		}
	}

	current.Store(r)
	return nil
}

// Lookup returns the store of the name. Without a declared store named default, the default store keeps the
// responses in memory with the default limits.
func Lookup(name string) (*Store, error) {
	if name == "" {
		name = DefaultStoreName
	}

	if r := current.Load(); r != nil {
		if s, ok := r.stores[name]; ok {
			return s, nil
		}
	}

	if name == DefaultStoreName {
		return implicitDefault()
	}
	return nil, fmt.Errorf("cache store %q is not declared", name)
}
