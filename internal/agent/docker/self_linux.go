//go:build linux

package docker

import (
	"os"
	"regexp"
	"strings"
)

var containerIDRegex = regexp.MustCompile(`([a-f0-9]{64})`)

// detectSelfContainerID tries to determine if the current process is running inside a Docker container.
func detectSelfContainerID() string {
	for _, path := range []string{"/proc/self/mountinfo", "/proc/self/cgroup"} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			if strings.Contains(line, "docker") || strings.Contains(line, "containers") || strings.Contains(line, "containerd") {
				if m := containerIDRegex.FindStringSubmatch(line); len(m) == 2 {
					return m[1]
				}
			}
		}
	}

	// Fallback: inside Docker without explicit hostname override, HOSTNAME is the 12-char short ID
	if _, err := os.Stat("/.dockerenv"); err == nil {
		if h, err := os.Hostname(); err == nil && len(h) == 12 {
			return h
		}
	}
	return ""
}
