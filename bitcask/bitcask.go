package bitcask

import (
	"fmt"
	"os"
	"path/filepath"
)

type record struct {
	deleted     bool
	valueLength int64
	key         int64
	value       string
}

// 17byte + x byte

type entry struct {
	segment uint
	offset  int64
	length  int64
}

type HashIndexDb struct {
	dir              string
	segments         []*os.File
	hashMap          map[int64]entry
	maxSegmentLength uint64
}

const maxSegmentLength uint64 = 64000 //byte
const maxSegmentID = 999999           //创建seg时，进行判断，如果大于这个数，就返回error，超过上限

func makeHashMap(h *HashIndexDb) error {
	b := make([]byte, 17)
	offset := uint64(0)
	for _, v := range h.segments {
		for {
			n, err := v.ReadAt(b, int64(offset))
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
		file, err := os.Create(filepath.Join(dir, fmt.Sprintf("%06d.seg", 1)))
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
	return hashIndexDb, nil
}

func (h HashIndexDb) Close() error {

}
