//go:build darwin

package sys

import (
	"context"

	"github.com/shirou/gopsutil/v4/disk"

	"xm-hub/internal/protocol"
)

func collectDisks(ctx context.Context) []protocol.DiskMetric {
	parts, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		return []protocol.DiskMetric{}
	}

	filtered := filterDarwinPartitions(fromPSPartitions(parts))
	out := make([]protocol.DiskMetric, 0, len(filtered))
	for _, p := range filtered {
		usage, err := disk.UsageWithContext(ctx, p.Mountpoint)
		if err != nil || usage == nil || usage.Total == 0 {
			continue
		}
		displayMount := p.Mountpoint
		if displayMount == "/System/Volumes/Data" || displayMount == "/" {
			displayMount = "Macintosh HD"
		}
		out = append(out, protocol.DiskMetric{
			Mount:      displayMount,
			Device:     p.Device,
			FSType:     p.Fstype,
			UsedBytes:  usage.Used,
			TotalBytes: usage.Total,
			UsedPct:    round2(clampPct(usage.UsedPercent)),
		})
	}
	return out
}
