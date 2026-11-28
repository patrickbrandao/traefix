// Package cache holds the stores of the httpCache middleware (Traefix).
package cache

import (
	"cmp"
	"errors"
	"fmt"
	"strconv"
	"strings"

	ptypes "github.com/traefik/paerser/types"
)

// DefaultStoreName is the store a middleware uses when it names none.
const DefaultStoreName = "default"

const (
	defaultMemoryMaxSize       = "256Mi"
	defaultMemoryMaxObjectSize = "1Mi"
)

// Configuration holds the stores of the HTTP cache.
type Configuration struct {
	Stores map[string]*StoreConfig `description:"Stores of the httpCache middleware, by name." json:"stores,omitempty" toml:"stores,omitempty" yaml:"stores,omitempty" export:"true"`
}

// StoreConfig holds the tiers of a store, looked up in the order memory, redis, disk.
type StoreConfig struct {
	Memory *MemoryConfig `description:"Keeps the responses in the memory of the instance." json:"memory,omitempty" toml:"memory,omitempty" yaml:"memory,omitempty" label:"allowEmpty" file:"allowEmpty" export:"true"`
}

// MemoryConfig holds the memory tier of a store.
type MemoryConfig struct {
	MaxSize       string          `description:"Memory the tier may use, with an optional suffix: K, M, G, Ki, Mi, Gi. Default: 256Mi." json:"maxSize,omitempty" toml:"maxSize,omitempty" yaml:"maxSize,omitempty" export:"true"`
	MaxObjectSize string          `description:"Size of the largest response the tier keeps. Default: 1Mi." json:"maxObjectSize,omitempty" toml:"maxObjectSize,omitempty" yaml:"maxObjectSize,omitempty" export:"true"`
	MaxTTL        ptypes.Duration `description:"Longest time a response stays in the tier, below its freshness lifetime. Default: no limit of its own." json:"maxTtl,omitempty" toml:"maxTtl,omitempty" yaml:"maxTtl,omitempty" export:"true"`
}

// SetDefaults sets the default values of the memory tier.
func (m *MemoryConfig) SetDefaults() {
	m.MaxSize = defaultMemoryMaxSize
	m.MaxObjectSize = defaultMemoryMaxObjectSize
}

// Validate checks the configuration of the stores.
func (c *Configuration) Validate() error {
	if c == nil {
		return nil
	}

	for name, store := range c.Stores {
		if store == nil || store.Memory == nil {
			return fmt.Errorf("cache store %q: at least one tier must be enabled", name)
		}
		if _, _, err := store.Memory.sizes(); err != nil {
			return fmt.Errorf("cache store %q: memory: %w", name, err)
		}
		if store.Memory.MaxTTL < 0 {
			return fmt.Errorf("cache store %q: memory: maxTtl must not be negative", name)
		}
	}

	return nil
}

func (m *MemoryConfig) sizes() (int64, int64, error) {
	maxSize, err := ParseSize(cmp.Or(m.MaxSize, defaultMemoryMaxSize))
	if err != nil {
		return 0, 0, fmt.Errorf("maxSize: %w", err)
	}
	maxObject, err := ParseSize(cmp.Or(m.MaxObjectSize, defaultMemoryMaxObjectSize))
	if err != nil {
		return 0, 0, fmt.Errorf("maxObjectSize: %w", err)
	}
	if maxSize <= 0 || maxObject <= 0 {
		return 0, 0, errors.New("sizes must be greater than 0")
	}
	if maxObject > maxSize {
		return 0, 0, errors.New("maxObjectSize must not exceed maxSize")
	}
	return maxSize, maxObject, nil
}

var sizeSuffixes = []struct {
	suffix string
	factor int64
}{
	// The two-letter suffixes come first, so that "Mi" is not read as "M".
	{"Ki", 1 << 10},
	{"Mi", 1 << 20},
	{"Gi", 1 << 30},
	{"Ti", 1 << 40},
	{"K", 1e3},
	{"M", 1e6},
	{"G", 1e9},
	{"T", 1e12},
}

// ParseSize reads a size in bytes with an optional suffix, the same as the store limits of the Traefik Hub httpCache.
func ParseSize(s string) (int64, error) {
	s = strings.TrimSpace(s)
	factor := int64(1)
	for _, sf := range sizeSuffixes {
		if num, ok := strings.CutSuffix(s, sf.suffix); ok {
			s, factor = strings.TrimSpace(num), sf.factor
			break
		}
	}

	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid size %q", s)
	}
	if n < 0 || n > (1<<62)/factor {
		return 0, fmt.Errorf("size %q out of range", s)
	}
	return n * factor, nil
}
