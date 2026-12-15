package hashindex

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/yearzen1/DataBaseByGo/basicdb"
)

type HashIndexDb struct {
	Hashindex  map[int64]entry
	File       *os.File
	FileOffset int64
}

type data struct {
	kv basicdb.KeyValue
}

type entry struct {
	offset int64
	length int64
}

func (d data) String() string {
	return fmt.Sprintf("%d:%s", d.kv.Key, d.kv.Value)
}

// 追加写入，并将key和偏移量和value长度写入hashindex
func (hashIndexdb *HashIndexDb) Set(kv basicdb.KeyValue) error {
	d := data{kv}
	n, err := hashIndexdb.File.WriteAt([]byte(d.String()+"\n"), hashIndexdb.FileOffset)
	if err != nil {
		return err
	}
	hashIndexdb.Hashindex[d.kv.Key] = entry{hashIndexdb.FileOffset, int64(n)}
	hashIndexdb.FileOffset += int64(n)
	return nil
}

// 读取hash中的key对应的offset,不在的话返回，在的话，根据偏移量读取数据
func (hashIndexdb HashIndexDb) Get(key int64) (string, error) {
	if entry, ok := hashIndexdb.Hashindex[key]; ok == false {
		return "", errors.New("key不存在")
	} else {
		b := make([]byte, entry.length)
		_, err := hashIndexdb.File.ReadAt(b, entry.offset)
		if err != nil && err != io.EOF {
			return "", err
		}
		s := string(b)
		stringSlice := strings.SplitN(s, ":", 2)
		if stringSlice == nil {
			return "", errors.New("key存在，但value格式不对")
		} else {
			return stringSlice[1][:len(stringSlice[1])-1], nil
		}
	}
}

func (hashIndexDb *HashIndexDb) Close() error {
	return hashIndexDb.File.Close()
}

func createHashindex(h *map[int]entry, f *os.File) error {

}

func Open(path string) (*HashIndexDb, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	stat, err := file.Stat()
	if err != nil {
		cerr := file.Close()
		if err != nil {
			return nil, fmt.Errorf("%v,%v", err, cerr)
		}
		return nil, err
	}
	hashindex := make(map[int64]entry)
	// 重建hashindex
	hashIndexdb := HashIndexDb{hashindex, file, stat.Size()}
	return &hashIndexdb, nil
}
