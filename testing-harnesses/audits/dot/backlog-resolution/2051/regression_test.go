package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type sqliteMap2051 struct {
	m     map[[32]byte][]byte
	calls []string
}

func (s *sqliteMap2051) Size(id [32]byte) (int64, error) {
	s.calls = append(s.calls, fmt.Sprintf("size %x", id))
	b, ok := s.m[id]
	if !ok {
		return 0, io.ErrUnexpectedEOF
	}
	return int64(len(b)), nil
}
func (s *sqliteMap2051) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	s.calls = append(s.calls, fmt.Sprintf("read %x %d %d", id, off, len(p)))
	b, ok := s.m[id]
	if !ok || off < 0 || off >= int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
func cpu2051() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogNativeSQLiteBorrow2051(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m []struct {
		File, SHA256             string
		Bytes, Page, Pages, Rows int
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2051/manifest.json")
	must(e)
	must(json.Unmarshal(raw, &m))
	if len(m) != 2 {
		t.Fatal("two actual independent SQLite producer geometries")
	}
	for _, x := range m {
		t.Run(fmt.Sprint(x.Page), func(t *testing.T) {
			body, e := os.ReadFile(x.File)
			must(e)
			if len(body) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != x.SHA256 {
				t.Fatal("exact source")
			}
			parts := map[[32]byte][]byte{}
			var order [][32]byte
			head, nodes, e := sqliteEncode(bytes.NewReader(body), int64(len(body)), func(id [32]byte, b []byte, node bool) error {
				if sha256.Sum256(b) != id {
					return fmt.Errorf("native producer component")
				}
				if _, ok := parts[id]; !ok {
					parts[id] = bytes.Clone(b)
					order = append(order, id)
				}
				return nil
			})
			must(e)
			r := &repObject{Kind: repKindSQLite, Size: int64(len(body)), Recipe: head}
			for _, id := range nodes {
				r.Members = append(r.Members, repMember{Role: repStored, SHA: id, Size: int64(len(parts[id]))})
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			p, e := s.newPackBuilder(tierHot, nil, len(order))
			must(e)
			for _, id := range order {
				p.Add(id, parts[id])
			}
			path, entries, e := p.Finish()
			must(e)
			_, e = s.publishPack(tierHot, path, entries)
			must(e)
			t.Logf("actual SQLite source=%d pages=%d unique components=%d nodes=%d bytes=%d", x.Page, x.Pages, len(parts), len(nodes), len(body))
			call := func(src repSource) *repCall { return &repCall{Rep: r, env: &repEnv{Src: src}} }
			run := func(c *repCall, arm int, lo, n int64) ([]byte, error) {
				var out bytes.Buffer
				var e error
				if arm == 0 {
					e = sqliteReadRangeStock2051(c, lo, n, &out)
				} else {
					e = sqliteReadRange(c, lo, n, &out)
				}
				return out.Bytes(), e
			}
			// Caller-shared full decoder retains the owned component path exactly.
			src := s.newRepSource(nil, nil)
			var full bytes.Buffer
			c := call(src)
			c.W = &full
			must((repSQLiteDecoder{}).Decode(c))
			src.close()
			if !bytes.Equal(full.Bytes(), body) {
				t.Fatal("native full decoder exact")
			}
			// Non-store source retains exact generic verification/order.
			a, b := &sqliteMap2051{m: parts}, &sqliteMap2051{m: parts}
			for _, q := range [][2]int64{{0, 4}, {1, 19}, {int64(x.Page) - 4, 12}, {int64(len(body)) - 71, 71}} {
				v, e := run(call(a), 0, q[0], q[1])
				must(e)
				z, e := run(call(b), 1, q[0], q[1])
				must(e)
				if !bytes.Equal(v, z) || !bytes.Equal(v, body[q[0]:q[0]+q[1]]) {
					t.Fatal("generic exact")
				}
			}
			if fmt.Sprint(a.calls) != fmt.Sprint(b.calls) {
				t.Fatal("generic source call order")
			}
			// Generic malformed page retains full digest failure.
			rc, e := sqliteOf(call(a))
			must(e)
			es, e := rc.loadNode(call(a), 0)
			must(e)
			if len(es) == 0 {
				t.Fatal("native page entries")
			}
			badParts := map[[32]byte][]byte{}
			for k, v := range parts {
				badParts[k] = v
			}
			id := es[0].id
			badParts[id] = bytes.Clone(parts[id])
			badParts[id][0] ^= 1
			_, e = run(call(&sqliteMap2051{m: badParts}), 0, 0, 1)
			_, f := run(call(&sqliteMap2051{m: badParts}), 1, 0, 1)
			if e == nil || fmt.Sprint(e) != fmt.Sprint(f) {
				t.Fatal("generic exact failure", e, f)
			}
			for pair := 0; pair < 4; pair++ {
				for j := 0; j < 2; j++ {
					arm := (pair + j) % 2
					for _, shape := range []string{"cold", "warm"} {
						var ss *storeRepSource
						if shape == "warm" {
							ss = s.newRepSource(nil, nil)
						}
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := cpu2051()
						now := time.Now()
						var checksum int64
						for i := 0; i < 128; i++ {
							lo := int64(i*17297+13) % int64(len(body)-8192)
							n := int64([]int{17, 256, 4096, 8192}[i%4])
							if shape == "warm" {
								lo = int64(i%4*x.Page) + 7
							}
							src := ss
							if src == nil {
								src = s.newRepSource(nil, nil)
							}
							out, e := run(call(src), arm, lo, n)
							must(e)
							if !bytes.Equal(out, body[lo:lo+n]) {
								t.Fatal("actual source range identity")
							}
							checksum += int64(len(out))
							if ss == nil {
								src.close()
							}
						}
						if ss != nil {
							ss.close()
						}
						cpu := cpu2051() - start
						wall := time.Since(now)
						runtime.ReadMemStats(&b)
						t.Logf("actual page=%d shape=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d checksum=%d", x.Page, shape, pair, arm, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, checksum)
					}
				}
			}
		})
	}
}
func sqliteReadRangeStock2051(c *repCall, off, n int64, w io.Writer) error {
	rc, err := sqliteOf(c)
	if err != nil {
		return err
	}
	if off < 0 || n < 0 || off+n > rc.size {
		return repCorrupt("SQLite range [%d,+%d) outside %d bytes", off, n, rc.size)
	}
	end := off + n
	ps := int64(rc.pageSize)
	for pos := off; pos < end; {
		pg := pos / ps
		if pg >= rc.pages { // inside the raw tail
			from := pos - rc.pages*ps
			if _, err := w.Write(rc.tail[from : from+(end-pos)]); err != nil {
				return err
			}
			return nil
		}
		k := pg / int64(rc.fanout)
		start := pg
		base := k * int64(rc.fanout)
		last := min((end-1)/ps, rc.pages-1, base+int64(rc.fanout)-1)
		var ents []sqliteEntry
		var nodeErr error
		if (last-start+1)*2 < rc.pagesIn(k) {
			nb, e := c.get(rc.nodes[k])
			if e != nil {
				return e
			}
			ents, nodeErr = parseSQLiteScopedNode(nb, rc.pagesIn(k), start-base, last-base+1)
		} else {
			var all []sqliteEntry
			all, nodeErr = rc.loadNode(c, k)
			if nodeErr == nil {
				ents = all[start-base : last-base+1]
			}
		}
		if nodeErr != nil {
			return nodeErr
		}
		c.prefetch(entryIDs(ents))
		for ; pg <= last && pos < end; pg++ {
			lo := pos - pg*ps
			hi := min(ps, end-pg*ps)
			data, err := rc.pageSlice(c, ents[pg-start], pg, lo, hi)
			if err != nil {
				return err
			}
			if _, err := w.Write(data); err != nil {
				return err
			}
			pos = pg*ps + hi
		}
	}
	return nil
}
