package bitcask

import (
	"os"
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

func open(dir string) (*HashIndexDb, error) {
	os.OpenRoot()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

}
