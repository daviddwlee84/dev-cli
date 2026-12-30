package diskusage

import (
	"encoding/json"
	"fmt"

	"strings"
)

// lsblk can repeat an LV under multiple parents. Never assign a single
// physical identity when more than one drive supplies the same device.
type block struct {
	Name, Type, Tran      string
	Rota, RM, Hotplug, RO any
	Children              []block
}

func flag(v any) string {
	return strings.ToLower(strings.TrimSpace(fmt.Sprint(v)))
}

func yes(v any) bool { return flag(v) == "1" || flag(v) == "true" }
func no(v any) bool  { return flag(v) == "0" || flag(v) == "false" }

type mount struct {
	Source, Target, Fstype, Options string
	Size, Avail                     json.Number
	Children                        []mount
}

func parseLinux(devices, mounts []byte, sysfs func(string, string) string) ([]Volume, error) {
	var tree struct{ Blockdevices []block }
	var table struct{ Filesystems []mount }
	if err := json.Unmarshal(devices, &tree); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(mounts, &table); err != nil {
		return nil, err
	}
	ids := map[string]Volume{}
	var add func(block, Volume)
	add = func(b block, parent Volume) {
		v := parent
		v.Device = b.Name
		v.Writable = no(b.RO) && parent.Writable
		switch b.Type {
		case "disk":
			v.Physical = b.Name
			v.Bus = b.Tran
			if b.Rota == nil && sysfs != nil {
				b.Rota = sysfs(b.Name, "queue/rotational")
			}
			switch {
			case yes(b.Rota):
				v.Media = "HDD"
				v.Evidence = "reported"
			case no(b.Rota):
				v.Media = "SSD"
				v.Evidence = "reported"
			}
			switch {
			case b.Tran == "usb" || b.Tran == "firewire" || b.Tran == "thunderbolt":
				v.Location = "external"
			case no(b.Hotplug) && no(b.RM) && (b.Tran == "nvme" || b.Tran == "sata" || b.Tran == "ata"):
				v.Location = "internal"
			}
		case "loop":
			v.Location = "virtual"
			v.Media = "image"
			v.Physical = ""
			v.Evidence = "reported"
		}
		if prev, ok := ids[b.Name]; ok && prev.Physical != v.Physical {
			v.Physical = ""
			v.Location = "unknown"
			v.Media = "unknown"
			v.Evidence = "unknown"
		}
		ids[b.Name] = v
		for _, child := range b.Children {
			add(child, v)
		}
	}
	unknown := Volume{Location: "unknown", Evidence: "unknown", Media: "unknown"}
	for _, b := range tree.Blockdevices {
		root := unknown
		root.Writable = true
		add(b, root)
	}
	var out []Volume
	var visit func(mount)
	visit = func(m mount) {
		for _, child := range m.Children {
			visit(child)
		}
		dev, _, _ := strings.Cut(m.Source, "[")
		v, ok := ids[dev]
		if !ok {
			v = unknown
			switch m.Fstype {
			case "nfs", "nfs4", "cifs", "smb3", "fuse.sshfs", "9p":
				v.Location = "network"
			default:
				if m.Target != "/" && !strings.HasPrefix(dev, "/dev/") {
					return
				}
			}
		}
		v.Mount = m.Target
		v.FS = m.Fstype
		v.Writable = v.Writable && strings.Contains(","+m.Options+",", ",rw,")
		v.Total, _ = m.Size.Int64()
		var err error
		v.Free, err = m.Avail.Int64()
		if err != nil {
			v.Free = -1
		}
		v.Status = pressure(v.Total, v.Free)
		out = append(out, v)
	}
	for _, m := range table.Filesystems {
		visit(m)
	}
	if sysfs != nil {
		for i := range out {
			v := &out[i]
			if v.Media != "image" {
				continue
			}
			path := sysfs(v.Device, "loop/backing_file")
			if backing := volumeAt(out, path); backing != nil && backing != v {
				v.Backing = backing.Mount
				v.Physical = backing.Physical
			}
		}
	}
	return out, nil
}
