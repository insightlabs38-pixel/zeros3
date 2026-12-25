package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func (rc *sqliteRecipe) stockPageSlice800(c *repCall, e sqliteEntry, idx, lo, hi int64) ([]byte, error) {
	body, err := c.getAny(e.id)
	if err != nil {
		return nil, err
	}
	if !e.split {
		if len(body) != rc.pageSize {
			return nil, repCorrupt("SQLite page component %d bytes", len(body))
		}
		return body[lo:hi], nil
	}
	if idx == 0 || len(body) != rc.pageSize-4 {
		return nil, repCorrupt("SQLite split page component %d bytes", len(body))
	}
	head := idx + 2 + e.delta
	if head < 0 || head > 1<<32-1 {
		return nil, repCorrupt("SQLite page %d head %d out of range", idx, head)
	}
	// The original prefix must still be validated even when the
	// HTTP range begins after it. In that case the verified body
	// already owns exactly the bytes needed by this write.
	if lo >= 4 {
		return body[lo-4 : hi-4], nil
	}
	out := make([]byte, 0, rc.pageSize)
	out = binary.BigEndian.AppendUint32(out, uint32(head))
	out = append(out, body...)
	return out[lo:hi], nil
}

func stockReadRange800(c *repCall, off, n int64, w io.Writer) error {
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
			data, err := rc.stockPageSlice800(c, ents[pg-start], pg, lo, hi)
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

type sqliteSource800 map[[32]byte][]byte

func (s sqliteSource800) Size(id [32]byte) (int64, error) {
	b, ok := s[id]
	if !ok {
		return 0, os.ErrNotExist
	}
	return int64(len(b)), nil
}
func (s sqliteSource800) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	b, ok := s[id]
	if !ok {
		return 0, os.ErrNotExist
	}
	if off < 0 || off > int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
func source800(t *testing.T, b []byte) (*repCall, *sqliteRecipe, []int64) {
	t.Helper()
	src := sqliteSource800{}
	head, nodes, e := sqliteEncode(bytes.NewReader(b), int64(len(b)), func(id [32]byte, data []byte, node bool) error {
		if sha256.Sum256(data) != id {
			return fmt.Errorf("native encode identity")
		}
		if old, ok := src[id]; ok && !bytes.Equal(old, data) {
			return fmt.Errorf("identity conflict")
		}
		src[id] = bytes.Clone(data)
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	obj := &repObject{Kind: repKindSQLite, Size: int64(len(b)), Recipe: head}
	for _, id := range nodes {
		obj.Members = append(obj.Members, repMember{Role: repStored, SHA: id, Size: int64(len(src[id]))})
	}
	c := &repCall{Rep: obj, env: &repEnv{Src: src}}
	rc, e := sqliteOf(c)
	if e != nil {
		t.Fatal(e)
	}
	var splits []int64
	for k := int64(0); k < int64(len(rc.nodes)); k++ {
		ents, e := rc.loadNode(c, k)
		if e != nil {
			t.Fatal(e)
		}
		for j, row := range ents {
			if row.split {
				splits = append(splits, k*int64(rc.fanout)+int64(j))
			}
		}
	}
	return c, rc, splits
}
func TestBacklogSQLitePrefix800(t *testing.T) {
	for _, path := range []string{"/tmp/zs-sqliteprefix800-overflow/overflow-4096-0.sqlite", "/tmp/zs-sqliteprefix800-overflow/overflow-4096-1.sqlite", "/tmp/zs-sqliteprefix800-overflow/overflow-16384-0.sqlite", "/tmp/zs-sqliteprefix800-overflow/overflow-16384-1.sqlite"} {
		t.Run(path, func(t *testing.T) {
			b, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			c, rc, splits := source800(t, b)
			if len(splits) == 0 {
				t.Fatal("verified overflow fixture must have native split pages")
			}
			ps := int64(rc.pageSize)
			if os.Getenv("ZEROS3_800_RACE_SMALL") == "1" && len(splits) > 8 {
				splits = splits[:8]
			}
			t.Logf("sqliteprefix800 page_size=%d selected_split_pages=%d actual_db_bytes=%d", ps, len(splits), len(b))
			var whole bytes.Buffer
			c.W = &whole
			if e = (repSQLiteDecoder{}).Decode(c); e != nil || !bytes.Equal(whole.Bytes(), b) {
				t.Fatal("whole native decode", e)
			}
			spans := [][2]int64{{0, 1}, {0, 4}, {1, 4}, {3, 5}, {0, 64}, {0, 512}, {0, ps}, {4, 68}, {ps - 64, ps}}
			for _, pg := range splits {
				for _, span := range spans {
					var stock, native bytes.Buffer
					off := pg*ps + span[0]
					n := span[1] - span[0]
					if e = stockReadRange800(c, off, n, &stock); e != nil {
						t.Fatal(e)
					}
					if e = sqliteReadRange(c, off, n, &native); e != nil || !bytes.Equal(native.Bytes(), stock.Bytes()) || !bytes.Equal(native.Bytes(), b[off:off+n]) {
						t.Fatal("exact prefix", e, pg, span)
					}
				}
			}
			// Native full-range and node-boundary controls are independent from prefix selection.
			for _, off := range []int64{0, ps - 3, ps*int64(rc.fanout) - 2, int64(len(b)) - 33} {
				if off < 0 || off >= int64(len(b)) {
					continue
				}
				n := min(int64(40), int64(len(b))-off)
				var got bytes.Buffer
				if e = sqliteReadRange(c, off, n, &got); e != nil || !bytes.Equal(got.Bytes(), b[off:off+n]) {
					t.Fatal("range boundary", e)
				}
			}
			// Native verified component read and head validation remain the same on local fault controls.
			pg := splits[0]
			ents, e := rc.loadNode(c, pg/int64(rc.fanout))
			if e != nil {
				t.Fatal(e)
			}
			row := ents[pg%int64(rc.fanout)]
			src := c.env.Src.(sqliteSource800)
			saved := src[row.id]
			bad := bytes.Clone(saved)
			bad[len(bad)-1] ^= 1
			src[row.id] = bad
			_, e0 := rc.stockPageSlice800(c, row, pg, 0, 1)
			_, e1 := rc.pageSlice(c, row, pg, 0, 1)
			src[row.id] = saved
			if e0 == nil || e1 == nil || e0.Error() != e1.Error() {
				t.Fatal("component proof differs")
			}
			invalid := row
			invalid.delta = -(pg + 3)
			_, e0 = rc.stockPageSlice800(c, invalid, pg, 0, 1)
			_, e1 = rc.pageSlice(c, invalid, pg, 0, 1)
			if e0 == nil || e1 == nil || e0.Error() != e1.Error() {
				t.Fatal("prefix validation differs")
			}
			if os.Getenv("ZEROS3_800_RACE_SMALL") == "" {
				// Paired complete native range decoder, not just page-copy subroutine. Fixed touched ranges and reused output sink.
				for _, n := range []int64{1, 64, 512, ps} {
					for rep := 0; rep < 4; rep++ {
						for j := 0; j < 2; j++ {
							mode := (rep + j) % 2
							var before, after runtime.MemStats
							runtime.GC()
							runtime.ReadMemStats(&before)
							start := time.Now()
							for i := 0; i < 256; i++ {
								off := splits[i%len(splits)] * ps
								var e error
								if mode == 0 {
									e = stockReadRange800(c, off, n, io.Discard)
								} else {
									e = sqliteReadRange(c, off, n, io.Discard)
								}
								if e != nil {
									t.Fatal(e)
								}
							}
							elapsed := time.Since(start)
							runtime.ReadMemStats(&after)
							t.Logf("sqliteprefix800 page_size=%d n=%d rep=%d mode=%d alloc=%d allocs=%d wall=%s", ps, n, rep, mode, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, elapsed)
						}
					}
				}
			}
			// Exercise exact direct native representation from an actual owned store.
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			s.setRepMode(repModePrefer)
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", "db", ing, "application/x-sqlite3", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
			_, man, e := s.HeadObject("b", "db")
			if e != nil {
				t.Fatal(e)
			}
			for _, pg := range splits[:min(len(splits), 8)] {
				off := pg * ps
				rd, e := s.repOpenReader(man, byteRange{off, off + 63})
				if e != nil || rd == nil {
					t.Fatal("native representation reader unavailable", e)
				}
				var got []byte
				for {
					p, e := rd.next()
					if e == io.EOF {
						break
					}
					if e != nil {
						rd.close()
						t.Fatal(e)
					}
					got = append(got, p...)
				}
				rd.close()
				if !bytes.Equal(got, b[off:off+64]) {
					t.Fatal("native store prefix")
				}
			}
			q, e := s.Verify(true)
			if e != nil || !q.OK() {
				t.Fatal("native deep verify", e, q.Issues)
			}
		})
	}
}
