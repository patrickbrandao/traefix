package cache

import (
	"container/list"
	"context"
	"hash/maphash"
	"sync"
	"sync/atomic"
	"time"
)

const (
	tierMemory = "memory"

	// maxVariants bounds the Vary variants of a key, so that a header with many values cannot fill a tier with one URL.
	maxVariants = 16
	maxShards   = 16
)

// Tier is a level of a store.
type Tier interface {
	Name() string
	// MaxObjectSize is the size of the largest entry the tier keeps.
	MaxObjectSize() int64
	// Get returns the variants of the key still held by the tier, fresh or not.
	Get(ctx context.Context, key string) ([]*Entry, error)
	// Set stores the entry, replacing the variant with the same Vary values.
	Set(ctx context.Context, entry *Entry) error
	// Delete removes every variant of the key.
	Delete(ctx context.Context, key string) error
}

type memoryItem struct {
	entry *Entry
	// until is when the item leaves the tier: the end of the freshness lifetime, or earlier with the maxTtl of the tier.
	until time.Time
}

type memoryBucket struct {
	key   string
	items []memoryItem
	size  int64
}

type memoryShard struct {
	mu     sync.Mutex
	budget int64
	used   int64
	lru    *list.List
	keys   map[string]*list.Element
}

// memoryTier is a byte-bounded LRU, split in shards so that requests to different keys do not wait on one lock.
type memoryTier struct {
	store     string
	maxObject int64
	maxTTL    time.Duration
	seed      maphash.Seed
	shards    []*memoryShard
	now       func() time.Time

	bytes   atomic.Int64
	objects atomic.Int64
}

func newMemoryTier(store string, conf *MemoryConfig) (*memoryTier, error) {
	maxSize, maxObject, err := conf.sizes()
	if err != nil {
		return nil, err
	}

	// Each shard holds at least four of the largest objects, otherwise a large object would not fit its shard.
	count := int(min(max(maxSize/(4*maxObject), 1), maxShards))

	t := &memoryTier{
		store:     store,
		maxObject: maxObject,
		maxTTL:    time.Duration(conf.MaxTTL),
		seed:      maphash.MakeSeed(),
		now:       time.Now,
	}
	for range count {
		t.shards = append(t.shards, &memoryShard{
			budget: maxSize / int64(count),
			lru:    list.New(),
			keys:   make(map[string]*list.Element),
		})
	}

	return t, nil
}

func (t *memoryTier) Name() string { return tierMemory }

func (t *memoryTier) MaxObjectSize() int64 { return t.maxObject }

func (t *memoryTier) Get(_ context.Context, key string) ([]*Entry, error) {
	s := t.shard(key)
	now := t.now()

	s.mu.Lock()
	defer s.mu.Unlock()

	elem, ok := s.keys[key]
	if !ok {
		return nil, nil
	}
	b := elem.Value.(*memoryBucket)

	var expired int
	kept := b.items[:0]
	for _, it := range b.items {
		if now.Before(it.until) {
			kept = append(kept, it)
			continue
		}
		expired++
		b.size -= it.entry.Size()
		t.account(-it.entry.Size(), -1)
		s.used -= it.entry.Size()
	}
	clear(b.items[len(kept):])
	b.items = kept
	if expired > 0 {
		evictionsMetric(t.store, t.Name(), "ttl", expired)
	}

	if len(b.items) == 0 {
		s.lru.Remove(elem)
		delete(s.keys, key)
		t.report()
		return nil, nil
	}
	if expired > 0 {
		t.report()
	}

	s.lru.MoveToFront(elem)

	entries := make([]*Entry, len(b.items))
	for i, it := range b.items {
		entries[i] = it.entry
	}
	return entries, nil
}

func (t *memoryTier) Set(_ context.Context, entry *Entry) error {
	size := entry.Size()
	if size > t.maxObject {
		return nil
	}

	now := t.now()
	until := entry.Expires
	if t.maxTTL > 0 {
		until = minTime(until, now.Add(t.maxTTL))
	}
	if !now.Before(until) {
		return nil
	}

	s := t.shard(entry.Key)

	s.mu.Lock()
	defer s.mu.Unlock()

	var b *memoryBucket
	if elem, ok := s.keys[entry.Key]; ok {
		b = elem.Value.(*memoryBucket)
		s.lru.MoveToFront(elem)
	} else {
		b = &memoryBucket{key: entry.Key}
		s.keys[entry.Key] = s.lru.PushFront(b)
	}

	replaced := -1
	for i, it := range b.items {
		if it.entry.sameVariant(entry) {
			replaced = i
			break
		}
	}
	switch {
	case replaced >= 0:
		old := b.items[replaced].entry.Size()
		copy(b.items[replaced:], b.items[replaced+1:])
		b.items[len(b.items)-1] = memoryItem{entry: entry, until: until}
		b.size += size - old
		s.used += size - old
		t.account(size-old, 0)
	default:
		if len(b.items) == maxVariants {
			old := b.items[0].entry.Size()
			copy(b.items, b.items[1:])
			clear(b.items[len(b.items)-1:])
			b.items = b.items[:len(b.items)-1]
			b.size -= old
			s.used -= old
			t.account(-old, -1)
			evictionsMetric(t.store, t.Name(), "size", 1)
		}
		b.items = append(b.items, memoryItem{entry: entry, until: until})
		b.size += size
		s.used += size
		t.account(size, 1)
	}

	t.evict(s, b)
	t.report()

	return nil
}

func (t *memoryTier) Delete(_ context.Context, key string) error {
	s := t.shard(key)

	s.mu.Lock()
	defer s.mu.Unlock()

	elem, ok := s.keys[key]
	if !ok {
		return nil
	}
	b := elem.Value.(*memoryBucket)
	t.removeBucket(s, elem, b)
	evictionsMetric(t.store, t.Name(), "purge", len(b.items))
	t.report()

	return nil
}

func (t *memoryTier) shard(key string) *memoryShard {
	return t.shards[maphash.String(t.seed, key)%uint64(len(t.shards))]
}

// evict removes the least recently used keys until the shard is within its budget, keeping the key just written.
// The caller must hold s.mu.
func (t *memoryTier) evict(s *memoryShard, keep *memoryBucket) {
	var evicted int
	for s.used > s.budget {
		elem := s.lru.Back()
		if elem == nil {
			break
		}
		b := elem.Value.(*memoryBucket)
		if b == keep {
			var dropped int
			for s.used > s.budget && len(b.items)-dropped > 1 {
				old := b.items[dropped].entry.Size()
				b.size -= old
				s.used -= old
				t.account(-old, -1)
				dropped++
				evicted++
			}
			if dropped > 0 {
				n := copy(b.items, b.items[dropped:])
				clear(b.items[n:])
				b.items = b.items[:n]
			}
			break
		}
		evicted += len(b.items)
		t.removeBucket(s, elem, b)
	}
	if evicted > 0 {
		evictionsMetric(t.store, t.Name(), "size", evicted)
	}
}

// removeBucket removes a key and all its variants. The caller must hold s.mu.
func (t *memoryTier) removeBucket(s *memoryShard, elem *list.Element, b *memoryBucket) {
	s.lru.Remove(elem)
	delete(s.keys, b.key)
	s.used -= b.size
	t.account(-b.size, -int64(len(b.items)))
}

func (t *memoryTier) account(bytes, objects int64) {
	t.bytes.Add(bytes)
	t.objects.Add(objects)
}

func (t *memoryTier) report() {
	sizeMetrics(t.store, t.Name(), t.bytes.Load(), t.objects.Load())
}

func minTime(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}
