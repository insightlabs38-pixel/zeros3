package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRootOnlyChangeFeedReference4993(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_GO_ROOT")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var paths []string
	must(filepath.WalkDir(filepath.Join(root, "src", "cmd", "compile", "internal"), func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() && strings.HasSuffix(p, ".go") {
			paths = append(paths, p)
		}
		return nil
	}))
	slices.Sort(paths)
	var data [][]byte
	h := sha256.New()
	for _, p := range paths {
		b, e := os.ReadFile(p)
		must(e)
		if len(b) < 1024 {
			continue
		}
		if len(data)%2 == 0 {
			b = b[:1024]
		} else if len(b) > 65536 {
			b = b[:65536]
		}
		data = append(data, b)
		h.Write(b)
		if len(data) == 64 {
			break
		}
	}
	if len(data) != 64 {
		t.Fatal("actual source count")
	}
	type arm struct {
		name, dir, id, cursor string
		s                     *Store
		txn                   bool
		root                  []ChangeRoot
		wall                  time.Duration
		start, end            ChangesStatus
	}
	arms := []arm{{name: "direct"}, {name: "root-only-transaction", txn: true}}
	for i := range arms {
		a := &arms[i]
		a.dir = t.TempDir()
		a.id = newUUIDv7()
		s, e := OpenStore(a.dir)
		must(e)
		a.s = s
		defer func() {
			if a.s != nil {
				a.s.Close()
			}
		}()
		a.start, e = s.ChangesStatus()
		must(e)
		var out bytes.Buffer
		q, e := s.Changes(ctx, ChangesQuery{From: "now"}, &out)
		must(e)
		a.cursor = q.Cursor
	}
	for n, b := range data {
		for j := 0; j < 2; j++ {
			a := &arms[(j+n)%2]
			op := FileTreeOp{Op: "put", Path: "source", Data: b}
			start := time.Now()
			if a.txn {
				r, e := a.s.Transact(ctx, TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: a.id, Create: n == 0, Expect: uint64(n), Do: []FileTreeOp{op}}}})
				must(e)
				if len(r.Roots) != 1 || r.Roots[0].Generation != uint64(n+1) {
					t.Fatal("transaction generation", r)
				}
			} else {
				_, e := a.s.FileTreeApply(a.id, FileTreeApplyOptions{Create: n == 0, Expect: uint64(n)}, func(fn func(int, *FileTreeOp) error) error { return fn(1, &op) })
				must(e)
			}
			a.wall += time.Since(start)
			r, e := a.s.FileTreeRootAt(a.id, 0)
			must(e)
			if r.Gen != uint64(n+1) {
				t.Fatal("generation", r.Gen, n)
			}
			a.root = append(a.root, ChangeRoot{"tree", a.id, r.Gen, hex.EncodeToString(r.commit[:])})
			rd, e := a.s.FileTreeOpenReader(a.id, r.Gen)
			must(e)
			f, e := rd.Open("source")
			must(e)
			got := make([]byte, len(b))
			nn, e := f.ReadAt(got, 0)
			if e != nil && e != io.EOF {
				t.Fatal(e)
			}
			if nn != len(b) || !bytes.Equal(got, b) {
				t.Fatal("root bytes")
			}
			must(rd.Close())
		}
	}
	check := func(a *arm) {
		cursor := a.cursor
		var roots []ChangeRoot
		var seq uint64
		pages := 0
		for {
			var out bytes.Buffer
			q, e := a.s.Changes(ctx, ChangesQuery{After: cursor, Limit: 7}, &out)
			must(e)
			pages++
			lines := bytes.Split(bytes.TrimSpace(out.Bytes()), []byte{'\n'})
			if len(lines) < 2 {
				t.Fatal("feed framing")
			}
			var header ChangesHead
			var footer ChangesEnd
			if e = json.Unmarshal(lines[0], &header); e != nil || header.Format == "" {
				t.Fatal("feed header", e)
			}
			if e = json.Unmarshal(lines[len(lines)-1], &footer); e != nil || !footer.End || footer.Cursor != q.Cursor || footer.Events != len(lines)-2 {
				t.Fatal("feed footer", footer, e)
			}
			for _, l := range lines[1 : len(lines)-1] {
				var ev ChangeEvent
				if e = json.Unmarshal(l, &ev); e != nil {
					t.Fatal(e)
				}
				if ev.Op != "root" || ev.Root == nil || ev.Root.ID != a.id {
					continue
				}
				if ev.Seq <= seq || !ev.Txn || !ev.End {
					t.Fatal("event order", ev)
				}
				seq = ev.Seq
				roots = append(roots, *ev.Root)
			}
			cursor = q.Cursor
			if !q.More {
				break
			}
		}
		if a.txn {
			if !slices.Equal(roots, a.root) {
				t.Fatalf("root events %d != %d", len(roots), len(a.root))
			}
		} else {
			if len(roots) != 0 {
				t.Fatal("direct root feed contract changed")
			}
		}
		t.Logf("arm=%s root_events=%d pages=%d", a.name, len(roots), pages)
	}
	for i := range arms {
		a := &arms[i]
		var e error
		a.end, e = a.s.ChangesStatus()
		must(e)
		check(a)
		must(a.s.Close())
		a.s = nil
		a.s, e = OpenStore(a.dir)
		must(e)
		check(a)
		t.Logf("arm=%s commits=%d source_sha=%x retained_journal_delta=%d wall_ms=%.3f exact=true", a.name, len(a.root), h.Sum(nil), a.end.Retained-a.start.Retained, float64(a.wall)/1e6)
	}

}
