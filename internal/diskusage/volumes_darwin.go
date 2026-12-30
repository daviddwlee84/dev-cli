package diskusage

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/sys/unix"
	"howett.net/plist"
)

type macDisk struct {
	ParentWholeDisk, DeviceIdentifier, MediaName, BusProtocol, VirtualOrPhysical string
	Internal, SolidState, WritableVolume                                         *bool
	APFSPhysicalStores                                                           []struct{ APFSPhysicalStore string }
}

func macMedia(d macDisk) (string, string) {
	if d.SolidState != nil {
		if *d.SolidState {
			return "SSD", "reported"
		}
		return "HDD", "reported"
	}
	for _, word := range strings.Fields(strings.ToUpper(d.MediaName)) {
		if word == "HDD" || word == "SSD" {
			return word, "model"
		}
	}
	return "unknown", "unknown"
}

func images(data []byte) (map[string]string, error) {
	var list struct {
		Images []struct {
			Path     string `plist:"image-path"`
			Entities []struct {
				Mount string `plist:"mount-point"`
			} `plist:"system-entities"`
		} `plist:"images"`
	}
	if _, err := plist.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, x := range list.Images {
		for _, e := range x.Entities {
			if e.Mount != "" {
				out[e.Mount] = x.Path
			}
		}
	}
	return out, nil
}

func (r *Report) Probe(ctx context.Context) {
	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil {
		r.Warn(err)
		return
	}
	entries := make([]unix.Statfs_t, n+8)
	n, err = unix.Getfsstat(entries, unix.MNT_NOWAIT)
	if err != nil {
		r.Warn(err)
		return
	}
	disks := map[string]macDisk{}
	info := func(id string) macDisk {
		if d, ok := disks[id]; ok {
			return d
		}
		var d macDisk
		b, e := probe(ctx, "/usr/sbin/diskutil", "info", "-plist", id)
		if e == nil {
			_, e = plist.Unmarshal(b, &d)
		}
		if e != nil {
			r.Warn(fmt.Errorf("diskutil %s: %w", id, e))
		}
		disks[id] = d
		return d
	}
	var backing map[string]string
	for _, s := range entries[:n] {
		m := unix.ByteSliceToString(s.Mntonname[:])
		dev := unix.ByteSliceToString(s.Mntfromname[:])
		if m == "/Volumes/Recovery" || (m != "/" && m != "/System/Volumes/Data" && !strings.HasPrefix(m, "/Volumes/")) {
			continue
		}
		v := Volume{Mount: m, FS: unix.ByteSliceToString(s.Fstypename[:]), Media: "unknown", Location: "unknown", Evidence: "unknown", Total: int64(s.Blocks) * int64(s.Bsize), Free: int64(s.Bavail) * int64(s.Bsize)}
		if s.Flags&unix.MNT_LOCAL == 0 {
			v.Location = "network"
		} else if strings.HasPrefix(dev, "/dev/disk") {
			v.Device = strings.TrimPrefix(dev, "/dev/")
			d := info(v.Device)
			v.Bus = d.BusProtocol
			v.Writable = d.WritableVolume != nil && *d.WritableVolume && s.Flags&unix.MNT_RDONLY == 0
			if d.BusProtocol == "Disk Image" {
				v.Media = "image"
				v.Location = "virtual"
				v.Evidence = "reported"
				if backing == nil {
					b, e := probe(ctx, "/usr/bin/hdiutil", "info", "-plist")
					if e == nil {
						backing, e = images(b)
					}
					if e != nil {
						r.Warn(e)
					}
				}
			} else {
				whole := d.ParentWholeDisk
				if len(d.APFSPhysicalStores) == 1 {
					whole = info(d.APFSPhysicalStores[0].APFSPhysicalStore).ParentWholeDisk
				}
				if whole != "" && len(d.APFSPhysicalStores) <= 1 {
					w := info(whole)
					// Apple Silicon may mark its internal APFS physical store as Unknown.
					appleStore := len(d.APFSPhysicalStores) == 1 && w.BusProtocol == "Apple Fabric" && w.Internal != nil && *w.Internal
					if (w.VirtualOrPhysical == "Physical" || appleStore) && w.Internal != nil {
						v.Physical = whole
						v.Location = "external"
						if *w.Internal {
							v.Location = "internal"
						}
						v.Media, v.Evidence = macMedia(w)
						if w.SolidState == nil && d.SolidState != nil {
							v.Media, v.Evidence = macMedia(d)
						}
					}
				}
			}
		}
		v.Status = pressure(v.Total, v.Free)
		r.Volumes = append(r.Volumes, v)
	}
	for i := range r.Volumes {
		v := &r.Volumes[i]
		if p := backing[v.Mount]; p != "" {
			if parent := volumeAt(r.Volumes, p); parent != nil && parent != v {
				v.Backing = parent.Mount
				v.Physical = parent.Physical
			}
		}
	}
}
