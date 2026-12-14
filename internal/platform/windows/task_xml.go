package windows

import (
	"bytes"
	"encoding/binary"
	"errors"
	"unicode/utf16"
	"unicode/utf8"
)

var errInvalidTaskXML = errors.New("invalid Task Scheduler XML encoding")

func decodeTaskXML(data []byte) ([]byte, error) {
	if len(data) >= 2 {
		order := binary.ByteOrder(nil)
		switch {
		case data[0] == 0xff && data[1] == 0xfe:
			order, data = binary.LittleEndian, data[2:]
		case data[0] == 0xfe && data[1] == 0xff:
			order, data = binary.BigEndian, data[2:]
		case data[0] == '<' && data[1] == 0:
			order = binary.LittleEndian
		case data[0] == 0 && data[1] == '<':
			order = binary.BigEndian
		}
		if order != nil {
			if len(data)%2 != 0 {
				return nil, errInvalidTaskXML
			}
			units := make([]uint16, len(data)/2)
			for i := range units {
				units[i] = order.Uint16(data[i*2:])
			}
			data = []byte(string(utf16.Decode(units)))
		}
	}
	if len(data) >= 3 && data[0] == 0xef && data[1] == 0xbb && data[2] == 0xbf {
		data = data[3:]
	}
	if !utf8.Valid(data) {
		return nil, errInvalidTaskXML
	}
	// schtasks can retain a UTF-16 declaration even for UTF-8 output.
	if bytes.HasPrefix(data, []byte("<?xml ")) {
		if _, body, ok := bytes.Cut(data, []byte("?>")); ok {
			return body, nil
		}
	}
	return data, nil
}
