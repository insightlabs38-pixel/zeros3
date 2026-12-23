package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type j140Block struct {
	start, end int
	groups     int
	sha        [32]byte
}

func j140Scan(t *testing.T, b []byte) ([32]byte, int) {
	t.Helper()
	h := sha256.New()
	sc, _, apply, e := scanJournalGroups(bytes.NewReader(b), 0, int64(len(b)), 0, false, func(r journalRecord) error {
		h.Write(binary.LittleEndian.AppendUint64(nil, r.seq))
		h.Write([]byte{r.recType})
		x := sha256.Sum256(r.payload)
		h.Write(x[:])
		return nil
	})
	if e != nil || apply != nil || sc.Damage != nil || sc.ValidEnd != int64(len(b)) {
		t.Fatalf("valid grouped native scan %+v %v %v", sc, e, apply)
	}
	var z [32]byte
	h.Sum(z[:0])
	return z, sc.Frames
}
func j140Blocks(t *testing.T, b []byte, target int) ([]j140Block, int) {
	t.Helper()
	_, pos, e := journalGroupHeader(bytes.NewReader(b))
	if e != nil {
		t.Fatal(e)
	}
	start := int(pos.end)
	n := 0
	var out []j140Block
	total := 0
	flush := func(end int) {
		if end == start {
			return
		}
		out = append(out, j140Block{start, end, n, sha256.Sum256(b[start:end])})
		start = end
		n = 0
	}
	for pos.end < int64(len(b)) {
		off := int(pos.end)
		if off+journalGroupBegin > len(b) {
			t.Fatal("partial group")
		}
		size, count, ok := journalGroupGeometry(b[off:off+journalGroupBegin], pos)
		if !ok || size > len(b)-off || size > maxPackedChunkBytes {
			t.Fatal("valid native group geometry beyond prototype")
		}
		next, ok := journalGroupSealed(b[off:off+size], pos, count)
		if !ok {
			t.Fatal("native complete group")
		}
		if n > 0 && off+size-start > target {
			flush(off)
		}
		n++
		total++
		pos = next
	}
	flush(len(b))
	return out, total
}
func j140Pack(t *testing.T, s *Store, b []byte, frameSHA [32]byte, target int) {
	t.Helper()
	blocks, groups := j140Blocks(t, b, target)
	c := newPackCompressor()
	c.static = true
	c.num = true
	build, e := s.newPackBuilder(tierHot, c, len(blocks))
	if e != nil {
		t.Fatal(e)
	}
	var seen = map[[32]byte]bool{}
	at, cpu := time.Now(), heat93CPU()
	for _, p := range blocks {
		if !seen[p.sha] {
			build.Add(p.sha, b[p.start:p.end])
			seen[p.sha] = true
		}
	}
	p, _, e := build.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(p)
	encCPU, encWall := heat93CPU()-cpu, time.Since(at)
	info, es, e := verifyPackFile(p)
	if e != nil {
		t.Fatal(e)
	}
	idx := map[[32]byte]packEntry{}
	for _, r := range es {
		idx[r.sha] = r
	}
	st := &packState{packs: []packInfo{info}}
	// Serialize original file header and complete-group span directory.
	whole := sha256.Sum256(b)
	dir := append([]byte("J2140"), whole[:]...)
	dir = append(dir, b[:journalGroupFile]...)
	dir = binary.AppendUvarint(dir, uint64(len(blocks)))
	for _, q := range blocks {
		dir = append(dir, q.sha[:]...)
		dir = binary.AppendUvarint(dir, uint64(q.end-q.start))
		dir = binary.AppendUvarint(dir, uint64(q.groups))
	}
	d := dir[5:]
	if !bytes.Equal(d[:32], whole[:]) {
		t.Fatal("root")
	}
	d = d[32:]
	out := bytes.Clone(d[:journalGroupFile])
	d = d[journalGroupFile:]
	get := func() int {
		n, k := binary.Uvarint(d)
		if k <= 0 {
			t.Fatal("directory integer")
		}
		d = d[k:]
		return int(n)
	}
	count := get()
	if count != len(blocks) {
		t.Fatal("directory count")
	}
	read := func(id [32]byte) []byte {
		r, ok := idx[id]
		if !ok {
			t.Fatal("missing exact physical block")
		}
		q, e := st.readPacked(id, packLoc{pack: 0, tier: tierHot, codec: r.codec, logical: r.logical, stored: r.stored, off: r.off})
		if e != nil {
			t.Fatal(e)
		}
		return q
	}
	at, cpu = time.Now(), heat93CPU()
	for i := 0; i < count; i++ {
		var id [32]byte
		copy(id[:], d[:32])
		d = d[32:]
		n, g := get(), get()
		if id != blocks[i].sha || n != blocks[i].end-blocks[i].start || g != blocks[i].groups {
			t.Fatal("directory exact group mapping")
		}
		q := read(id)
		if len(q) != n {
			t.Fatal("block length")
		}
		out = append(out, q...)
	}
	if len(d) != 0 || !bytes.Equal(out, b) || sha256.Sum256(out) != whole {
		t.Fatal("exact grouped log restored")
	}
	after, _ := j140Scan(t, out)
	if after != frameSHA {
		t.Fatal("native frame sequence identity")
	}
	decCPU, decWall := heat93CPU()-cpu, time.Since(at)
	r := rand.New(rand.NewPCG(140, 2))
	var fetched int64
	at, cpu = time.Now(), heat93CPU()
	for range 32 {
		i := r.IntN(len(blocks))
		z := blocks[i]
		q := read(z.sha)
		if !bytes.Equal(q, b[z.start:z.end]) {
			t.Fatal("exact selected group block")
		}
		fetched += int64(idx[z.sha].stored)
	}
	t.Logf("target=%d groups=%d blocks=%d raw=%d pack=%d directory=%d total=%d encodeCPU=%s encodeWall=%s verifyCPU=%s verifyWall=%s selected_blocks_CPU=%s selectedWall=%s selected_encoded=%d rawSHA=%x", target, groups, len(blocks), len(b), info.size, len(dir), info.size+int64(len(dir)), encCPU, encWall, decCPU, decWall, heat93CPU()-cpu, time.Since(at), fetched, whole)
}
func TestBacklogGrouped140(t *testing.T) {
	b, e := os.ReadFile(os.Getenv("ZEROS3_HISTORY125_BASE"))
	if e != nil || len(b) < 8<<20 {
		t.Fatal(e)
	}
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	for _, workers := range []int{1, 16} {
		t.Run(fmt.Sprint(workers), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			var wg sync.WaitGroup
			errs := make(chan error, workers)
			at, cpu := time.Now(), heat93CPU()
			for w := 0; w < workers; w++ {
				wg.Add(1)
				go func(w int) {
					defer wg.Done()
					for i := w; i < 3000; i += workers {
						off := i * 1024
						n := 256 + int(b[off])
						q := b[off : off+n]
						key := fmt.Sprintf("pkg/%05d.json", i)
						done := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(q), true, ingestOptions{size: int64(len(q)), overlapFlush: true})
						if e == nil {
							_, e = s.commitIngested("b", key, ing, "application/json", nil, putCondition{})
						}
						done()
						if e != nil {
							errs <- e
							return
						}
					}
				}(w)
			}
			wg.Wait()
			close(errs)
			for e := range errs {
				if e != nil {
					t.Fatal(e)
				}
			}
			t.Logf("workers=%d ingestCPU=%s wall=%s", workers, heat93CPU()-cpu, time.Since(at))
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			raw, e := os.ReadFile(filepath.Join(dir, "journal", "visibility.log"))
			if e != nil {
				t.Fatal(e)
			}
			h, frames := j140Scan(t, raw)
			t.Logf("frames=%d physical_raw=%d frameSHA=%x", frames, len(raw), h)
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			heat93Verify(t, s)
			var z bytes.Buffer
			f, e := flate.NewWriter(&z, flate.BestCompression)
			if e != nil {
				t.Fatal(e)
			}
			f.Write(raw)
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
			rr := flate.NewReader(bytes.NewReader(z.Bytes()))
			rest, e := io.ReadAll(rr)
			rr.Close()
			if e != nil || !bytes.Equal(rest, raw) {
				t.Fatal("whole baseline exact")
			}
			t.Logf("whole_deflate_bytes=%d", z.Len())
			for _, target := range []int{16 << 10, 64 << 10, 128 << 10} {
				j140Pack(t, s, raw, h, target)
			}
		})
	}
}
