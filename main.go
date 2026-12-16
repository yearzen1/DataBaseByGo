package main

import (
	"fmt"
	"os"
	"path/filepath"

	basicdb "github.com/yearzen1/DataBaseByGo/basicdb"
	hashindex "github.com/yearzen1/DataBaseByGo/hashIndex"
)

const path string = "db.txt"

func main() {
	basicDBDemo()
	if err := hashIndexDemo(); err != nil {
		fmt.Println("hashIndex 演示出错:", err)
	}
}

func basicDBDemo() {
	fmt.Println("=== basicdb 演示 ===")
	kv := basicdb.KeyValue{Key: 1, Value: "nothing"}
	if err := kv.Set(path); err != nil {
		fmt.Println(err)
	}
	kv = basicdb.KeyValue{Key: 1, Value: "something"}
	if err := kv.Set(path); err != nil {
		fmt.Println(err)
	}
	if str, isfind, err := kv.Get(path, 1); err != nil {
		fmt.Println(err)
	} else if isfind {
		fmt.Println(str)
	}
}

func hashIndexDemo() error {
	dir, err := os.MkdirTemp("", "hashindex-demo-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	demoPath := filepath.Join(dir, "demo.db")
	db, err := hashindex.Open(demoPath)
	if err != nil {
		return err
	}
	defer func() {
		_ = db.Close()
	}()

	fmt.Println("\n=== hashIndex 演示 ===")
	fmt.Println("1. 写入数据（重复写入 key 1 会覆盖旧值）")
	values := []basicdb.KeyValue{
		{Key: 1, Value: "nothing"},
		{Key: 2, Value: "something"},
		{Key: 1, Value: "updated"},
		{Key: 3, Value: "a:b:c"},
		{Key: 4, Value: "中文值"},
	}
	for _, kv := range values {
		if err := db.Set(kv); err != nil {
			return err
		}
		fmt.Printf("   Set(%d, %q)\n", kv.Key, kv.Value)
	}
	fmt.Printf("   索引条目数: %d，FileOffset: %d\n", len(db.Hashindex), db.FileOffset)

	fmt.Println("2. 读取数据")
	for _, key := range []int64{1, 2, 3, 4} {
		value, err := db.Get(key)
		if err != nil {
			return err
		}
		fmt.Printf("   Get(%d) = %q\n", key, value)
	}
	if _, err := db.Get(99); err != nil {
		fmt.Printf("   Get(99) 返回错误: %v\n", err)
	}

	if err := db.Close(); err != nil {
		return err
	}
	fmt.Println("3. 关闭文件: ok")

	content, err := os.ReadFile(demoPath)
	if err != nil {
		return err
	}
	fmt.Printf("4. 文件内容:\n%s", content)
	return nil
}
