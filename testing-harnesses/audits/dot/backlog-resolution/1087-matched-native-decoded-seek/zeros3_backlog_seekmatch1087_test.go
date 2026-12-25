package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"slices"
	"testing"
	"time"
)

type seekCount1087 struct {
	r     io.ReaderAt
	n     int64
	calls int
}

func (c *seekCount1087) ReadAt(p []byte, off int64) (int, error) {
	n, e := c.r.ReadAt(p, off)
	c.n += int64(n)
	c.calls++
	return n, e
}
func TestBacklogSeekMatch1087(t *testing.T) {
	const origin = "a77ffc89b04d40ee726adf82bcd567d10582fca827895f83b20bda61043c4ae7"
	const diff = "56d999ca053fe00efedf6a3d6f09fc87eb3897b0883adc7c35cdf6d007b17aa6"
	f, e := os.Open("/tmp/zs-oci1057-corpus/" + origin + ".gz")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil || hex.EncodeToString(h.Sum(nil)) != origin {
		t.Fatal("original", e)
	}
	f.Seek(0, 0)
	head, e := repDFGzipHeader(f)
	if e != nil {
		t.Fatal(e)
	}
	rawLen := st.Size() - int64(len(head)) - 8
	w := repDFNewWindow(64 << 10)
	br := &build1065{w: w, h: sha256.New(), limit: 512 << 20, lists: []index1065{{Origin: origin, DiffID: diff, Span: 4 << 20}}}
	rr, e := repDFStreamParse(io.NewSectionReader(f, int64(len(head)), rawLen), w, br, repDFOptions{MaxBlocks: 1 << 18})
	if e != nil {
		t.Fatal(e)
	}
	if e = br.flush(); e != nil {
		t.Fatal(e)
	}
	if rr.Plain != 280243712 || rr.Consumed != rawLen || hex.EncodeToString(br.h.Sum(nil)) != diff {
		t.Fatal("plain proof")
	}
	wire, _, e := encodeIndex1069(br.lists[0], false)
	if e != nil {
		t.Fatal(e)
	}
	idxsum := sha256.Sum256(wire)
	origsum, e := decodeHexSHA256(origin)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	put := func(key string, r io.Reader, n int64, sum [32]byte, typ string) {
		end := s.beginOp()
		defer end()
		reserve, e := s.space.admit(dir, n)
		if e != nil {
			if errors.Is(e, errSpaceFloor) {
				t.Skipf("ordinary native floor denied: %v", e)
			}
			t.Fatal(e)
		}
		defer reserve.release()
		ing, e := s.ingestStream(reserve.wrap(r), true, ingestOptions{size: n, expected: &xdBaseRef{SHA: sum, Size: n}})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.commitIngested("b", key, ing, typ, nil, putCondition{}); e != nil {
			t.Fatal(e)
		}
	}
	at := time.Now()
	put("layer.gz", io.NewSectionReader(f, 0, st.Size()), st.Size(), origsum, "application/gzip")
	put("layer.index", bytes.NewReader(wire), int64(len(wire)), idxsum, "application/octet-stream")
	entries, e := s.captureSnapshotEntries("b", "")
	if e != nil || len(entries) != 2 {
		t.Fatal(e, len(entries))
	}
	id := newUUIDv7()
	if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); e != nil {
		t.Fatal(e)
	}
	publish := time.Since(at)
	for _, key := range []string{"layer.gz", "layer.index"} {
		if e = s.DeleteObject("b", key); e != nil {
			t.Fatal(e)
		}
	}
	s.Close()
	s = nil
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	view, e := s.SnapshotOpenView(id)
	if e != nil {
		t.Fatal(e)
	}
	defer view.Close()
	layer, e := view.open(&view.d.Entries[0])
	if e != nil || layer.Key != "layer.gz" {
		t.Fatal("layer", e)
	}
	idx, e := view.open(&view.d.Entries[1])
	if e != nil || idx.Key != "layer.index" {
		t.Fatal("index", e)
	}
	verify := func(r *SnapshotFile, sum [32]byte) {
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(r, 0, r.Size))
		if e != nil || n != r.Size || [32]byte(h.Sum(nil)) != sum {
			t.Fatal("native full verification", e, n)
		}
	}
	at = time.Now()
	verify(layer, origsum)
	verify(idx, idxsum)
	full := time.Since(at)
	ci := &seekCount1087{r: idx}
	rows, base, e := openIndex1069(ci, idx.Size, origin, diff)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("seekmatch1087 published_ns=%d native_reopen_verify_ns=%d source_bytes=%d index_bytes=%d table_read=%d table_calls=%d", publish.Nanoseconds(), full.Nanoseconds(), layer.Size, idx.Size, ci.n, ci.calls)
	for qno, o := range []int64{1000, 35030464, 140121856, 280178176} {
		// Independent original file oracle once; both measured arms use identical pinned native source reader.
		ow := repDFNewWindow(64 << 10)
		oracle := &range1065{w: ow, lo: o, hi: o + 4096}
		_, oe := repDFStreamParseAt1065(io.NewSectionReader(f, int64(len(head)), rawLen), ow, oracle, repDFOptions{MaxBlocks: 1 << 18}, 0)
		if !errors.Is(oe, enough1065) {
			t.Fatal("oracle", oe)
		}
		i, _ := slices.BinarySearchFunc(rows, o, func(c rowIdx1069, o int64) int {
			if c.off < uint64(o) {
				return -1
			}
			if c.off > uint64(o) {
				return 1
			}
			return 0
		})
		if i == len(rows) || rows[i].off > uint64(o) {
			i--
		}
		if i < 0 {
			t.Fatal("seek row")
		}
		row := rows[i]
		for trial := 0; trial < 3; trial++ {
			for j := 0; j < 2; j++ {
				arm := (j + trial + qno) % 2
				cl := &seekCount1087{r: layer}
				before := ci.n
				at := time.Now()
				var got []byte
				if arm == 0 {
					ww := repDFNewWindow(64 << 10)
					r := &range1065{w: ww, lo: o, hi: o + 4096}
					_, e = repDFStreamParseAt1065(io.NewSectionReader(cl, int64(len(head)), rawLen), ww, r, repDFOptions{MaxBlocks: 1 << 18}, 0)
					got = r.value
				} else {
					b := make([]byte, row.n)
					if _, e = ci.ReadAt(b, base+int64(row.at)); e != nil || sha256.Sum256(b) != row.sha {
						t.Fatal("selected dictionary", e)
					}
					q := flate.NewReader(bytes.NewReader(b))
					dict, de := io.ReadAll(io.LimitReader(q, (32<<10)+1))
					q.Close()
					if de != nil || len(dict) != int(min(int64(row.off), 32<<10)) {
						t.Fatal("dict", de)
					}
					ww := repDFNewWindow(64 << 10)
					ww.n = int64(row.off) - int64(len(dict))
					ww.Write(dict)
					r := &range1065{w: ww, lo: o, hi: o + 4096, at: int64(row.off)}
					off := int64(row.bit / 8)
					_, e = repDFStreamParseAt1065(io.NewSectionReader(cl, int64(len(head))+off, rawLen-off), ww, r, repDFOptions{MaxBlocks: 1 << 18}, uint(row.bit%8))
					got = r.value
				}
				wall := time.Since(at)
				if !errors.Is(e, enough1065) || !bytes.Equal(got, oracle.value) {
					t.Fatal("matched range", o, arm, e)
				}
				t.Logf("seekmatch1087 offset=%d trial=%d arm=%d source_requested=%d calls=%d selected_sidecar=%d ns=%d", o, trial, arm, cl.n, cl.calls, ci.n-before, wall.Nanoseconds())
			}
		}
	}
}
