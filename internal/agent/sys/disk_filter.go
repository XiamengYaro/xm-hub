package sys

import (
	"strings"

	"github.com/shirou/gopsutil/v4/disk"
)

var linuxVirtualFSTypes = map[string]bool{
	"tmpfs":         true,
	"devtmpfs":      true,
	"overlay":       true,
	"squashfs":      true,
	"proc":          true,
	"sysfs":         true,
	"cgroup":        true,
	"cgroup2":       true,
	"nsfs":          true,
	"autofs":        true,
	"tracefs":       true,
	"debugfs":       true,
	"ramfs":         true,
	"fuse.lxcfs":    true,
	"devpts":        true,
	"mqueue":        true,
	"hugetlbfs":     true,
	"securityfs":    true,
	"pstore":        true,
	"configfs":      true,
	"binfmt_misc":   true,
	"efivarfs":      true,
	"bpf":           true,
	"fusectl":       true,
	"nfsd":          true,
	"rpc_pipefs":    true,
	"trimafs":       true,
	"fuse.rclone":   true,
	"fuse.sshfs":    true,
	"fuse.davfs":    true,
	"davfs":         true,
	"cifs":          true,
	"smb3":          true,
	"nfs":           true,
	"nfs4":          true,
	"mergerfs":      true,
	"fuse.mergerfs": true,
}

type PartitionCandidate struct {
	Device     string
	Mountpoint string
	Fstype     string
}

func fromPSPartitions(parts []disk.PartitionStat) []PartitionCandidate {
	out := make([]PartitionCandidate, 0, len(parts))
	for _, p := range parts {
		out = append(out, PartitionCandidate{
			Device:     p.Device,
			Mountpoint: p.Mountpoint,
			Fstype:     p.Fstype,
		})
	}
	return out
}

// filterLinuxPartitions drops virtual/container filesystems, normalizes /host/rootfs prefixes,
// and deduplicates mounts pointing to the same physical block device by shortest mountpoint.
func filterLinuxPartitions(parts []PartitionCandidate) []PartitionCandidate {
	byDev := make(map[string]PartitionCandidate)
	order := make([]string, 0)

	for _, p := range parts {
		fs := strings.ToLower(strings.TrimSpace(p.Fstype))
		if linuxVirtualFSTypes[fs] || (strings.HasPrefix(fs, "fuse.") && fs != "fuseblk") {
			continue
		}
		if p.Device == "" || p.Device == "none" || p.Device == "udev" {
			continue
		}
		// Skip container bind mounts into /etc or /var/lib/docker unless rootfs
		if strings.Contains(p.Mountpoint, "/var/lib/docker/") || strings.Contains(p.Mountpoint, "/var/lib/containerd/") {
			continue
		}

		displayMount := p.Mountpoint
		if strings.HasPrefix(displayMount, "/host/rootfs") {
			displayMount = strings.TrimPrefix(displayMount, "/host/rootfs")
			if displayMount == "" {
				displayMount = "/"
			}
		}
		if displayMount == "/boot/efi" {
			continue
		}

		// Keep original Mountpoint for disk.Usage lookup? Wait: caller needs lookup path AND display path.
		// Actually we store normalized displayMount in Mountpoint only when deduplicating; let's keep real stat path in Device? No, keep stat path separate or resolve cleanly.
		cand := PartitionCandidate{
			Device:     p.Device,
			Mountpoint: p.Mountpoint,
			Fstype:     p.Fstype,
		}

		existing, exists := byDev[p.Device]
		if !exists {
			byDev[p.Device] = cand
			order = append(order, p.Device)
		} else {
			exDisp := strings.TrimPrefix(existing.Mountpoint, "/host/rootfs")
			if exDisp == "" {
				exDisp = "/"
			}
			if len(displayMount) < len(exDisp) {
				byDev[p.Device] = cand
			}
		}
	}

	out := make([]PartitionCandidate, 0, len(order))
	for _, dev := range order {
		out = append(out, byDev[dev])
	}
	return out
}

