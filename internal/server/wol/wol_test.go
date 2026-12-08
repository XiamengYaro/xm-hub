package wol

import (
	"bytes"
	"testing"
)

func TestParseAndMagicPacket(t *testing.T) {
	mac, err := ParseMAC("aa:bb-cc:dd.ee:ff")
	if err != nil {
		t.Fatalf("ParseMAC: %v", err)
	}
	if got := FormatMAC(mac); got != "AA:BB:CC:DD:EE:FF" {
		t.Fatalf("FormatMAC = %q", got)
	}
	if _, err := ParseMAC("invalid"); err == nil {
		t.Fatal("expected error for invalid MAC")
	}

	pkt := BuildMagicPacket(mac)
	if len(pkt) != 102 {
		t.Fatalf("expected 102 bytes, got %d", len(pkt))
	}
	if !bytes.Equal(pkt[:6], []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}) {
		t.Fatalf("unexpected header: %x", pkt[:6])
	}
	for i := 1; i <= 16; i++ {
		chunk := pkt[i*6 : (i+1)*6]
		if !bytes.Equal(chunk, mac[:]) {
			t.Fatalf("chunk %d mismatch: %x", i, chunk)
		}
	}
}
