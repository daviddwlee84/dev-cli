package diskusage

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/daviddwlee84/dev-cli/internal/safefile"
)

type measurements struct {
	Key   [32]byte
	At    time.Time
	Items []Finding
}

// Measure caches observations only. Activity, topology and advice must be
// collected independently on each invocation. Explicit paths stay private.
func (r *Report) Measure(ctx context.Context, roots []Root, path string, refresh bool) {
	for _, root := range roots {
		if root.Kind == "path" {
			r.Inspect(ctx, roots)
			return
		}
	}
	keyData, _ := json.Marshal([]any{r.Filter, roots})
	key := sha256.Sum256(keyData)
	const limit = 8 << 20
	if !refresh {
		var m measurements
		b, e := safefile.ReadRegular(ctx, path, limit)
		if e == nil && json.Unmarshal(b, &m) == nil && m.Key == key && r.Measured.Sub(m.At) >= 0 && r.Measured.Sub(m.At) < 2*time.Minute {
			r.Cached = true
			r.Measured = m.At
			r.Items = m.Items
			return
		}
	}
	r.Inspect(ctx, roots)
	r.Items = slices.DeleteFunc(r.Items, func(f Finding) bool { return f.Logical == 0 })
	if len(r.Warnings) > 0 || ctx.Err() != nil {
		return
	}
	b, e := json.Marshal(measurements{key, r.Measured, r.Items})
	if e != nil || len(b) > limit {
		return
	}
	dir, name := filepath.Split(path)
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return
	}
	defer root.Close()
	info, e := root.Lstat(name)
	if os.IsNotExist(e) {
		_, _ = safefile.CreatePrivateNoClobber(ctx, root, name, b, false)
	} else if e == nil && info.Mode().IsRegular() {
		_, _ = safefile.AtomicReplacePrivate(ctx, root, name, info, b, false)
	}
}
