//go:build darwin || linux

package diskusage

import (
	"io/fs"
	"syscall"
)

func fileUsage(info fs.FileInfo) (fileID, uint64, int64) {
	st := info.Sys().(*syscall.Stat_t)
	return fileID{uint64(st.Dev), uint64(st.Ino)}, uint64(st.Nlink), int64(st.Blocks) * 512
}
