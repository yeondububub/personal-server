package monitor

import (
	"testing"
	"time"

	"github.com/shirou/gopsutil/v4/disk"

	"personal-server/internal/config"
	"personal-server/internal/files"
)

func TestSnapshotReturnsHostAndDiskStats(t *testing.T) {
	dir := t.TempDir()
	jail := files.NewJail([]config.MountRoot{
		{ID: "data", Name: "Data", Path: dir},
	})
	svc := NewService(jail, time.Now().Add(-10*time.Second))

	snap := svc.Snapshot("private")
	if snap.AccessTier != "private" {
		t.Fatalf("expected accessTier private, got %q", snap.AccessTier)
	}
	if snap.CPUCores <= 0 || len(snap.CPUPerCore) == 0 {
		t.Fatalf("expected cpuCores > 0 and cpuPerCore non-empty, got cores=%d perCore=%v", snap.CPUCores, snap.CPUPerCore)
	}
	if snap.MemTotalBytes == 0 {
		t.Fatalf("expected memTotalBytes > 0, got %d", snap.MemTotalBytes)
	}
	if len(snap.Disks) == 0 {
		t.Fatalf("expected at least one storage device disk stat, got %+v", snap.Disks)
	}
	seenIDs := make(map[string]struct{}, len(snap.Disks))
	for _, d := range snap.Disks {
		if d.ID == "" || d.Name == "" || d.TotalBytes == 0 {
			t.Fatalf("expected valid disk stat, got %+v", d)
		}
		if _, dup := seenIDs[d.ID]; dup {
			t.Fatalf("expected unique device IDs, found duplicate %q in %+v", d.ID, snap.Disks)
		}
		seenIDs[d.ID] = struct{}{}
	}
}

func TestFilterAndDedupePartitionsLinux(t *testing.T) {
	parts := []disk.PartitionStat{
		{Device: "/dev/nvme0n1p1", Mountpoint: "/boot/efi", Fstype: "vfat"},
		{Device: "/dev/nvme0n1p2", Mountpoint: "/var/lib/docker/overlay2", Fstype: "ext4"},
		{Device: "/dev/nvme0n1p2", Mountpoint: "/", Fstype: "ext4"},
		{Device: "/dev/sda1", Mountpoint: "/DATA/media", Fstype: "ext4"},
		{Device: "/dev/sda1", Mountpoint: "/DATA", Fstype: "ext4"},
		{Device: "/dev/loop0", Mountpoint: "/snap/core22/1", Fstype: "squashfs"},
		{Device: "tmpfs", Mountpoint: "/run", Fstype: "tmpfs"},
		{Device: "overlay", Mountpoint: "/var/lib/docker/overlay2/abc/merged", Fstype: "overlay"},
	}

	got := filterAndDedupePartitions(parts, "linux")
	if len(got) != 2 {
		t.Fatalf("expected 2 physical storage devices, got %d: %+v", len(got), got)
	}
	if got[0].Device != "/dev/nvme0n1p2" || got[0].Mountpoint != "/" {
		t.Fatalf("expected root device first, got %+v", got[0])
	}
	if got[1].Device != "/dev/sda1" || got[1].Mountpoint != "/DATA" {
		t.Fatalf("expected /DATA device second, got %+v", got[1])
	}
	if name := formatDiskName(got[0].Device, got[0].Mountpoint); name != "시스템 (/)" {
		t.Fatalf("unexpected root disk name: %q", name)
	}
	if name := formatDiskName(got[1].Device, got[1].Mountpoint); name != "/DATA (sda1)" {
		t.Fatalf("unexpected data disk name: %q", name)
	}
}

func TestFilterAndDedupePartitionsDarwin(t *testing.T) {
	parts := []disk.PartitionStat{
		{Device: "/dev/disk3s1s1", Mountpoint: "/", Fstype: "apfs"},
		{Device: "/dev/disk3s6", Mountpoint: "/System/Volumes/VM", Fstype: "apfs"},
		{Device: "/dev/disk3s5", Mountpoint: "/System/Volumes/Data", Fstype: "apfs"},
		{Device: "devfs", Mountpoint: "/dev", Fstype: "devfs"},
		{Device: "/dev/disk4s1", Mountpoint: "/Volumes/Backup", Fstype: "apfs"},
		{Device: "/dev/disk5s1", Mountpoint: "/Volumes/.timemachine/snap", Fstype: "apfs"},
	}

	got := filterAndDedupePartitions(parts, "darwin")
	if len(got) != 2 {
		t.Fatalf("expected 2 darwin storage devices, got %d: %+v", len(got), got)
	}
	if got[0].Mountpoint != "/" {
		t.Fatalf("expected / first, got %+v", got[0])
	}
	if got[1].Mountpoint != "/Volumes/Backup" {
		t.Fatalf("expected /Volumes/Backup second, got %+v", got[1])
	}
}
