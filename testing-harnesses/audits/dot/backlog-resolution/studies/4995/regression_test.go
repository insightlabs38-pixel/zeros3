package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRecordVerifiedLeafAdvance4995(t *testing.T) {
	for _, family := range []struct {
		dir string
		n   int
	}{{"src/cmd/compile/internal/ssa", 60000}, {"src/cmd/compile/internal/types2", 28000}} {
		t.Run(filepath.Base(family.dir), func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			var paths []string
			must(filepath.WalkDir(filepath.Join(os.Getenv("ZS_GO_ROOT"), family.dir), func(p string, d os.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if !d.IsDir() && strings.HasSuffix(p, ".go") {
					paths = append(paths, p)
				}
				return nil
			}))
			slices.Sort(paths)
			var vals [][]byte
			source := sha256.New()
			for _, p := range paths {
				b, e := os.ReadFile(p)
				must(e)
				for _, line := range bytes.Split(b, []byte{'\n'}) {
					if len(vals) == family.n {
						break
					}
					vals = append(vals, bytes.Clone(line))
					source.Write(line)
					source.Write([]byte{0})
				}
				if len(vals) == family.n {
					break
				}
			}
			if len(vals) != family.n {
				t.Fatal("source rows")
			}
			key := func(i int) string { return fmt.Sprintf("record/%09d", i*2) }
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			head, e := s.RecordsCreate("owner source lines")
			must(e)
			batch := &RecordBatch{Expect: head.Gen}
			for i, v := range vals {
				batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: key(i), Value: v})
			}
			res, e := s.RecordsCommit(head.ID, batch)
			must(e)
			head = res.Root
			rd, e := s.RecordsOpen(head.ID, head.Gen)
			must(e)
			defer rd.Close()
			t.Logf("source=%s rows=%d sha=%x", family.dir, len(vals), source.Sum(nil))
			for _, q := range []struct {
				n       int
				pattern string
			}{{2, "scatter"}, {20, "scatter"}, {256, "scatter"}, {512, "scatter"}, {1024, "scatter"}, {4096, "scatter"}, {20, "dense"}, {256, "dense"}, {1024, "dense"}, {4096, "dense"}, {256, "clustered"}, {1024, "clustered"}} {
				var keys []string
				for j := 0; j < q.n; j++ {
					i := j
					if q.pattern == "scatter" {
						i = j * (len(vals) - 1) / (q.n - 1)
					} else if q.pattern == "clustered" {
						i = (j/8)*(len(vals)-8)/(q.n/8-1) + j%8
					}
					keys = append(keys, key(i))
				}
				run := func(stock bool) ([32]byte, error) {
					it := rd.view.iter(keys[0])
					have := it.next()
					h := sha256.New()
					for _, k := range keys {
						if stock {
							for have && it.key < k {
								have = it.next()
							}
						} else if have && it.key < k {
							have = it.next()
							if have && it.key < k {
								have = it.nextVerifiedAtLeast(k)
							}
						}
						if e := it.err(); e != nil {
							return [32]byte{}, e
						}
						if !have || it.key != k {
							return [32]byte{}, fmt.Errorf("missing %s", k)
						}
						var n [8]byte
						binary.LittleEndian.PutUint64(n[:], uint64(len(it.val)))
						h.Write(n[:])
						h.Write(it.val)
					}
					return [32]byte(h.Sum(nil)), nil
				}
				want, e := run(true)
				must(e)
				got, e := run(false)
				must(e)
				if want != got {
					t.Fatal("iterator differs")
				}
				for rep := 0; rep < 5; rep++ {
					for arm := 0; arm < 2; arm++ {
						stock := (rep+arm)%2 == 0
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						t0 := time.Now()
						for k := 0; k < 10; k++ {
							got, e := run(stock)
							must(e)
							if got != want {
								t.Fatal("repeat differs")
							}
						}
						elapsed := time.Since(t0)
						runtime.ReadMemStats(&b)
						t.Logf("iterator family=%s pattern=%s count=%d stock=%t rep=%d ns=%d alloc=%d", family.dir, q.pattern, q.n, stock, rep, elapsed.Nanoseconds()/10, (b.TotalAlloc-a.TotalAlloc)/10)
					}
				}
				var ops []RecordOp
				for _, k := range keys {
					ops = append(ops, RecordOp{Op: "check", Key: k, If: "present"})
				}
				slices.Reverse(ops)
				gotBatch, e := s.RecordsCommit(head.ID, &RecordBatch{Expect: head.Gen, Ops: ops})
				must(e)
				if gotBatch.Committed || gotBatch.Root.Commitment() != head.Commitment() {
					t.Fatal("check changed root")
				}
			}
			_, e = s.RecordsCommit(head.ID, &RecordBatch{Expect: head.Gen, Ops: []RecordOp{{Op: "check", Key: key(100), If: "absent"}, {Op: "check", Key: key(5), If: "absent"}}})
			var fail *RecordsFailed
			if !errors.As(e, &fail) || fail.Index != 1 || fail.Key != key(5) {
				t.Fatal("condition order", e)
			}
			var mutations []RecordOp
			for i := 0; i < 20; i++ {
				k := key(i * (len(vals) - 1) / 19)
				if i%3 == 0 {
					mutations = append(mutations, RecordOp{Op: "delete", Key: k, If: "present"})
				} else {
					mutations = append(mutations, RecordOp{Op: "put", Key: k, Value: []byte("new " + k), If: "present"})
				}
			}
			fork, e := s.RecordsFork(head.ID, head.Gen, "independent mutation")
			must(e)
			changed, e := s.RecordsCommit(fork.ID, &RecordBatch{Expect: fork.Gen, Ops: mutations})
			must(e)
			newer, e := s.RecordsOpen(fork.ID, changed.Root.Gen)
			must(e)
			defer newer.Close()
			for _, o := range mutations {
				v, ok, e := newer.Get(o.Key)
				must(e)
				if o.Op == "delete" {
					if ok {
						t.Fatal("delete")
					}
				} else if !ok || !bytes.Equal(v, o.Value) {
					t.Fatal("new value")
				}
			}
			v, ok, e := rd.Get(key(0))
			must(e)
			if !ok || !bytes.Equal(v, vals[0]) {
				t.Fatal("historical value")
			}
			verify, e := s.Verify(true)
			must(e)
			if !verify.OK() {
				t.Fatal(verify.Issues)
			}
		})
	}
}
