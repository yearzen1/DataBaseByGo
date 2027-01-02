package bitcask

import (
	"encoding/binary"
	"errors"
)

type RecordHeader struct {
	deleted     bool
	valueLength int64
	key         int64
}

func (h *RecordHeader) Encode() ([]byte, error) {
	b := make([]byte, headerSize)
	if h.deleted {
		b[0] = 1
	} else {
		b[0] = 0
	}
	n, err := binary.Encode(b[1:9], binary.LittleEndian, h.valueLength)
	if err != nil {
		return nil, err
	} else if n != 8 {
		return nil, errors.New("编码不够8字节")
	}
	n, err = binary.Encode(b[9:17], binary.LittleEndian, h.key)
	if err != nil {
		return nil, err
	} else if n != 8 {
		return nil, errors.New("编码不够8字节")
	}
	return b, nil
}

// header decode
func RecordHeaderDecode(b []byte) (*RecordHeader, error) {
	if len(b) != int(headerSize) {
		return nil, errors.New("字节数组长度不为17")
	}

	r := &RecordHeader{}

	if b[0] == 1 {
		r.deleted = true
	} else if b[0] == 0 {
		r.deleted = false
	} else {
		return nil, errors.New("第一个字节不为0或1")
	}

	_, err := binary.Decode(b[1:9], binary.LittleEndian, &(r.valueLength))
	if err != nil {
		return nil, err
	}

	_, err = binary.Decode(b[9:17], binary.LittleEndian, &(r.valueLength))
	if err != nil {
		return nil, err
	}

	return r, nil
}
