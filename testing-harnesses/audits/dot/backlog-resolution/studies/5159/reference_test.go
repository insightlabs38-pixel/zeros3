package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestRecordLockActualPostChurn5159(t *testing.T) {
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5159"), "fixtures/pypi4979/events.jsonl.gz"))
	if e != nil {
		t.Fatal(e)
	}
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	sc := bufio.NewScanner(z)
	var rows [][]byte
	for len(rows) < 256 && sc.Scan() {
		rows = append(rows, append([]byte(nil), sc.Bytes()...))
	}
	if e = sc.Err(); e != nil {
		t.Fatal(e)
	}
	z.Close()
	f.Close()
	if len(rows) != 256 {
		t.Fatal(len(rows))
	}
	for _, profile := range []string{"stable-after-churn", "dynamic-after-churn", "dynamic-interleaved-churn"} {
		t.Run(profile, func(t *testing.T) {
			for rep := 0; rep < 5; rep++ {
				var contents [2][32]byte
				for offset := 0; offset < 2; offset++ {
					arm := (rep + offset) % 2
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					old := &oldRecLocks5143{}
					lock := func(id string) {
						if arm == 0 {
							old.lock(id)()
						} else {
							s.recLock(id)()
						}
					}
					commit := func(root *RecordsRoot, key string, v []byte) *RecordsRoot {
						b := &RecordBatch{Expect: root.Gen, Ops: []RecordOp{{Op: "put", Key: key, Value: v}}}
						var r *RecordBatchResult
						var e error
						if arm == 0 {
							r, e = oldRecordCommit5143(s, old, root.ID, b)
						} else {
							r, e = s.RecordsCommit(root.ID, b)
						}
						if e != nil {
							t.Fatal(e)
						}
						return r.Root
					}
					stable, e := s.RecordsCreate("stable real collection after churn")
					if e != nil {
						t.Fatal(e)
					}
					stable = commit(stable, "seed", rows[0])
					for i := 0; i < 20000; i++ {
						lock(fmt.Sprintf("unrelated-%08d", i))
					}
					dynamic, e := s.RecordsCreate("dynamic real collection after churn")
					if e != nil {
						t.Fatal(e)
					}
					dynamic = commit(dynamic, "seed", rows[0])
					idle := len(old.m)
					if arm == 1 {
						idle = int(s.vols.recLockSize.Load())
						if idle > recLockIdleMax {
							t.Fatal("unbounded candidate", idle)
						}
						if _, ok := s.vols.recStableSlots.Load(stable.ID); !ok {
							t.Fatal("stable control")
						}
						if _, ok := s.vols.recStableSlots.Load(dynamic.ID); ok {
							t.Fatal("dynamic control")
						}
					} else if idle < 20000 {
						t.Fatal("stock churn control", idle)
					}
					root := stable
					if profile != "stable-after-churn" {
						root = dynamic
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := recLockCPU5143()
					start := time.Now()
					for i, v := range rows {
						if profile == "dynamic-interleaved-churn" && i%16 == 0 {
							for j := 0; j < 8; j++ {
								lock(fmt.Sprintf("mixed-%04d-%02d", i, j))
							}
						}
						root = commit(root, fmt.Sprintf("%04d", i), v)
					}
					elapsed := time.Since(start)
					cpu = recLockCPU5143() - cpu
					runtime.ReadMemStats(&b)
					if root.Records != 257 {
						t.Fatal(root.Records)
					}
					contents[arm] = root.Contents()
					if arm == 1 && s.vols.recLockSize.Load() > recLockIdleMax {
						t.Fatal("post burst candidate registry")
					}
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal(v, e)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					t.Logf("profile=%s rep=%d arm=%d actual_commits=%d idle_after_churn=%d alloc=%d elapsed=%s process_cpu_us=%d exact=true", profile, rep, arm, len(rows), idle, b.TotalAlloc-a.TotalAlloc, elapsed, cpu)
				}
				if contents[0] != contents[1] {
					t.Fatal("post-churn actual content differs")
				}
			}
		})
	}
}
