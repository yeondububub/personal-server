package monitor

import (
	"fmt"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/shirou/gopsutil/v4/disk"
)

var excludedFSTypes = map[string]struct{}{
	"squashfs":        {},
	"tmpfs":           {},
	"devtmpfs":        {},
	"overlay":         {},
	"overlayfs":       {},
	"aufs":            {},
	"ramfs":           {},
	"proc":            {},
	"sysfs":           {},
	"cgroup":          {},
	"cgroup2":         {},
	"autofs":          {},
	"devfs":           {},
	"nullfs":          {},
	"mqueue":          {},
	"hugetlbfs":       {},
	"debugfs":         {},
	"tracefs":         {},
	"securityfs":      {},
	"pstore":          {},
	"efivarfs":        {},
	"configfs":        {},
	"fusectl":         {},
	"binfmt_misc":     {},
	"nsfs":            {},
	"rpc_pipefs":      {},
	"iso9660":         {},
	"udf":             {},
	"fuse.lxcfs":      {},
	"fuse.gvfsd-fuse": {},
	"fuse.portal":     {},
	"fuse.snapfuse":   {},
}

func CollectStorageDisks() []DiskStat {
	parts, err := disk.Partitions(false)
	if err != nil {
		return make([]DiskStat, 0)
	}

	filtered := filterAndDedupePartitions(parts, runtime.GOOS)
	disks := make([]DiskStat, 0, len(filtered))
	for _, p := range filtered {
		usage, err := disk.Usage(p.Mountpoint)
		if err != nil || usage.Total == 0 {
			continue
		}
		total := usage.Total
		free := usage.Free
		var used uint64
		if total >= free {
			used = total - free
		}
		var usedPct float64
		if total > 0 {
			usedPct = round1(float64(used) / float64(total) * 100)
		}
		disks = append(disks, DiskStat{
			ID:          p.Device,
			Name:        formatDiskName(p.Device, p.Mountpoint),
			TotalBytes:  total,
			FreeBytes:   free,
			UsedBytes:   used,
			UsedPercent: usedPct,
		})
	}
	return disks
}

func filterAndDedupePartitions(parts []disk.PartitionStat, goos string) []disk.PartitionStat {
	byDevice := make(map[string]disk.PartitionStat, len(parts))

	for _, p := range parts {
		if !isPhysicalStoragePartition(p, goos) {
			continue
		}
		existing, ok := byDevice[p.Device]
		if !ok || preferMountpoint(p.Mountpoint, existing.Mountpoint) {
			byDevice[p.Device] = p
		}
	}

	result := make([]disk.PartitionStat, 0, len(byDevice))
	for _, p := range byDevice {
		result = append(result, p)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Mountpoint == "/" {
			return true
		}
		if result[j].Mountpoint == "/" {
			return false
		}
		if result[i].Mountpoint != result[j].Mountpoint {
			return result[i].Mountpoint < result[j].Mountpoint
		}
		return result[i].Device < result[j].Device
	})

	return result
}

func isPhysicalStoragePartition(p disk.PartitionStat, goos string) bool {
	if p.Device == "" || p.Mountpoint == "" {
		return false
	}

	fstype := strings.ToLower(p.Fstype)
	if _, excluded := excludedFSTypes[fstype]; excluded {
		return false
	}

	if fstype != "zfs" {
		if !strings.HasPrefix(p.Device, "/dev/") {
			return false
		}
		devBase := filepath.Base(p.Device)
		if strings.HasPrefix(devBase, "loop") ||
			strings.HasPrefix(devBase, "ram") ||
			strings.HasPrefix(devBase, "zram") ||
			strings.HasPrefix(devBase, "sr") ||
			strings.HasPrefix(devBase, "fd") {
			return false
		}
	}

	mp := filepath.Clean(p.Mountpoint)
	switch goos {
	case "linux":
		if hasMountPrefix(mp, "/boot") ||
			hasMountPrefix(mp, "/snap") ||
			hasMountPrefix(mp, "/run") ||
			hasMountPrefix(mp, "/sys") ||
			hasMountPrefix(mp, "/proc") ||
			hasMountPrefix(mp, "/dev") ||
			hasMountPrefix(mp, "/var/lib/docker") ||
			hasMountPrefix(mp, "/var/lib/containerd") ||
			hasMountPrefix(mp, "/var/snap") {
			return false
		}
	case "darwin":
		if hasMountPrefix(mp, "/System/Volumes") ||
			hasMountPrefix(mp, "/private/var/vm") ||
			hasMountPrefix(mp, "/dev") ||
			hasMountPrefix(mp, "/Volumes/.timemachine") {
			return false
		}
	}

	return true
}

func hasMountPrefix(mountpoint, prefix string) bool {
	return mountpoint == prefix || strings.HasPrefix(mountpoint, prefix+"/")
}

func preferMountpoint(candidate, current string) bool {
	if candidate == "/" {
		return true
	}
	if current == "/" {
		return false
	}
	candDepth := strings.Count(filepath.Clean(candidate), "/")
	currDepth := strings.Count(filepath.Clean(current), "/")
	if candDepth != currDepth {
		return candDepth < currDepth
	}
	if len(candidate) != len(current) {
		return len(candidate) < len(current)
	}
	return candidate < current
}

func formatDiskName(device, mountpoint string) string {
	mp := filepath.Clean(mountpoint)
	if mp == "/" {
		return "시스템 (/)"
	}
	devBase := filepath.Base(device)
	if devBase != "" && devBase != "." && devBase != "/" {
		return fmt.Sprintf("%s (%s)", mp, devBase)
	}
	return mp
}
