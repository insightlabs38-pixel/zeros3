package main

import (
	"bufio"
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"sort"
	"testing"
	"time"
)

type cd390Rows [2]map[string][]byte
type cd390Gen struct {
	raw, tail []byte
	rows      cd390Rows
	pages     [][]byte
}

func cd390Capture(t *testing.T, s *Store) cd390Gen {
	t.Helper()
	if e := s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	g := s.ns.gen
	if g == nil || !g.meta.Published {
		t.Fatal("native checkpoint absent")
	}
	st, e := g.f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	raw := make([]byte, st.Size())
	if _, e = g.f.ReadAt(raw, 0); e != nil {
		t.Fatal(e)
	}
	if sha256.Sum256(raw[:len(raw)-32]) != [32]byte(raw[len(raw)-32:]) {
		t.Fatal("native hash")
	}
	_, off, e := readNSGenTrailer(g.f, st.Size()-32)
	if e != nil {
		t.Fatal(e)
	}
	out := cd390Gen{raw: raw, tail: bytes.Clone(raw[off:])}
	obj, hist := g.tables()
	for j, tab := range []*nsTable{obj, hist} {
		out.rows[j] = map[string][]byte{}
		for it := tab.iter(""); it.ok; it.next() {
			out.rows[j][string(it.key)] = bytes.Clone(it.payload)
			if it.err != nil {
				t.Fatal(it.err)
			}
		}
		for i := 0; i < tab.pages(); i++ {
			p, e := tab.readPage(i, nil)
			if e != nil {
				t.Fatal(e)
			}
			out.pages = append(out.pages, p)
		}
		if len(out.rows[j]) != tab.dir.Rows {
			t.Fatal("row count")
		}
	}
	return out
}
func cd390Zip(t *testing.T, p []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	w, e := flate.NewWriter(&b, flate.BestSpeed)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write(p); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func cd390Unzip(t *testing.T, p []byte) []byte {
	t.Helper()
	r := flate.NewReader(bytes.NewReader(p))
	defer r.Close()
	q, e := io.ReadAll(r)
	if e != nil {
		t.Fatal(e)
	}
	return q
}

// A reference row delta with exact keyed byte payloads and tombstones. Each
// generation separately binds its original complete native trailer and digest.
func cd390Delta(prev, next cd390Rows) []byte {
	var b []byte
	for j := range next {
		keys := map[string]bool{}
		for k, v := range next[j] {
			if old, ok := prev[j][k]; !ok || !bytes.Equal(old, v) {
				keys[k] = true
			}
		}
		for k := range prev[j] {
			if _, ok := next[j][k]; !ok {
				keys[k] = true
			}
		}
		order := make([]string, 0, len(keys))
		for k := range keys {
			order = append(order, k)
		}
		sort.Strings(order)
		b = binary.AppendUvarint(b, uint64(len(order)))
		for _, k := range order {
			b = binary.AppendUvarint(b, uint64(len(k)))
			b = append(b, k...)
			if p, ok := next[j][k]; ok {
				b = binary.AppendUvarint(b, uint64(len(p))+1)
				b = append(b, p...)
			} else {
				b = binary.AppendUvarint(b, 0)
			}
		}
	}
	return b
}
func cd390Apply(t *testing.T, state *cd390Rows, b []byte) {
	t.Helper()
	num := func() uint64 {
		x, n := binary.Uvarint(b)
		if n <= 0 {
			t.Fatal("bad reference")
		}
		b = b[n:]
		return x
	}
	take := func(n uint64) []byte {
		if n > uint64(len(b)) {
			t.Fatal("short reference")
		}
		p := b[:n]
		b = b[n:]
		return p
	}
	for j := range state {
		if state[j] == nil {
			state[j] = map[string][]byte{}
		}
		for n := num(); n > 0; n-- {
			k := string(take(num()))
			sz := num()
			if sz == 0 {
				delete(state[j], k)
			} else {
				state[j][k] = bytes.Clone(take(sz - 1))
			}
		}
	}
	if len(b) != 0 {
		t.Fatal("trailing reference")
	}
}
func cd390Rebuild(t *testing.T, state cd390Rows, tail []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	out := &nsFileOut{bw: bufio.NewWriter(&b), h: sha256.New()}
	if _, e := io.WriteString(out, nsGenMagic); e != nil {
		t.Fatal(e)
	}
	for _, rows := range state {
		order := make([]string, 0, len(rows))
		for k := range rows {
			order = append(order, k)
		}
		sort.Strings(order)
		w := &nsTableWriter{out: out}
		for _, k := range order {
			if e := w.add([]byte(k), rows[k]); e != nil {
				t.Fatal(e)
			}
		}
		if e := w.flush(); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := out.bw.Write(tail); e != nil {
		t.Fatal(e)
	}
	if e := out.bw.Flush(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func cd390Put(s *Store, k string, p []byte) error {
	done := s.beginOp()
	defer done()
	ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p))})
	if e != nil {
		return e
	}
	_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
	return e
}
func TestBacklogCheckpointDelta390(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.mu.Lock()
	s.ns.auto = false
	s.mu.Unlock()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const keys = 8192
	for i := 0; i < keys; i++ {
		if e = cd390Put(s, fmt.Sprintf("k/%06d", i*2), []byte(fmt.Sprintf("native fixture %03d", i%47))); e != nil {
			t.Fatal(e)
		}
	}
	var state, prev cd390Rows
	pagePool := map[[32]byte][]byte{}
	cdcPool := map[[32]byte][]byte{}
	var fullRaw, fullZip, rowZip, pageZip, cdcZip, prevPage, prevCDC int
	for epoch := 0; epoch <= 6; epoch++ {
		if epoch > 0 {
			for i := 0; i < 82; i++ {
				k := (i*97 + epoch*13) % keys
				if e = cd390Put(s, fmt.Sprintf("k/%06d", k*2), []byte(fmt.Sprintf("updated %d/%d", epoch, i))); e != nil {
					t.Fatal(e)
				}
			}
			if epoch >= 4 {
				for i := 0; i < 82; i++ {
					k := (i*113 + epoch*17) % keys
					if e = cd390Put(s, fmt.Sprintf("k/%06d", k*2+1), []byte("insert")); e != nil {
						t.Fatal(e)
					}
				}
				for i := 0; i < 41; i++ {
					k := (i*131 + epoch*11) % keys
					if e = s.DeleteObject("b", fmt.Sprintf("k/%06d", k*2)); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
		g := cd390Capture(t, s)
		fullRaw += len(g.raw)
		fullZip += len(cd390Zip(t, g.raw)) + 8
		delta := cd390Delta(prev, g.rows)
		compressed := cd390Zip(t, delta)
		tail := cd390Zip(t, g.tail)
		// Lengths, original generation SHA, and separately charged native trailer.
		rowZip += len(compressed) + len(tail) + 48
		at := time.Now()
		cd390Apply(t, &state, cd390Unzip(t, compressed))
		rebuilt := cd390Rebuild(t, state, cd390Unzip(t, tail))
		restore := time.Since(at)
		if !bytes.Equal(rebuilt, g.raw) {
			t.Fatal("full native byte replay", epoch, len(rebuilt), len(g.raw))
		}
		var pbuf bytes.Buffer
		pbuf.WriteString(nsGenMagic)
		for _, p := range g.pages {
			sum := sha256.Sum256(p)
			if pagePool[sum] == nil {
				pagePool[sum] = cd390Zip(t, p)
				pageZip += len(pagePool[sum]) + 36
			}
			pageZip += 32
			q := cd390Unzip(t, pagePool[sum])
			if sha256.Sum256(q) != sum {
				t.Fatal("page proof")
			}
			pbuf.Write(q)
		}
		pageZip += len(tail) + 48
		pbuf.Write(g.tail)
		if !bytes.Equal(pbuf.Bytes(), g.raw) {
			t.Fatal("page replay")
		}
		var cbuf bytes.Buffer
		c := newCDCChunker(bytes.NewReader(g.raw))
		for {
			p, e := c.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			sum := sha256.Sum256(p)
			if cdcPool[sum] == nil {
				cdcPool[sum] = cd390Zip(t, p)
				cdcZip += len(cdcPool[sum]) + 36
			}
			cdcZip += 32
			q := cd390Unzip(t, cdcPool[sum])
			if sha256.Sum256(q) != sum {
				t.Fatal("cdc proof")
			}
			cbuf.Write(q)
		}
		c.release()
		cdcZip += 48
		if !bytes.Equal(cbuf.Bytes(), g.raw) {
			t.Fatal("cdc replay")
		}
		// The reconstructed generation is also accepted by its unchanged native
		// reader and full SHA check, not merely a reference decoder.
		f, e := os.CreateTemp(dir, "replay-")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write(rebuilt); e != nil {
			t.Fatal(e)
		}
		if e = f.Sync(); e != nil {
			t.Fatal(e)
		}
		ng, verify, e := openNSGen(f, s.ns.cache)
		if e != nil {
			t.Fatal(e)
		}
		if e = verify(); e != nil {
			t.Fatal(e)
		}
		ng.release()
		os.Remove(f.Name())
		t.Logf("epoch=%d rows_current=%d rows_history=%d native_generation=%d trailer=%d row_delta_raw=%d row_delta_zip=%d page_increment=%d cdc_increment=%d full_raw_total=%d full_zip_total=%d page_zip_total=%d cdc_zip_total=%d row_zip_total=%d exact_row_replay=%v", epoch, len(g.rows[0]), len(g.rows[1]), len(g.raw), len(g.tail), len(delta), len(compressed), pageZip-prevPage, cdcZip-prevCDC, fullRaw, fullZip, pageZip, cdcZip, rowZip, restore)
		prev = g.rows
		prevPage = pageZip
		prevCDC = cdcZip
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
}
