package main

import (
	"bytes"
	"crypto/sha256"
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

func TestRecordBatchVerifiedLeaf4963(t *testing.T) {
	type family struct {
		name, dir string
		count     int
	}
	root := os.Getenv("ZS_GO_ROOT")
	cases := []family{{"compiler-ssa", "src/cmd/compile/internal/ssa", 60000}, {"compiler-types", "src/cmd/compile/internal/types2", 28000}}
	for _, f := range cases {
		t.Run(f.name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			var paths []string
			must(filepath.WalkDir(filepath.Join(root, f.dir), func(path string, d os.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if !d.IsDir() && strings.HasSuffix(path, ".go") {
					paths = append(paths, path)
				}
				return nil
			}))
			slices.Sort(paths)
			vals := make([][]byte, 0, f.count)
			source := sha256.New()
			for _, p := range paths {
				b, e := os.ReadFile(p)
				must(e)
				for _, row := range bytes.Split(b, []byte{'\n'}) {
					if len(vals) == f.count {
						break
					}
					vals = append(vals, bytes.Clone(row))
					source.Write(row)
					source.Write([]byte{0})
				}
				if len(vals) == f.count {
					break
				}
			}
			if len(vals) < f.count {
				t.Fatal("insufficient actual source", f.name, len(vals))
			}
			key := func(i int) string { return fmt.Sprintf("record/%09d", i*2) }
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			head, e := s.RecordsCreate("actual source lines")
			must(e)
			build := &RecordBatch{Expect: head.Gen}
			for i, v := range vals {
				build.Ops = append(build.Ops, RecordOp{Op: "put", Key: key(i), Value: v})
			}
			recordBatchStock4963 = true
			built, e := s.RecordsCommit(head.ID, build)
			must(e)
			head = built.Root
			if head.Records != int64(f.count) {
				t.Fatal("seed count")
			}
			t.Logf("source=%s rows=%d sha=%x", f.name, len(vals), source.Sum(nil))
			makeOps := func(n int, dense bool) []RecordOp {
				ops := make([]RecordOp, 0, n)
				for j := 0; j < n; j++ {
					i := j
					if !dense {
						i = j * (len(vals) - 1) / (n - 1)
					}
					h := sha256.Sum256(vals[i])
					ops = append(ops, RecordOp{Op: "check", Key: key(i), If: "present", SHA256: fmt.Sprintf("%x", h)})
				}
				slices.Reverse(ops) // original request order deliberately opposite key order
				return ops
			}
			for _, q := range []struct {
				n     int
				dense bool
			}{{2, false}, {20, false}, {256, false}, {4096, true}, {4096, false}} {
				ops := makeOps(q.n, q.dense)
				var trace [2][]volRef
				for mode := 0; mode < 2; mode++ {
					recordBatchStock4963 = mode == 0
					a := &recordBatchAudit4963{}
					recordBatchCurrent4963 = a
					got, e := s.RecordsCommit(head.ID, &RecordBatch{Expect: head.Gen, Ops: ops})
					recordBatchCurrent4963 = nil
					must(e)
					if got.Committed || got.Root.Commitment() != head.Commitment() {
						t.Fatal("check changed root")
					}
					trace[mode] = a.refs
				}
				if !slices.Equal(trace[0], trace[1]) {
					t.Fatal("verified leaf sequence changed", q, len(trace[0]), len(trace[1]))
				}
				// Inject the same owned read failure at an intervening leaf; neither path
				// may skip it, even when no batch operation targets a record in that leaf.
				if len(trace[0]) > 2 && q.n <= 20 {
					target := trace[0][len(trace[0])/2].sum
					for mode := 0; mode < 2; mode++ {
						recordBatchStock4963 = mode == 0
						a := &recordBatchAudit4963{fault: target}
						recordBatchCurrent4963 = a
						_, e := s.RecordsCommit(head.ID, &RecordBatch{Expect: head.Gen, Ops: ops})
						recordBatchCurrent4963 = nil
						if !errors.Is(e, errRecordBatchFault4963) {
							t.Fatal("read fault skipped", mode, e)
						}
					}
				}
				for rep := 0; rep < 5; rep++ {
					for arm := 0; arm < 2; arm++ {
						stock := (rep+arm)%2 == 0
						recordBatchStock4963 = stock
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						got, e := s.RecordsCommit(head.ID, &RecordBatch{Expect: head.Gen, Ops: ops})
						elapsed := time.Since(start)
						runtime.ReadMemStats(&b)
						must(e)
						if got.Committed || got.Root.Commitment() != head.Commitment() {
							t.Fatal("check changed root")
						}
						t.Logf("panel source=%s count=%d dense=%t rep=%d stock=%t visited=%d ns=%d alloc=%d", f.name, q.n, q.dense, rep, stock, len(trace[0]), elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
			// Missing before first/after last and within a gap, and condition failure
			// order must be identical to original sorted validation.
			absent := []RecordOp{{Op: "check", Key: "z", If: "absent"}, {Op: "check", Key: "a", If: "absent"}, {Op: "check", Key: fmt.Sprintf("record/%09d", 1), If: "absent"}}
			wrong := []RecordOp{{Op: "check", Key: key(100), SHA256: fmt.Sprintf("%064x", 0)}, {Op: "check", Key: key(5), If: "absent"}}
			for mode := 0; mode < 2; mode++ {
				recordBatchStock4963 = mode == 0
				_, e := s.RecordsCommit(head.ID, &RecordBatch{Expect: head.Gen, Ops: absent})
				must(e)
				_, e = s.RecordsCommit(head.ID, &RecordBatch{Expect: head.Gen, Ops: wrong})
				var failed *RecordsFailed
				if !errors.As(e, &failed) || failed.Index != 1 || failed.Key != key(5) {
					t.Fatal("condition order", mode, e)
				}
			}
			// A real scattered mutation of two independent forks keeps canonical Contents,
			// operation counts, change bytes and complete logical records equal.
			mutations := makeOps(20, false)
			for i := range mutations {
				mutations[i].If = "present"
				mutations[i].SHA256 = ""
				if i%3 == 0 {
					mutations[i].Op = "delete"
				} else {
					mutations[i].Op = "put"
					mutations[i].Value = []byte("replacement " + mutations[i].Key)
				}
			}
			var results [2]*RecordBatchResult
			for mode := 0; mode < 2; mode++ {
				recordBatchStock4963 = mode == 0
				fork, e := s.RecordsFork(head.ID, head.Gen, "independent fork")
				must(e)
				start := time.Now()
				results[mode], e = s.RecordsCommit(fork.ID, &RecordBatch{Expect: fork.Gen, Ops: mutations})
				must(e)
				t.Logf("mutation descriptive shared CAS source=%s stock=%t ns=%d nodes_new=%d node_bytes=%d", f.name, mode == 0, time.Since(start).Nanoseconds(), results[mode].NodesNew, results[mode].NodeBytes)
				rd, e := s.RecordsOpen(fork.ID, results[mode].Root.Gen)
				must(e)
				for _, op := range mutations {
					got, ok, e := rd.Get(op.Key)
					must(e)
					if op.Op == "delete" {
						if ok {
							t.Fatal("deleted value")
						}
					} else if !ok || !bytes.Equal(got, op.Value) {
						t.Fatal("changed value")
					}
				}
				must(rd.Close())
			}
			if results[0].Root.Contents() != results[1].Root.Contents() || results[0].Root.Records != results[1].Root.Records || results[0].Root.ValueBytes != results[1].Root.ValueBytes {
				t.Fatal("canonical mutation mismatch")
			}
			rd, e := s.RecordsOpen(head.ID, head.Gen)
			must(e)
			v, ok, e := rd.Get(key(0))
			must(e)
			if !ok || !bytes.Equal(v, vals[0]) {
				t.Fatal("original generation changed")
			}
			must(rd.Close())
			vfy, e := s.Verify(true)
			must(e)
			if !vfy.OK() {
				t.Fatal(vfy.Issues)
			}
		})
	}
}
