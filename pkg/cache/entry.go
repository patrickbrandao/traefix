package cache

import (
	"net/http"
	"slices"
	"time"
)

// entryOverhead approximates the memory an entry takes besides its body and headers.
const entryOverhead = 256

// Entry is a stored response.
type Entry struct {
	// Key is the key of the entry, without the Vary variant.
	Key    string
	Status int
	Header http.Header
	Body   []byte

	// Stored is when the response was received from the backend.
	Stored time.Time
	// Expires is when the response stops being fresh.
	Expires time.Time
	// InitialAge is the Age of the response when it was received, as the backend reported it.
	InitialAge time.Duration

	// VaryNames are the request headers the response varies on, canonicalized and sorted.
	VaryNames []string
	// VaryValues are the normalized values of VaryNames in the request that produced the response.
	VaryValues []string
}

// Size approximates the memory the entry takes.
func (e *Entry) Size() int64 {
	n := int64(entryOverhead + len(e.Key) + len(e.Body))
	for k, vs := range e.Header {
		n += int64(len(k))
		for _, v := range vs {
			n += int64(len(v))
		}
	}
	for i := range e.VaryNames {
		n += int64(len(e.VaryNames[i]) + len(e.VaryValues[i]))
	}
	return n
}

// Fresh reports whether the entry is still fresh at now.
func (e *Entry) Fresh(now time.Time) bool {
	return now.Before(e.Expires)
}

// Age is the age of the entry at now, as sent in the Age header.
func (e *Entry) Age(now time.Time) time.Duration {
	return max(now.Sub(e.Stored), 0) + e.InitialAge
}

// sameVariant reports whether both entries answer the same Vary values.
func (e *Entry) sameVariant(o *Entry) bool {
	return slices.Equal(e.VaryNames, o.VaryNames) && slices.Equal(e.VaryValues, o.VaryValues)
}
