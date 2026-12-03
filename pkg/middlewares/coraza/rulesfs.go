package coraza

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	coreruleset "github.com/corazawaf/coraza-coreruleset/v4"
)

type fileState struct {
	path    string
	isDir   bool
	modTime time.Time
	size    int64
	sum     [32]byte
	entries []string
}

// rulesFS resolves the Include paths: the @ names to the embedded Core Rule Set when crsEnabled is set,
// as Traefik Hub does, and the other paths to the files of the host, so that the rules can live on disk.
type rulesFS struct {
	crs fs.FS

	mu     sync.Mutex
	opened map[string]fileState
}

func newRulesFS(crsEnabled bool) *rulesFS {
	rfs := &rulesFS{opened: map[string]fileState{}}
	if crsEnabled {
		rfs.crs = coreruleset.FS
	}
	return rfs
}

func (f *rulesFS) Open(name string) (fs.File, error) {
	if strings.HasPrefix(name, "@") {
		if f.crs == nil {
			return nil, &fs.PathError{Op: "open", Path: name, Err: errors.New("the embedded Core Rule Set requires crsEnabled")}
		}
		return f.crs.Open(name)
	}

	file, err := os.Open(name)
	if err != nil {
		return nil, fmt.Errorf("opening rules file: %w", err)
	}
	if st, ok := statHostPath(name); ok {
		f.mu.Lock()
		f.opened[name] = st
		f.mu.Unlock()
	}
	return file, nil
}

func (f *rulesFS) snapshot() []fileState {
	f.mu.Lock()
	defer f.mu.Unlock()

	states := make([]fileState, 0, len(f.opened))
	for _, st := range f.opened {
		states = append(states, st)
	}
	return states
}

func statHostPath(path string) (fileState, bool) {
	info, err := os.Stat(path)
	if err != nil {
		return fileState{}, false
	}

	st := fileState{
		path:    path,
		isDir:   info.IsDir(),
		modTime: info.ModTime(),
		size:    info.Size(),
	}

	if info.IsDir() {
		dirEntries, err := os.ReadDir(path)
		if err != nil {
			return fileState{}, false
		}
		st.entries = make([]string, 0, len(dirEntries))
		for _, de := range dirEntries {
			st.entries = append(st.entries, de.Name())
		}
		return st, true
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return fileState{}, false
	}
	st.sum = sha256.Sum256(data)
	return st, true
}

func hostFilesUnchanged(states []fileState) bool {
	for _, st := range states {
		cur, ok := statHostPath(st.path)
		if !ok || cur.isDir != st.isDir || !cur.modTime.Equal(st.modTime) || cur.size != st.size {
			return false
		}
		if st.isDir {
			if !slices.Equal(cur.entries, st.entries) {
				return false
			}
		} else if cur.sum != st.sum {
			return false
		}
	}
	return true
}
