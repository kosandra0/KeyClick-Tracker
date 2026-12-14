//go:build windows

package main

import (
	"encoding/binary"
	"os"
	"testing"
)

// v2.6.2: the .ico written for the shortcuts must be a valid icon file.
func TestWriteLogoICO(t *testing.T) {
	p, err := writeLogoICO(t.TempDir(), "01_Copper_Bronze.png")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	n := int(binary.LittleEndian.Uint16(b[4:]))
	if binary.LittleEndian.Uint16(b[2:]) != 1 || n != len(iconSizes) {
		t.Fatalf("bad icon header: %v", b[:6])
	}
	end := 6 + 16*n
	for i := 0; i < n; i++ {
		e := b[6+16*i:]
		size, off := int(binary.LittleEndian.Uint32(e[8:])), int(binary.LittleEndian.Uint32(e[12:]))
		if off != end || off+size > len(b) || string(b[off+1:off+4]) != "PNG" {
			t.Fatalf("entry %d is wrong: offset %d size %d", i, off, size)
		}
		end = off + size
	}
}
