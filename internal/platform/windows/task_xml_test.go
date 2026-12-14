package windows

import (
	"bytes"
	"encoding/binary"
	"testing"
	"unicode/utf16"
)

func TestDecodeTaskXML(t *testing.T) {
	const source = "<Task>ahko</Task>"
	for name, order := range map[string]binary.ByteOrder{
		"little-endian": binary.LittleEndian,
		"big-endian":    binary.BigEndian,
	} {
		t.Run(name, func(t *testing.T) {
			data := make([]byte, 2, 2+len(source)*2)
			if order == binary.LittleEndian {
				data[0], data[1] = 0xff, 0xfe
			} else {
				data[0], data[1] = 0xfe, 0xff
			}
			for _, unit := range utf16.Encode([]rune(source)) {
				var encoded [2]byte
				order.PutUint16(encoded[:], unit)
				data = append(data, encoded[:]...)
			}
			got, err := decodeTaskXML(data)
			if err != nil || !bytes.Equal(got, []byte(source)) {
				t.Fatalf("decodeTaskXML() = %q, %v; want %q", got, err, source)
			}
		})
	}
	got, err := decodeTaskXML([]byte("\xef\xbb\xbf" + source))
	if err != nil || !bytes.Equal(got, []byte(source)) {
		t.Fatalf("UTF-8 BOM decode = %q, %v; want %q", got, err, source)
	}
	got, err = decodeTaskXML([]byte(`<?xml version="1.0" encoding="UTF-16"?>` + source))
	if err != nil || string(got) != source {
		t.Fatalf("scheduler encoding declaration: got %q, %v", got, err)
	}
	if _, err := decodeTaskXML([]byte{0xff, 0xfe, '<'}); err == nil {
		t.Fatal("odd UTF-16 input accepted")
	}
}
