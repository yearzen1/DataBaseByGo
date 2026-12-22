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

type entry struct {
	offset int64
	length int64
}

type HashIndexDb struct {
	dir              string
	segments         []*os.File
	hashMap          map[int64]entry
	maxSegmentLength uint64
}

const maxSegmentLength uint64 = 64000 //byte
const maxSegmentID = 999999           //创建seg时，进行判断，如果大于这个数，就返回error，超过上限
func open(dir string) (*HashIndexDb, error) {
	hashIndexDb := &HashIndexDb{dir, make([]*os.File, 0, 64), make(map[int64]entry), maxSegmentLength}
	segments, err := filepath.Glob(filepath.Join(dir, "*.seg"))
	if err != nil {
		return hashIndexDb, err
	}
	if len(segments) == 0 {
		file, err := os.Create(filepath.Join(dir, fmt.Sprintf("%06d", 1)))
		if err != nil {
			return hashIndexDb, err
		}
		hashIndexDb.segments = append(hashIndexDb.segments, file)
		return hashIndexDb, nil
	}
	for _, v := range segments {
		open
	}
}
