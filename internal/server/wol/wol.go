package wol

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"strings"
)

// ParseMAC normalizes aa:bb:cc:dd:ee:ff or aa-bb-cc-dd-ee-ff or aabbccddeeff into 6 bytes.
func ParseMAC(raw string) ([6]byte, error) {
	var out [6]byte
	cleaned := strings.NewReplacer(":", "", "-", "", ".", "", " ", "").Replace(strings.TrimSpace(raw))
	if len(cleaned) != 12 {
		return out, fmt.Errorf("invalid MAC address: %q", raw)
	}
	b, err := hex.DecodeString(cleaned)
	if err != nil || len(b) != 6 {
		return out, fmt.Errorf("invalid MAC address: %q", raw)
	}
	copy(out[:], b)
	return out, nil
}

// FormatMAC returns uppercase colon-separated MAC address.
func FormatMAC(mac [6]byte) string {
	return fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", mac[0], mac[1], mac[2], mac[3], mac[4], mac[5])
}

// BuildMagicPacket constructs a standard 102-byte Wake-on-LAN magic packet.
func BuildMagicPacket(mac [6]byte) []byte {
	pkt := make([]byte, 102)
	for i := 0; i < 6; i++ {
		pkt[i] = 0xFF
	}
	for i := 1; i <= 16; i++ {
		copy(pkt[i*6:(i+1)*6], mac[:])
	}
	return pkt
}

// SendMagicPacket broadcasts a Wake-on-LAN magic packet over UDP.
func SendMagicPacket(macAddr, broadcastIP string, port int) error {
	mac, err := ParseMAC(macAddr)
	if err != nil {
		return err
	}
	if strings.TrimSpace(broadcastIP) == "" {
		broadcastIP = "255.255.255.255"
	}
	if port <= 0 || port > 65535 {
		port = 9
	}
	ip := net.ParseIP(strings.TrimSpace(broadcastIP))
	if ip == nil {
		return errors.New("invalid broadcast IP")
	}

	pkt := BuildMagicPacket(mac)
	conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: ip, Port: port})
	if err != nil {
		return fmt.Errorf("dial udp: %w", err)
	}
	defer conn.Close()

	n, err := conn.Write(pkt)
	if err != nil {
		return fmt.Errorf("send magic packet: %w", err)
	}
	if n != len(pkt) {
		return fmt.Errorf("short write: %d != %d", n, len(pkt))
	}
	return nil
}
