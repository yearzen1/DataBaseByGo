package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	basicdb "github.com/yearzen1/DataBaseByGo/basicdb"
	hashindex "github.com/yearzen1/DataBaseByGo/hashIndex"
)

const path string = "db.txt"

func main() {
	basicDBDemo()
	if err := hashIndexDemo(); err != nil {
		fmt.Println("hashIndex 演示出错:", err)
	}
	if err := concurrencyDemo(); err != nil {
		fmt.Println("并发耗时对比出错:", err)
	}
	if err := complexityDemo(); err != nil {
		fmt.Println("时间复杂度对比出错:", err)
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

	fmt.Println("3. 删除数据（追加墓碑记录，不修改旧记录）")
	if err := db.Delete(2); err != nil {
		return err
	}
	fmt.Printf("   Delete(2) 后索引条目数: %d，FileOffset: %d\n", len(db.Hashindex), db.FileOffset)
	if _, err := db.Get(2); err != nil {
		fmt.Printf("   Get(2) 返回错误: %v\n", err)
	}
	value, err := db.Get(1)
	if err != nil {
		return err
	}
	fmt.Printf("   Get(1) = %q（其他 key 不受影响）\n", value)

	if err := db.Close(); err != nil {
		return err
	}
	fmt.Println("4. 关闭文件: ok")

	fmt.Println("5. 重新打开验证墓碑回放")
	reopened, err := hashindex.Open(demoPath)
	if err != nil {
		return err
	}
	if _, err := reopened.Get(2); err != nil {
		fmt.Printf("   重开后 Get(2) 返回错误: %v\n", err)
	}
	value, err = reopened.Get(1)
	if err != nil {
		return err
	}
	fmt.Printf("   重开后 Get(1) = %q\n", value)
	if err := reopened.Close(); err != nil {
		return err
	}

	content, err := os.ReadFile(demoPath)
	if err != nil {
		return err
	}
	fmt.Printf("6. 文件内容（key 2 的墓碑行仍在日志中）:\n%s", content)
	return nil
}

// concurrencyDemo 对比“单 goroutine 串行”和“多 goroutine 并发”执行同样数量操作的总耗时。
// 分三种负载观察瓶颈：
//   - 混合：每次 Set 后立刻 Get
//   - 只写：只调用 Set
//   - 只读：预先准备好数据后只调用 Get
//
// 每个场景使用独立的数据库，所有操作的 key 互不重复，保证操作数和工作量一致。
func concurrencyDemo() error {
	const (
		ops     = 2000
		workers = 8
	)

	dir, err := os.MkdirTemp("", "hashindex-concurrent-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	// timeIt 执行 op 共 ops 次；concurrent=true 时均分给 workers 个 goroutine。
	timeIt := func(concurrent bool, op func(i int) error) (time.Duration, error) {
		start := time.Now()
		if !concurrent {
			for i := 0; i < ops; i++ {
				if err := op(i); err != nil {
					return 0, err
				}
			}
			return time.Since(start), nil
		}

		var wg sync.WaitGroup
		errCh := make(chan error, workers)
		per := ops / workers
		for w := 0; w < workers; w++ {
			from := w * per
			to := from + per
			if w == workers-1 {
				to = ops
			}
			wg.Go(func() {
				for i := from; i < to; i++ {
					if err := op(i); err != nil {
						errCh <- err
						return
					}
				}
			})
		}
		wg.Wait()
		close(errCh)
		for err := range errCh {
			return 0, err
		}
		return time.Since(start), nil
	}

	type workload struct {
		name  string
		setup func(db *hashindex.HashIndexDb) error
		op    func(db *hashindex.HashIndexDb, i int) error
	}

	writeOp := func(db *hashindex.HashIndexDb, i int) error {
		return db.Set(basicdb.KeyValue{Key: int64(i), Value: fmt.Sprintf("value-%d", i)})
	}
	populate := func(db *hashindex.HashIndexDb) error {
		for i := 0; i < ops; i++ {
			if err := writeOp(db, i); err != nil {
				return err
			}
		}
		return nil
	}

	workloads := []workload{
		{
			name: "混合(Set+Get)",
			op: func(db *hashindex.HashIndexDb, i int) error {
				key := int64(i)
				val := fmt.Sprintf("value-%d", i)
				if err := db.Set(basicdb.KeyValue{Key: key, Value: val}); err != nil {
					return err
				}
				got, err := db.Get(key)
				if err != nil {
					return err
				}
				if got != val {
					return fmt.Errorf("Get(%d) = %q, want %q", key, got, val)
				}
				return nil
			},
		},
		{
			name: "只写(Set)",
			op:   writeOp,
		},
		{
			name:  "只读(Get)",
			setup: populate,
			op: func(db *hashindex.HashIndexDb, i int) error {
				got, err := db.Get(int64(i))
				if err != nil {
					return err
				}
				want := fmt.Sprintf("value-%d", i)
				if got != want {
					return fmt.Errorf("Get(%d) = %q, want %q", int64(i), got, want)
				}
				return nil
			},
		},
	}

	fmt.Println("\n=== 并发 vs 串行耗时对比 ===")
	fmt.Printf("操作数: 每个场景 %d 次操作，并发 worker: %d\n", ops, workers)
	fmt.Printf("%-16s %10s %10s %9s %12s %12s\n", "负载", "串行", "并发", "加速比", "串行 ops/s", "并发 ops/s")

	for wi, wl := range workloads {
		run := func(concurrent bool) (time.Duration, error) {
			mode := "sequential"
			if concurrent {
				mode = "concurrent"
			}
			db, err := hashindex.Open(filepath.Join(dir, fmt.Sprintf("w%d-%s.db", wi, mode)))
			if err != nil {
				return 0, err
			}
			defer func() { _ = db.Close() }()
			if wl.setup != nil {
				if err := wl.setup(db); err != nil {
					return 0, err
				}
			}
			return timeIt(concurrent, func(i int) error { return wl.op(db, i) })
		}

		seqDur, err := run(false)
		if err != nil {
			return fmt.Errorf("%s 串行执行: %w", wl.name, err)
		}
		concDur, err := run(true)
		if err != nil {
			return fmt.Errorf("%s 并发执行: %w", wl.name, err)
		}
		fmt.Printf("%-16s %10v %10v %8.2fx %12.0f %12.0f\n",
			wl.name, seqDur, concDur, float64(seqDur)/float64(concDur),
			float64(ops)/seqDur.Seconds(), float64(ops)/concDur.Seconds())
	}

	fmt.Println("说明: 只写的 Set 争抢同一把写锁，并发只会更慢；只读虽然共享读锁可并行，但单次操作极短、数据又在系统缓存里，")
	fmt.Println("      加锁与调度开销可能超过并行收益，实测也不一定更快。并发要跑赢串行，瓶颈必须在可并行的部分。")
	return nil
}

// complexityDemo 用不同数据规模实测 basicdb 与 hashIndex 的 Set/Get 平均耗时，
// 展示两套实现的复杂度差异：
//   - basicdb: Set O(1)（追加写），Get O(n)（每次打开文件并扫描全部记录）
//   - hashIndex: Set O(1)（追加写 + 更新内存索引），Get O(1)（哈希表定位 + 单次 ReadAt）
func complexityDemo() error {
	const (
		basicIters = 100
		hashIters  = 1000
	)
	sizes := []int{1000, 10000, 100000}

	dir, err := os.MkdirTemp("", "complexity-demo-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	measure := func(iters int, fn func(i int) error) (time.Duration, error) {
		start := time.Now()
		for i := 0; i < iters; i++ {
			if err := fn(i); err != nil {
				return 0, err
			}
		}
		return time.Since(start) / time.Duration(iters), nil
	}

	fmt.Println("\n=== basicdb vs hashIndex 时间复杂度对比 ===")
	fmt.Printf("每个规模预先写入 N 条数据（不计时）；basicdb 计时 %d 次、hashIndex 计时 %d 次，取平均\n", basicIters, hashIters)
	fmt.Printf("%-8s %14s %14s %14s %14s\n", "规模 N", "basicdb Set", "basicdb Get", "hashIndex Set", "hashIndex Get")
	fmt.Printf("%-8s %14s %14s %14s %14s\n", "", "(ns/op)", "(ns/op)", "(ns/op)", "(ns/op)")

	for _, n := range sizes {
		// 按两者共同的日志格式 key:value\n 一次性生成文件，避免准备阶段上万次
		// 文件开关耗时干扰计时；hashIndex 再通过 Open 重建内存索引（不计时）。
		var sb strings.Builder
		for i := 0; i < n; i++ {
			fmt.Fprintf(&sb, "%d:value-%d\n", i, i)
		}
		content := []byte(sb.String())

		basicPath := filepath.Join(dir, fmt.Sprintf("basic-%d.db", n))
		if err := os.WriteFile(basicPath, content, 0o644); err != nil {
			return err
		}

		basicSet, err := measure(basicIters, func(i int) error {
			key := n + i
			return basicdb.KeyValue{Key: int64(key), Value: fmt.Sprintf("value-%d", key)}.Set(basicPath)
		})
		if err != nil {
			return fmt.Errorf("basicdb Set N=%d: %w", n, err)
		}

		basicGet, err := measure(basicIters, func(i int) error {
			_, _, err := basicdb.KeyValue{}.Get(basicPath, i%n)
			return err
		})
		if err != nil {
			return fmt.Errorf("basicdb Get N=%d: %w", n, err)
		}

		hashPath := filepath.Join(dir, fmt.Sprintf("hash-%d.db", n))
		if err := os.WriteFile(hashPath, content, 0o644); err != nil {
			return err
		}
		db, err := hashindex.Open(hashPath)
		if err != nil {
			return err
		}

		hashSet, err := measure(hashIters, func(i int) error {
			key := n + i
			return db.Set(basicdb.KeyValue{Key: int64(key), Value: fmt.Sprintf("value-%d", key)})
		})
		if err != nil {
			_ = db.Close()
			return fmt.Errorf("hashIndex Set N=%d: %w", n, err)
		}

		hashGet, err := measure(hashIters, func(i int) error {
			_, err := db.Get(int64(i % n))
			return err
		})
		if err != nil {
			_ = db.Close()
			return fmt.Errorf("hashIndex Get N=%d: %w", n, err)
		}
		if err := db.Close(); err != nil {
			return err
		}

		fmt.Printf("%-8d %14d %14d %14d %14d\n",
			n, basicSet.Nanoseconds(), basicGet.Nanoseconds(), hashSet.Nanoseconds(), hashGet.Nanoseconds())
	}

	fmt.Println("说明: basicdb 的 Get 每次都要扫描整个文件，耗时随 N 近似线性增长，为 O(n)（小 N 时文件开关的固定开销占比高，N 越大越明显）；")
	fmt.Println("      hashIndex 的 Get 通过内存哈希表定位后只读取一条记录，耗时随 N 基本持平，为 O(1)；")
	fmt.Println("      两者的 Set 都是追加写，随 N 基本持平，为 O(1)（basicdb 每次需开关文件，绝对耗时更高）。")
	return nil
}
