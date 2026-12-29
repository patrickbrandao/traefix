package label

import (
	"maps"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/rs/zerolog/log"
	"github.com/traefik/paerser/parser"
)

var (
	builtinDefaultPrefixes    = []string{"traefix", "traefik"}
	configuredDefaultPrefixes atomic.Pointer[[]string]
)

// DefaultPrefixes returns the ordered list of active default label prefixes.
func DefaultPrefixes() []string {
	if p := configuredDefaultPrefixes.Load(); p != nil && len(*p) > 0 {
		return slices.Clone(*p)
	}
	return slices.Clone(builtinDefaultPrefixes)
}

// SetDefaultPrefixes sets the process-wide default label prefixes used when
// callers do not supply an explicit prefix list.
func SetDefaultPrefixes(prefixes []string) {
	sanitized := SanitizePrefixes(prefixes)
	configuredDefaultPrefixes.Store(&sanitized)
}

// SanitizePrefixes trims whitespace and trailing dots, lowercases, deduplicates
// while preserving priority order, and falls back to the built-in defaults if empty.
func SanitizePrefixes(prefixes []string) []string {
	seen := make(map[string]struct{}, len(prefixes))
	result := make([]string, 0, len(prefixes))

	for _, raw := range prefixes {
		p := strings.ToLower(strings.TrimRight(strings.TrimSpace(raw), "."))
		if p == "" {
			continue
		}
		if _, exists := seen[p]; exists {
			continue
		}
		seen[p] = struct{}{}
		result = append(result, p)
	}

	if len(result) == 0 {
		return slices.Clone(builtinDefaultPrefixes)
	}

	return result
}

func effectivePrefixes(prefixes []string) []string {
	if len(prefixes) == 0 {
		return DefaultPrefixes()
	}
	return SanitizePrefixes(prefixes)
}

func matchPrefix(lowerKey string, prefixes []string) (int, string, bool) {
	for rank, p := range prefixes {
		if lowerKey == p || strings.HasPrefix(lowerKey, p+".") {
			return rank, p, true
		}
	}
	return 0, "", false
}

// normalizeLabels rewrites keys matching any configured prefix to the canonical
// paerser root ("traefik") so paerser can decode them uniformly. When multiple
// prefixes define the same key, the higher-priority prefix (earlier in prefixes)
// wins and a warning is logged.
func normalizeLabels(labels map[string]string, prefixes []string, filters []string) map[string]string {
	if len(labels) == 0 {
		return labels
	}

	active := effectivePrefixes(prefixes)

	var lowerFilters []string
	if len(filters) > 0 {
		lowerFilters = make([]string, len(filters))
		for i, f := range filters {
			lowerFilters[i] = strings.ToLower(f)
		}
	}

	matchesFilters := func(canonicalKey string) bool {
		if len(lowerFilters) == 0 {
			return true
		}
		lk := strings.ToLower(canonicalKey)
		for _, f := range lowerFilters {
			if strings.HasPrefix(lk, f) {
				return true
			}
		}
		return false
	}

	type winner struct {
		rank         int
		origKey      string
		canonicalKey string
	}

	keys := slices.Sorted(maps.Keys(labels))
	winners := make(map[string]winner, len(keys))
	normalized := make(map[string]string, len(keys))

	for _, key := range keys {
		rank, prefix, ok := matchPrefix(strings.ToLower(key), active)
		if !ok {
			continue
		}

		suffix := key[len(prefix):]
		canonicalKey := parser.DefaultRootName + suffix
		if !matchesFilters(canonicalKey) {
			continue
		}

		lowerSuffix := strings.ToLower(suffix)
		val := labels[key]

		prev, exists := winners[lowerSuffix]
		if !exists {
			winners[lowerSuffix] = winner{rank: rank, origKey: key, canonicalKey: canonicalKey}
			normalized[canonicalKey] = val
			continue
		}

		if rank < prev.rank {
			log.Warn().
				Str("winner", key).
				Str("ignored", prev.origKey).
				Msg("Conflicting labels across configured prefixes; using higher-priority prefix")
			delete(normalized, prev.canonicalKey)
			winners[lowerSuffix] = winner{rank: rank, origKey: key, canonicalKey: canonicalKey}
			normalized[canonicalKey] = val
		} else if rank > prev.rank {
			log.Warn().
				Str("winner", prev.origKey).
				Str("ignored", key).
				Msg("Conflicting labels across configured prefixes; using higher-priority prefix")
		}
	}

	return normalized
}

// ExpandLabels returns a copy of labels that preserves all original entries and
// adds cross-prefix aliases for every configured prefix without overwriting any
// existing key. This lets constraints and defaultRule templates match labels
// regardless of which configured prefix the container used.
func ExpandLabels(labels map[string]string, prefixes []string) map[string]string {
	if len(labels) == 0 {
		return labels
	}

	active := effectivePrefixes(prefixes)
	if len(active) <= 1 {
		return maps.Clone(labels)
	}

	type bestEntry struct {
		rank   int
		suffix string
		val    string
	}

	keys := slices.Sorted(maps.Keys(labels))
	best := make(map[string]bestEntry)

	for _, key := range keys {
		rank, prefix, ok := matchPrefix(strings.ToLower(key), active)
		if !ok {
			continue
		}

		suffix := key[len(prefix):]
		lowerSuffix := strings.ToLower(suffix)
		if prev, exists := best[lowerSuffix]; !exists || rank < prev.rank {
			best[lowerSuffix] = bestEntry{rank: rank, suffix: suffix, val: labels[key]}
		}
	}

	expanded := maps.Clone(labels)
	for _, entry := range best {
		for _, prefix := range active {
			alias := prefix + entry.suffix
			if _, exists := expanded[alias]; !exists {
				expanded[alias] = entry.val
			}
		}
	}

	return expanded
}
