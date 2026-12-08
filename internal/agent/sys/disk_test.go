package sys

import "testing"

func TestFilterLinuxPartitions(t *testing.T) {
	in := []PartitionCandidate{
		{Device: "tmpfs", Mountpoint: "/run", Fstype: "tmpfs"},
		{Device: "overlay", Mountpoint: "/var/lib/docker/overlay2/abc/merged", Fstype: "overlay"},
		{Device: "/dev/nvme0n1p2", Mountpoint: "/host/rootfs", Fstype: "ext4"},
		{Device: "/dev/nvme0n1p2", Mountpoint: "/host/rootfs/mnt/bind", Fstype: "ext4"},
		{Device: "/dev/sda1", Mountpoint: "/host/rootfs/mnt/data", Fstype: "btrfs"},
	}

	got := filterLinuxPartitions(in)
	if len(got) != 2 {
		t.Fatalf("expected 2 deduplicated physical partitions, got %d: %+v", len(got), got)
	}
	if normalizeLinuxDisplayMount(got[0].Mountpoint) != "/" {
		t.Fatalf("expected shortest root mount normalized to '/', got %q", got[0].Mountpoint)
	}
	if normalizeLinuxDisplayMount(got[1].Mountpoint) != "/mnt/data" {
		t.Fatalf("expected /mnt/data, got %q", got[1].Mountpoint)
	}
}

func TestFilterDarwinPartitionsAPFSDedup(t *testing.T) {
	in := []PartitionCandidate{
		{Device: "/dev/disk5s2s1", Mountpoint: "/", Fstype: "apfs"},
		{Device: "devfs", Mountpoint: "/dev", Fstype: "devfs"},
		{Device: "/dev/disk5s6", Mountpoint: "/System/Volumes/VM", Fstype: "apfs"},
		{Device: "/dev/disk5s1", Mountpoint: "/System/Volumes/Data", Fstype: "apfs"},
		{Device: "/dev/disk5s5", Mountpoint: "/Volumes/Recovery", Fstype: "apfs"},
		{Device: "/dev/disk3s1", Mountpoint: "/Volumes/Macintosh HD", Fstype: "apfs"},
		{Device: "/dev/disk3s5", Mountpoint: "/Volumes/Macintosh HD - Data", Fstype: "apfs"},
		{Device: "/dev/disk3s4", Mountpoint: "/Volumes/tmp-mount-8Nbsup", Fstype: "apfs"},
		{Device: "/dev/disk4s1", Mountpoint: "/Volumes/MediaSSD", Fstype: "apfs"},
	}

	got := filterDarwinPartitions(in)
	if len(got) != 3 {
		t.Fatalf("expected 3 deduplicated entries (boot Data + disk3 Data + MediaSSD), got %d: %+v", len(got), got)
	}
	if got[0].Mountpoint != "/System/Volumes/Data" || got[1].Mountpoint != "/Volumes/Macintosh HD - Data" || got[2].Mountpoint != "/Volumes/MediaSSD" {
		t.Fatalf("unexpected darwin filtered mounts: %+v", got)
	}
}

func TestFilterWindowsPartitions(t *testing.T) {
	in := []PartitionCandidate{
		{Device: "C:", Mountpoint: "C:\\", Fstype: "NTFS"},
		{Device: "C:", Mountpoint: "c:\\", Fstype: "NTFS"},
		{Device: "D:", Mountpoint: "D:\\", Fstype: "NTFS"},
		{Device: "E:", Mountpoint: "E:\\", Fstype: "CDFS"},
	}

	got := filterWindowsPartitions(in)
	if len(got) != 2 {
		t.Fatalf("expected 2 fixed Windows drives, got %d: %+v", len(got), got)
	}
}

func TestFilterLinuxPartitionsFnOS(t *testing.T) {
	in := []PartitionCandidate{
		{Device: "efivarfs", Mountpoint: "/sys/firmware/efi/efivars", Fstype: "efivarfs"},
		{Device: "/dev/nvme1n1p2", Mountpoint: "/", Fstype: "ext4"},
		{Device: "/dev/nvme1n1p1", Mountpoint: "/boot/efi", Fstype: "vfat"},
		{Device: "/dev/mapper/trim_vol1", Mountpoint: "/vol1", Fstype: "ext4"},
		{Device: "trim_pool2", Mountpoint: "/vol2", Fstype: "zfs"},
		{Device: "trim_pool3", Mountpoint: "/vol3", Fstype: "zfs"},
		{Device: "trim_pool4", Mountpoint: "/vol4", Fstype: "zfs"},
		{Device: "trim_pool5", Mountpoint: "/vol5", Fstype: "zfs"},
		{Device: "trim_pool6", Mountpoint: "/vol6", Fstype: "zfs"},
		{Device: "trimafs", Mountpoint: "/fs", Fstype: "trimafs"},
		{Device: "1001-1-e9bc7adb:cloud-storage/v1/dav", Mountpoint: "/vol02/1001-1-e9bc7adb", Fstype: "fuse.rclone"},
	}

	got := filterLinuxPartitions(in)
	if len(got) != 7 {
		t.Fatalf("expected 7 physical partitions (/, /vol1..vol6), got %d: %+v", len(got), got)
	}
	wantMounts := []string{"/", "/vol1", "/vol2", "/vol3", "/vol4", "/vol5", "/vol6"}
	for i, want := range wantMounts {
		if got[i].Mountpoint != want {
			t.Fatalf("partition[%d] = %q, want %q", i, got[i].Mountpoint, want)
		}
	}
}
