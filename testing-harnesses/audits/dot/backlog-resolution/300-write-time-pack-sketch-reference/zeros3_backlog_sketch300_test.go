package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

type sk300seg struct {
	h uint64
	n uint32
}
type sk300row struct {
	once     sync.Once
	captured bool
	data     []byte
	seg      []sk300seg
}

func sk300cuts(data []byte) []sk300seg {
	var out []sk300seg
	var last uint32
	for _, c := range refScales[sketchScale].cuts(nil, data) {
		if c.h%sketchShare == 0 {
			out = append(out, sk300seg{c.h, c.end - last})
		}
		last = c.end
	}
	return out
}

// Test-only cost hints. The capture is not a physical proof: actual native
// stage verification and packaging remain unchanged in both arms.
func sk300encode(id string, entries []packEntry, rows map[[32]byte]*sk300row) ([]byte, int, int64) {
	b := binary.AppendUvarint(nil, uint64(len(id)))
	b = append(b, id...)
	b = binary.AppendUvarint(b, uint64(len(entries)))
	missing := 0
	var missingBytes int64
	for _, e := range entries {
		if isPackDict(e.codec) {
			b = append(b, 0)
			continue
		}
		r := rows[e.sha]
		if r == nil || !r.captured {
			b = append(b, 0)
			missing++
			missingBytes += int64(e.logical)
			continue
		}
		b = append(b, 1)
		b = binary.AppendUvarint(b, uint64(len(r.seg)))
		for _, v := range r.seg {
			b = binary.LittleEndian.AppendUint64(b, v.h)
			b = binary.AppendUvarint(b, uint64(v.n))
		}
	}
	h := sha256.Sum256(b)
	return append(b, h[:]...), missing, missingBytes
}
func sk300load(b []byte, id string, entries []packEntry, st *packState, u packUsage, raw float64) (*packSketch, int64, error) {
	fail := func() (*packSketch, int64, error) { return nil, 0, fmt.Errorf("bad reference hint") }
	if len(b) < 32 {
		return fail()
	}
	sum := sha256.Sum256(b[:len(b)-32])
	if !bytes.Equal(sum[:], b[len(b)-32:]) {
		return fail()
	}
	b = b[:len(b)-32]
	readU := func() (uint64, bool) {
		n, k := binary.Uvarint(b)
		if k <= 0 {
			return 0, false
		}
		b = b[k:]
		return n, true
	}
	n, ok := readU()
	if !ok || n > uint64(len(b)) || string(b[:n]) != id {
		return fail()
	}
	b = b[n:]
	n, ok = readU()
	if !ok || n != uint64(len(entries)) {
		return fail()
	}
	var pages, rel int64
	for _, e := range entries {
		if isRefRecord(e.codec) {
			pages += int64(e.stored)
		} else if isRelRecord(e.codec) {
			rel += int64(e.logical)
		}
	}
	var k packSketch
	var readBytes int64
	h := &packHandles{}
	defer h.close()
	for _, e := range entries {
		if len(b) == 0 {
			return fail()
		}
		flag := b[0]
		b = b[1:]
		if isPackDict(e.codec) {
			if flag != 0 {
				return fail()
			}
			continue
		}
		ord := int32(len(k.recs))
		k.recs = append(k.recs, e.sha)
		per := float64(e.stored) / float64(e.logical)
		if e.codec == packCodecRaw {
			per = raw
		} else if isRelRecord(e.codec) {
			per += float64(pages) / float64(rel)
		}
		var cuts []sk300seg
		switch flag {
		case 0:
			data, err := st.readPackedH(e.sha, packLoc{pack: u.idx, tier: u.tier, codec: e.codec, logical: e.logical, stored: e.stored, off: e.off}, h)
			if err != nil {
				return nil, 0, err
			}
			readBytes += int64(e.logical)
			cuts = sk300cuts(data)
		case 1:
			m, ok := readU()
			if !ok || m > uint64(len(b))/9 {
				return fail()
			}
			cuts = make([]sk300seg, 0, m)
			for i := uint64(0); i < m; i++ {
				if len(b) < 8 {
					return fail()
				}
				x := binary.LittleEndian.Uint64(b)
				b = b[8:]
				nn, ok := readU()
				if !ok || nn == 0 || nn > uint64(e.logical) || x%sketchShare != 0 {
					return fail()
				}
				cuts = append(cuts, sk300seg{x, uint32(nn)})
			}
		default:
			return fail()
		}
		for _, c := range cuts {
			k.segs = append(k.segs, sketchSeg{c.h, ord, float32(per * float64(c.n) * sketchShare)})
		}
	}
	if len(b) != 0 {
		return fail()
	}
	return &k, readBytes, nil
}
func sk300Panel(t *testing.T, name string, paths []string, limit int, compress bool) {
	rows := map[[32]byte]*sk300row{}
	var batch []compactCandidate
	for _, path := range paths {
		data, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if limit > 0 {
			data = data[:min(limit, len(data))]
		}
		c := newCDCChunker(bytes.NewReader(data))
		for {
			v, e := c.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.Sum256(v)
			if rows[h] == nil {
				rows[h] = &sk300row{data: bytes.Clone(v)}
				batch = append(batch, compactCandidate{sum: h, size: int64(len(v))})
			}
		}
		c.release()
	}
	for rep := 0; rep < 3; rep++ {
		var id0 string
		for j := 0; j < 2; j++ {
			capture := (rep+j)%2 == 1
			for _, r := range rows {
				r.once = sync.Once{}
				r.seg = nil
				r.captured = false
			}
			storeDir := t.TempDir()
			s, e := OpenStore(storeDir)
			if e != nil {
				t.Fatal(e)
			}
			read := func(h [32]byte) ([]byte, error) {
				r := rows[h]
				if r == nil {
					return nil, fmt.Errorf("source missing")
				}
				if capture {
					r.once.Do(func() { r.seg = sk300cuts(r.data); r.captured = true })
				}
				return r.data, nil
			}
			at := time.Now()
			path, _, e := s.stagePack(tierHot, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(compress, 0))
			if e != nil {
				t.Fatal(e)
			}
			info, es, e := verifyPackFile(path)
			if e != nil {
				t.Fatal(e)
			}
			info, e = s.publishPack(tierHot, path, es)
			if e != nil {
				t.Fatal(e)
			}
			stage := time.Since(at)
			if id0 != "" && id0 != info.id {
				t.Fatal("native pack identity", id0, info.id)
			}
			id0 = info.id
			st := s.packSnap()
			u := packUsage{tier: tierHot, ID: info.id, Tier: "hot"}
			found := false
			for i, v := range st.packs {
				if v.id == info.id {
					u.idx = int32(i)
					found = true
					break
				}
			}
			if !found {
				t.Fatal("native locator")
			}
			_, es, e = loadPackFile(st.packs[u.idx].path)
			if e != nil {
				t.Fatal(e)
			}
			at = time.Now()
			stock, e := st.sketch(u, .75)
			if e != nil {
				t.Fatal(e)
			}
			native := time.Since(at)
			if !capture {
				t.Logf("family=%s rep=%d capture=false pack=%s stage=%s native_sketch=%s", name, rep, info.id, stage, native)
				s.Close()
				continue
			}
			at = time.Now()
			hint, missing, missingBytes := sk300encode(info.id, es, rows)
			encode := time.Since(at)
			file := filepath.Join(t.TempDir(), "hints")
			at = time.Now()
			if e = os.WriteFile(file, hint, 0600); e != nil {
				t.Fatal(e)
			}
			f, e := os.OpenFile(file, os.O_RDWR, 0600)
			if e != nil {
				t.Fatal(e)
			}
			if e = f.Sync(); e != nil {
				t.Fatal(e)
			}
			f.Close()
			if e = syncDir(filepath.Dir(file)); e != nil {
				t.Fatal(e)
			}
			persist := time.Since(at)
			s.Close()
			s, e = OpenStore(storeDir)
			if e != nil {
				t.Fatal(e)
			}
			st = s.packSnap()
			found = false
			for i, v := range st.packs {
				if v.id == info.id {
					u.idx = int32(i)
					found = true
					break
				}
			}
			if !found {
				t.Fatal("reopened native pack")
			}
			pi, verified, e := verifyPackFile(st.packs[u.idx].path)
			if e != nil || pi.id != info.id || !slices.Equal(es, verified) {
				t.Fatal("reopen full native pack proof", e)
			}
			at = time.Now()
			b, e := os.ReadFile(file)
			if e != nil {
				t.Fatal(e)
			}
			got, n, e := sk300load(b, info.id, es, st, u, .75)
			restore := time.Since(at)
			if e != nil || n != missingBytes || !slices.Equal(got.recs, stock.recs) || !slices.Equal(got.segs, stock.segs) {
				t.Fatal("exact current priced sketch", e, n, missingBytes)
			}
			// A different raw pricing input yields the same result as a new native scan.
			second, e := st.sketch(u, .98)
			if e != nil {
				t.Fatal(e)
			}
			v, _, e := sk300load(b, info.id, es, st, u, .98)
			if e != nil || !slices.Equal(v.segs, second.segs) || !slices.Equal(v.recs, second.recs) {
				t.Fatal("exact repricing", e)
			}
			t.Logf("family=%s rep=%d capture=true pack=%s pack_bytes=%d records=%d samples=%d hint_bytes=%d missing=%d fallback_logical=%d stage=%s hint_encode=%s hint_persist=%s native_sketch=%s hint_read=%s", name, rep, info.id, info.size, len(got.recs), len(got.segs), len(b), missing, n, stage, encode, persist, native, restore)
			s.Close()
		}
	}
}
func TestBacklogSketch300(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_300_ROOT")
	for _, c := range []struct {
		name  string
		paths []string
		limit int
		comp  bool
	}{
		{"text", []string{filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"), filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt")}, 6 << 20, true},
		{"numeric", []string{filepath.Join(root, "arrays108/fixtures/ersst-sst-hold-4-180.bin"), filepath.Join(root, "arrays108/fixtures/rasm-tair-hold-8-275.bin")}, 0, true},
		{"raw", []string{"/tmp/zs283-corpus/hiredis-l1.pack", "/tmp/zs283-corpus/hiredis-l9.pack"}, 6 << 20, false},
	} {
		t.Run(c.name, func(t *testing.T) { sk300Panel(t, c.name, c.paths, c.limit, c.comp) })
	}
}
