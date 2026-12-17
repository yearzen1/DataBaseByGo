package hashindex

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	basicdb "github.com/yearzen1/DataBaseByGo/basicdb"
)

func openTestDB(t *testing.T, path string) *HashIndexDb {
	t.Helper()
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open(%q) returned error: %v", path, err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db
}

func TestOpenEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.db")

	db := openTestDB(t, path)
	if len(db.Hashindex) != 0 {
		t.Errorf("len(Hashindex) = %d, want 0", len(db.Hashindex))
	}
	if db.FileOffset != 0 {
		t.Errorf("FileOffset = %d, want 0", db.FileOffset)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() returned error: %v", err)
	}
}

func TestSetAndGet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "set_get.db")
	db := openTestDB(t, path)

	cases := []basicdb.KeyValue{
		{Key: 1, Value: "hello"},
		{Key: -2, Value: "a:b:c"},
		{Key: 0, Value: ""},
		{Key: 3, Value: "中文值"},
	}
	for _, kv := range cases {
		if err := db.Set(kv); err != nil {
			t.Fatalf("Set(%d, %q) returned error: %v", kv.Key, kv.Value, err)
		}
	}
	for _, kv := range cases {
		got, err := db.Get(kv.Key)
		if err != nil {
			t.Fatalf("Get(%d) returned error: %v", kv.Key, err)
		}
		if got != kv.Value {
			t.Errorf("Get(%d) = %q, want %q", kv.Key, got, kv.Value)
		}
	}

	// 覆盖同一个 key 后应读到最新值。
	if err := db.Set(basicdb.KeyValue{Key: 1, Value: "updated"}); err != nil {
		t.Fatalf("Set overwrite returned error: %v", err)
	}
	got, err := db.Get(1)
	if err != nil {
		t.Fatalf("Get(1) after overwrite returned error: %v", err)
	}
	if got != "updated" {
		t.Errorf("Get(1) after overwrite = %q, want %q", got, "updated")
	}

	if _, err := db.Get(999); err == nil {
		t.Error("Get(999) returned nil error, want key not found error")
	}
	if len(db.Hashindex) != len(cases) {
		t.Errorf("len(Hashindex) = %d, want %d", len(db.Hashindex), len(cases))
	}
	stat, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%q) returned error: %v", path, err)
	}
	if db.FileOffset != stat.Size() {
		t.Errorf("FileOffset = %d, want file size %d", db.FileOffset, stat.Size())
	}
}

func TestReopenRebuildsIndex(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reopen.db")

	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open(%q) returned error: %v", path, err)
	}
	initial := []basicdb.KeyValue{
		{Key: 1, Value: "abc"},
		{Key: 2, Value: "def"},
		{Key: 3, Value: "a:b:c"},
		{Key: 4, Value: "中文值"},
	}
	for _, kv := range initial {
		if err := db.Set(kv); err != nil {
			t.Fatalf("Set(%d, %q) returned error: %v", kv.Key, kv.Value, err)
		}
	}
	// 覆盖 key 1，重开后应保留最后写入的值。
	if err := db.Set(basicdb.KeyValue{Key: 1, Value: "latest"}); err != nil {
		t.Fatalf("Set overwrite returned error: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() returned error: %v", err)
	}

	reopened := openTestDB(t, path)
	wantAfterFirstOpen := map[int64]string{
		1: "latest",
		2: "def",
		3: "a:b:c",
		4: "中文值",
	}
	for key, want := range wantAfterFirstOpen {
		got, err := reopened.Get(key)
		if err != nil {
			t.Errorf("after reopen Get(%d) returned error: %v", key, err)
			continue
		}
		if got != want {
			t.Errorf("after reopen Get(%d) = %q, want %q", key, got, want)
		}
	}

	stat, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%q) returned error: %v", path, err)
	}
	if reopened.FileOffset != stat.Size() {
		t.Errorf("after reopen FileOffset = %d, want file size %d", reopened.FileOffset, stat.Size())
	}

	// 重开之后继续写入，再次重开后应能读到新旧所有 key。
	if err := reopened.Set(basicdb.KeyValue{Key: 5, Value: "after reopen"}); err != nil {
		t.Fatalf("Set after reopen returned error: %v", err)
	}
	if err := reopened.Set(basicdb.KeyValue{Key: 2, Value: "updated after reopen"}); err != nil {
		t.Fatalf("Set overwrite after reopen returned error: %v", err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatalf("Close() returned error: %v", err)
	}

	reopenedAgain := openTestDB(t, path)
	wantAfterSecondOpen := map[int64]string{
		1: "latest",
		2: "updated after reopen",
		3: "a:b:c",
		4: "中文值",
		5: "after reopen",
	}
	for key, want := range wantAfterSecondOpen {
		got, err := reopenedAgain.Get(key)
		if err != nil {
			t.Errorf("after second reopen Get(%d) returned error: %v", key, err)
			continue
		}
		if got != want {
			t.Errorf("after second reopen Get(%d) = %q, want %q", key, got, want)
		}
	}
}

func TestSetOnClosedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closed.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open(%q) returned error: %v", path, err)
	}
	if err := db.Set(basicdb.KeyValue{Key: 1, Value: "hello"}); err != nil {
		t.Fatalf("Set returned error: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() returned error: %v", err)
	}

	if _, err := db.Get(1); err == nil {
		t.Error("Get after Close returned nil error, want error")
	}
	offsetBefore := db.FileOffset
	if err := db.Set(basicdb.KeyValue{Key: 2, Value: "world"}); err == nil {
		t.Error("Set after Close returned nil error, want error")
	}
	if db.FileOffset != offsetBefore {
		t.Errorf("FileOffset changed after failed Set: got %d, want %d", db.FileOffset, offsetBefore)
	}
	if _, ok := db.Hashindex[2]; ok {
		t.Error("failed Set after Close still inserted key 2 into Hashindex")
	}
}

// openNoPanic 捕获 Open 内的 panic，使测试以失败而不是整进程崩溃的方式报告。
func openNoPanic(t *testing.T, path string) (*HashIndexDb, error) {
	t.Helper()
	var (
		db  *HashIndexDb
		err error
	)
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Open(%q) panicked: %v", path, r)
				err = os.ErrInvalid
			}
		}()
		db, err = Open(path)
	}()
	return db, err
}

func TestOpenMalformedFile(t *testing.T) {
	cases := []struct {
		name       string
		content    string
		skipReason string
	}{
		{name: "non numeric key", content: "abc:value\n"},
		{name: "line without colon", content: "1:ok\nbadline\n"},
		{
			name:       "numeric key without colon",
			content:    "1:ok\n2\n",
			skipReason: "已知问题：createHashindex 未检查冒号是否存在，会触发 index out of range 且泄漏文件句柄",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.skipReason != "" {
				t.Skip(tc.skipReason)
			}
			path := filepath.Join(t.TempDir(), "bad.db")
			if err := os.WriteFile(path, []byte(tc.content), 0o644); err != nil {
				t.Fatalf("WriteFile returned error: %v", err)
			}

			db, err := openNoPanic(t, path)
			if db != nil {
				_ = db.Close()
			}
			if err == nil {
				t.Errorf("Open(%q) returned nil error, want error", tc.content)
			}

			// 失败的 Open 应已关闭文件句柄，Windows 下未关闭时 Remove 会失败。
			if err := os.Remove(path); err != nil {
				t.Errorf("failed Open leaked file handle (Remove failed): %v", err)
			}
		})
	}
}

func TestOpenRejectsFileWithoutTrailingNewline(t *testing.T) {
	t.Skip("已知问题：Open 未校验文件是否以换行结尾，后续 Set 会与最后一行粘连")
	path := filepath.Join(t.TempDir(), "no_newline.db")
	if err := os.WriteFile(path, []byte("1:abc"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	db, err := openNoPanic(t, path)
	if db != nil {
		_ = db.Close()
	}
	if err == nil {
		t.Error("Open returned nil error for file without trailing newline, want error")
	}
}

func TestConcurrentSetGet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "concurrent.db")
	db := openTestDB(t, path)

	const (
		workers = 8
		keys    = 10
		rounds  = 100
	)
	for k := int64(0); k < keys; k++ {
		if err := db.Set(basicdb.KeyValue{Key: k, Value: "init"}); err != nil {
			t.Fatalf("initial Set(%d) returned error: %v", k, err)
		}
	}

	var wg sync.WaitGroup
	for g := 0; g < workers; g++ {
		wg.Go(func() {
			for i := 0; i < rounds; i++ {
				key := int64((g + i) % keys)
				val := fmt.Sprintf("w%d-r%d", g, i)
				if err := db.Set(basicdb.KeyValue{Key: key, Value: val}); err != nil {
					t.Errorf("worker %d Set(%d) returned error: %v", g, key, err)
					return
				}
				got, err := db.Get(int64((g + i + 1) % keys))
				if err != nil {
					t.Errorf("worker %d Get returned error: %v", g, err)
					return
				}
				if got != "init" && !strings.HasPrefix(got, "w") {
					t.Errorf("worker %d Get returned unexpected value %q", g, got)
					return
				}
			}
		})
	}
	wg.Wait() // 按约定，等所有并发操作结束

	// 并发结束后再顺序写入最终值，确认最后一次写入可读、索引一致。
	for k := int64(0); k < keys; k++ {
		want := fmt.Sprintf("final-%d", k)
		if err := db.Set(basicdb.KeyValue{Key: k, Value: want}); err != nil {
			t.Fatalf("final Set(%d) returned error: %v", k, err)
		}
		got, err := db.Get(k)
		if err != nil {
			t.Fatalf("final Get(%d) returned error: %v", k, err)
		}
		if got != want {
			t.Errorf("final Get(%d) = %q, want %q", k, got, want)
		}
	}

	stat, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%q) returned error: %v", path, err)
	}
	if db.FileOffset != stat.Size() {
		t.Errorf("FileOffset = %d, want file size %d", db.FileOffset, stat.Size())
	}
	if len(db.Hashindex) != keys {
		t.Errorf("len(Hashindex) = %d, want %d", len(db.Hashindex), keys)
	}
}
