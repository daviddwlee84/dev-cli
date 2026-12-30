package diskusage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

func (r *Report) Probe(ctx context.Context) {
	d, e := probe(ctx, "lsblk", "-Jbp", "-o", "NAME,TYPE,TRAN,ROTA,RM,HOTPLUG,RO")
	if e != nil {
		r.Warn(e)
		return
	}
	m, e := probe(ctx, "findmnt", "-Jb", "-o", "SOURCE,TARGET,FSTYPE,OPTIONS,SIZE,AVAIL")
	if e != nil {
		r.Warn(e)
		return
	}
	r.Volumes, e = parseLinux(d, m, func(dev, key string) string {
		b, err := os.ReadFile(filepath.Join("/sys/class/block", filepath.Base(dev), key))
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(b))
	})
	if e != nil {
		r.Warn(e)
	}
}
