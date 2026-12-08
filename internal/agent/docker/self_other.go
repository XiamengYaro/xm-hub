//go:build !linux

package docker

func detectSelfContainerID() string {
	return ""
}
