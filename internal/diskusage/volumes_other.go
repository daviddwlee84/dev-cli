//go:build !darwin && !linux

package diskusage

import (
	"context"
	"errors"
	"io/fs"
)

func fileUsage(info fs.FileInfo) (fileID, uint64, int64) { return fileID{}, 1, -1 }
func (r *Report) Probe(ctx context.Context) {
	r.Warn(errors.New("volume detection unavailable on this platform"))
}
