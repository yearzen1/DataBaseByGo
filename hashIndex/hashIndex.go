package hashindex

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/yearzen1/DataBaseByGo/basicdb"
)

const tombStoneValue = "\\xyb\\"

type HashIndexDb struct {
	Hashindex  map[int64]entry
	File       *os.File
	FileOffset int64
	rwmutex    *sync.RWMutex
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

func (hashIndexdb *HashIndexDb) write(kv basicdb.KeyValue) error {
	d := data{kv}
	n, err := hashIndexdb.File.WriteAt([]byte(d.String()+"\n"), hashIndexdb.FileOffset)
	if err != nil {
		return err
	}
	hashIndexdb.Hashindex[d.kv.Key] = entry{hashIndexdb.FileOffset, int64(n) - 1}
	hashIndexdb.FileOffset += int64(n)
	return nil
}

// 追加写入，并将key和偏移量和value长度写入hashindex
func (hashIndexdb *HashIndexDb) Set(kv basicdb.KeyValue) error {
	hashIndexdb.rwmutex.Lock()
	defer hashIndexdb.rwmutex.Unlock()
	if kv.Value == tombStoneValue {
		return fmt.Errorf("value不能是哨兵值: %v", tombStoneValue)
	}
	return hashIndexdb.write(kv)
}

// 读取hash中的key对应的offset,不在的话返回，在的话，根据偏移量读取数据
func (hashIndexdb *HashIndexDb) Get(key int64) (string, error) {
	hashIndexdb.rwmutex.RLock()
	entry, ok := hashIndexdb.Hashindex[key]
	hashIndexdb.rwmutex.RUnlock()
	if ok == false {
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
			return stringSlice[1], nil
		}
	}
}

func (hashIndexDb *HashIndexDb) Close() error {
	return hashIndexDb.File.Close()
}

func createHashindex(h map[int64]entry, f *os.File) error {
	scan := bufio.NewScanner(f)
	offset := int64(0)
	for scan.Scan() {
		line := scan.Text()
		stringSlice := strings.SplitN(line, ":", 2)
		if len(stringSlice) != 2 {
			return errors.New("key value格式不对，缺少:")
		}
		key, err := strconv.Atoi(stringSlice[0])
		if err != nil {
			return err
		}
		e := entry{offset, int64(len(stringSlice[0])+len(stringSlice[1])) + 1}
		if stringSlice[1] == tombStoneValue {
			delete(h, int64(key))
		} else {
			h[int64(key)] = e
		}
		offset += e.length + 1
	}
	return scan.Err()
}

func (h *HashIndexDb) Delete(key int64) error {
	h.rwmutex.Lock()
	defer h.rwmutex.Unlock()
	if _, ok := h.Hashindex[key]; ok == false {
		return nil
	} else {
		err := h.write(basicdb.KeyValue{Key: key, Value: tombStoneValue})
		if err == nil {
			delete(h.Hashindex, key)
		}
		return err
	}
}

func Open(path string) (*HashIndexDb, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			file.Close()
		}
	}()
	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}
	hashindex := make(map[int64]entry)
	// 重建hashindex
	err = createHashindex(hashindex, file)
	if err != nil {
		return nil, err
	}
	hashIndexdb := HashIndexDb{hashindex, file, stat.Size(), new(sync.RWMutex)}
	return &hashIndexdb, nil
}