// normalizeLinuxDisplayMount strips container /host/rootfs prefix for clean UI presentation.
func normalizeLinuxDisplayMount(mount string) string {
	if strings.HasPrefix(mount, "/host/rootfs") {
		m := strings.TrimPrefix(mount, "/host/rootfs")
		if m == "" {
			return "/"
		}
		return m
	}
	return mount
}

// filterDarwinPartitions deduplicates macOS APFS volume groups by container (so / and /System/Volumes/Data,
// or /Volumes/Disk and /Volumes/Disk - Data, are never double-counted) and filters OS helper/recovery mounts.
func filterDarwinPartitions(parts []PartitionCandidate) []PartitionCandidate {
	var hasDataVol bool
	var dataVol PartitionCandidate
	var rootVol *PartitionCandidate
	externalByContainer := make(map[string]PartitionCandidate)
	externalOrder := make([]string, 0)

	for _, p := range parts {
		fs := strings.ToLower(strings.TrimSpace(p.Fstype))
		if fs == "devfs" || fs == "autofs" || fs == "nullfs" || fs == "volfs" {
			continue
		}
		mp := p.Mountpoint
		if mp == "/System/Volumes/Data" {
			hasDataVol = true
			dataVol = p
			continue
		}
		if mp == "/" {
			cp := p
			rootVol = &cp
			continue
		}
		if strings.HasPrefix(mp, "/System/Volumes/") {
			continue
		}
		if strings.HasPrefix(mp, "/Volumes/") {
			volName := strings.TrimPrefix(mp, "/Volumes/")
			if isDarwinSystemVolume(volName) {
				continue
			}
			key := darwinContainerKey(p.Device, mp)
			existing, exists := externalByContainer[key]
			if !exists {
				externalByContainer[key] = p
				externalOrder = append(externalOrder, key)
			} else if strings.HasSuffix(mp, " - Data") && !strings.HasSuffix(existing.Mountpoint, " - Data") {
				externalByContainer[key] = p
			}
		}
	}

	var out []PartitionCandidate
	bootContainer := ""
	if hasDataVol {
		out = append(out, dataVol)
		bootContainer = darwinContainerKey(dataVol.Device, dataVol.Mountpoint)
	} else if rootVol != nil {
		out = append(out, *rootVol)
		bootContainer = darwinContainerKey(rootVol.Device, rootVol.Mountpoint)
	}

	for _, key := range externalOrder {
		if bootContainer != "" && key == bootContainer {
			continue
		}
		out = append(out, externalByContainer[key])
	}
	return out
}

func isDarwinSystemVolume(volName string) bool {
	switch volName {
	case "Recovery", "Preboot", "Update", "VM", "xarts", "iSCPreboot", "Hardware":
		return true
	}
	return strings.HasPrefix(volName, "tmp-mount-")
}

// darwinContainerKey extracts the base disk container (e.g., /dev/disk3s5 -> /dev/disk3) for APFS deduplication.
func darwinContainerKey(device, fallbackMount string) string {
	if strings.HasPrefix(device, "/dev/disk") {
		rest := strings.TrimPrefix(device, "/dev/disk")
		for i := 0; i < len(rest); i++ {
			if rest[i] < '0' || rest[i] > '9' {
				if i > 0 {
					return "/dev/disk" + rest[:i]
				}
				break
			}
		}
		return device
	}
	return fallbackMount
}

// filterWindowsPartitions retains fixed local drives (e.g. C:\, D:\) and deduplicates by mountpoint.
func filterWindowsPartitions(parts []PartitionCandidate) []PartitionCandidate {
	seen := make(map[string]bool)
	var out []PartitionCandidate
	for _, p := range parts {
		mp := strings.TrimSpace(p.Mountpoint)
		if mp == "" {
			continue
		}
		fs := strings.ToLower(strings.TrimSpace(p.Fstype))
		if fs == "cdfs" || fs == "udf" {
			continue
		}
		key := strings.ToUpper(mp)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, p)
	}
	return out
}
