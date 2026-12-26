package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeStagePreviewScale1777(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, n := range []int{512, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			ok(e)
			defer func() { s.Close() }()
			s.writeSnapCatalogs = n > 512
			ok(s.CreateBucket("fixture"))
			expect := map[string][]byte{}
			key := func(i int) string { return fmt.Sprintf("key/%06d", i) }
			for i := range n {
				off := (i % 67) * 4096
				body := src[off : off+4096]
				k := key(i)
				_, e = s.PutObject("fixture", k, body, "application/octet-stream", map[string]string{"kind": "base"})
				ok(e)
				expect[k] = body
			}
			id := newStageID()
			call := func(q StageRequest) *StageReport {
				q.Version = stageVersion
				q.Stage = id
				r, e := s.StageDo(t.Context(), q)
				ok(e)
				return r
			}
			r := call(StageRequest{Op: "create", Scopes: []string{"s3://fixture/"}})
			var remove []string
			for i := 0; i < n; i += 16 {
				remove = append(remove, "s3://fixture/"+key(i))
				delete(expect, key(i))
			}
			for len(remove) > 0 {
				m := min(64, len(remove))
				call(StageRequest{Op: "edit", Delete: remove[:m]})
				remove = remove[m:]
			}
			for i := 1; i < n; i += 8 {
				off := (i%71 + 100) * 4096
				body := src[off : off+4096]
				k := key(i)
				_, e = s.PutObject(r.Bucket, "fixture/"+k, body, "application/octet-stream", map[string]string{"kind": "changed"})
				ok(e)
				expect[k] = body
			}
			for i := n; i < n+n/16; i++ {
				off := (i%47 + 200) * 4096
				body := src[off : off+4096]
				k := key(i)
				_, e = s.PutObject(r.Bucket, "fixture/"+k, body, "application/octet-stream", nil)
				ok(e)
				expect[k] = body
			}
			measure := func(label string, fn func() *StageReport) *StageReport {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				ts := time.Now()
				r := fn()
				elapsed := time.Since(ts)
				runtime.ReadMemStats(&b)
				t.Logf("previewScale1777 n=%d catalog=%t op=%s ns=%d alloc=%d", n, s.writeSnapCatalogs, label, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				return r
			}
			snap := newUUIDv7()
			q := StageRequest{Op: "preview", PreviewScope: "s3://fixture/", PreviewSnapshot: snap}
			p := measure("cold", func() *StageReport { return call(q) })
			if p.Preview == nil || p.Preview.Objects != len(expect) {
				t.Fatal(p.Preview, len(expect))
			}
			again := measure("retry", func() *StageReport { return call(q) })
			if !again.Present || *again.Preview != *p.Preview {
				t.Fatal("retry", again.Preview)
			}
			check := call(StageRequest{Op: "check"})
			if !check.Ready || check.Prepared != p.Preview.ObjectIntent {
				t.Fatal(check)
			}
			measure("commit", func() *StageReport { return call(StageRequest{Op: "commit", Prepared: check.Prepared}) })
			d, e := s.readSnapshot(snap)
			ok(e)
			var rows []snapshotEntryV1
			s.mu.Lock()
			v, done, e := s.nsObjectView(nsKey("fixture", ""))
			s.mu.Unlock()
			ok(e)
			rows, e = s.snapshotEntriesOf(v, "fixture", "")
			done()
			ok(e)
			if !slices.Equal(d.Entries, rows) {
				t.Fatal("preview and actual live native manifest rows differ", len(d.Entries), len(rows))
			}
			read := func() {
				view, e := s.SnapshotOpenView(snap)
				ok(e)
				defer view.Close()
				for i := range d.Entries {
					row := &d.Entries[i]
					f, e := view.open(row)
					ok(e)
					buf := make([]byte, f.Size)
					_, e = f.ReadAt(buf, 0)
					ok(e)
					if !bytes.Equal(buf, expect[row.Key]) {
						t.Fatal(row.Key)
					}
				}
			}
			read()
			ok(s.Close())
			s, e = OpenStore(dir)
			ok(e)
			read()
			vr, e := s.Verify(true)
			ok(e)
			if !vr.OK() {
				t.Fatal(vr.Issues)
			}
		})
	}
}
