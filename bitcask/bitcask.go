package bitcask

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type entry struct {
	segmentIndex uint32
	offset       int64
	length       int64
}

type HashIndexDb struct {
	dir              string
	segments         []*os.File
	hashMap          map[int64]entry
	maxSegmentLength uint64
}

const headerSize uint = 17
const maxSegmentLength uint64 = 64000 //byte
const maxSegmentID = 999999           //创建seg时，进行判断，如果大于这个数，就返回error，超过上限

func makeHashMap(h *HashIndexDb) error {
	b := make([]byte, 17)
	offset := uint64(0)
	for i, v := range h.segments {
		for {
			_, err := v.ReadAt(b, int64(offset))
			if err != nil && err != io.EOF {
				return err
			} else if err == io.EOF {
				break
			}

			r, err := RecordHeaderDecode(b)
			if err != nil {
				return err
			}

			if r.deleted {
				_, ok := h.hashMap[r.key]
				if ok {
					delete(h.hashMap, r.key)
				}
			} else {
				entry := entry{uint32(i), int64(offset) + 17, r.valueLength}
				h.hashMap[r.key] = entry
			}

			offset = offset + 17 + uint64(r.valueLength)
		}
	}
	return nil
}

func Open(dir string) (*HashIndexDb, error) {
	hashIndexDb := &HashIndexDb{
		dir,
		make([]*os.File, 0, 64),
		make(map[int64]entry),
		maxSegmentLength,
	}
	segments, err := filepath.Glob(filepath.Join(dir, "*.seg"))
	if err != nil {
		return hashIndexDb, err
	}
	if len(segments) == 0 {
		file, err := os.Create(filepath.Join(dir, fmt.Sprintf("%06d.seg", 0)))
		if err != nil {
			return hashIndexDb, err
		}
		hashIndexDb.segments = append(hashIndexDb.segments, file)
		return hashIndexDb, nil
	}
	for _, v := range segments {
		file, err := os.OpenFile(v, os.O_RDWR, 0o644)
		if err != nil {
			for _, v := range hashIndexDb.segments {
				v.Close()
			}
			return hashIndexDb, err
		}
		hashIndexDb.segments = append(hashIndexDb.segments, file)
	}
	// 还有重建哈希表
	err = makeHashMap(hashIndexDb)
	if err != nil {
		for _, v := range hashIndexDb.segments {
			v.Close()
		}
		return hashIndexDb, err
	}
	return hashIndexDb, nil
}

func findSegmentFIleName(segmentIndex uint32) string {
	return fmt.Sprintf("%06d.seg", segmentIndex)
}

func (h *HashIndexDb) Close() error {
	var errs []error
	for _, v := range h.segments {
		errs = append(errs, v.Close())
	}
	return errors.Join(errs...)
}

func (h *HashIndexDb) Write(key int64, value string) error {
	rh := RecordHeader{false, int64(len(value)), key}
	r := Record{rh, value}
}
