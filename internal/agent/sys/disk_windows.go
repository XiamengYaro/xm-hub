//go:build windows

package sys

import (
	"context"

	"github.com/shirou/gopsutil/v4/disk"

	"xm-hub/internal/protocol"
)

func collectDisks(ctx context.Context) []protocol.DiskMetric {
	// all=false on Windows enumerates fixed local drives cleanly via GetDriveTypeW
	parts, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		return []protocol.DiskMetric{}
	}

	filtered := filterWindowsPartitions(fromPSPartitions(parts))
	out := make([]protocol.DiskMetric, 0, len(filtered))
	for _, p := range filtered {
		usage, err := disk.UsageWithContext(ctx, p.Mountpoint)
		if err != nil || usage == nil || usage.Total == 0 {
			continue
		}
		out = append(out, protocol.DiskMetric{
			Mount:      p.Mountpoint,
			Device:     p.Device,
			FSType:     p.Fstype,
			UsedBytes:  usage.Used,
			TotalBytes: usage.Total,
			UsedPct:    round2(clampPct(usage.UsedPercent)),
		})
	}
	return out
}
