package diskusage

import (
	"howett.net/plist"
	"testing"
)

func TestMacDeviceAndImage(t *testing.T) {
	raw, err := plist.Marshal(map[string]any{"images": []any{map[string]any{"image-path": "/Volumes/Disk/store.dmg", "system-entities": []any{map[string]string{"mount-point": "/Volumes/Model"}}}}}, plist.XMLFormat)
	if err != nil {
		t.Fatal(err)
	}
	back, e := images(raw)
	if e != nil || back["/Volumes/Model"] != "/Volumes/Disk/store.dmg" {
		t.Fatal(back, e)
	}
	if m, s := macMedia(macDisk{MediaName: "Sample HDD"}); m != "HDD" || s != "model" {
		t.Fatal(m, s)
	}
	if m, s := macMedia(macDisk{}); m != "unknown" || s != "unknown" {
		t.Fatal(m, s)
	}
}
