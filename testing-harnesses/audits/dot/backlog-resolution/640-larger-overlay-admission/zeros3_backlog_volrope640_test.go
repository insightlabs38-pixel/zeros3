package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

type oracle640 struct {
	bs     int
	blocks [][]byte
	kind   []uint8
}

func (o *oracle640) put(off int64, body []byte) {
	for len(body) > 0 {
		b, in := int(off/int64(o.bs)), int(off%int64(o.bs))
		if o.blocks[b] == nil {
			o.blocks[b] = make([]byte, o.bs)
		}
		n := copy(o.blocks[b][in:], body)
		if volIsZero(o.blocks[b]) {
			o.kind[b] = volZero
		} else {
			o.kind[b] = volData
		}
		off += int64(n)
		body = body[n:]
	}
}
func (o *oracle640) clr(b, n int, k uint8) {
	for i := b; i < b+n; i++ {
		o.blocks[i] = nil
		o.kind[i] = k
	}
}
func (o *oracle640) read(p []byte, off int64) {
	clear(p)
	for len(p) > 0 {
		b, in := int(off/int64(o.bs)), int(off%int64(o.bs))
		n := min(len(p), o.bs-in)
		if o.blocks[b] != nil {
			copy(p[:n], o.blocks[b][in:in+n])
		}
		off += int64(n)
		p = p[n:]
	}
}
func (o *oracle640) extents() []VolumeExtent {
	var out []VolumeExtent
	for i, k := range o.kind {
		if k == volHole {
			continue
		}
		e := VolumeExtent{int64(i * o.bs), int64(o.bs), k == volZero}
		if j := len(out) - 1; j >= 0 && out[j].Off+out[j].Len == e.Off && out[j].Zero == e.Zero {
			out[j].Len += e.Len
		} else {
			out = append(out, e)
		}
	}
	return out
}
func check640(t *testing.T, r io.ReaderAt, o *oracle640, off int64, buf, want []byte) {
	t.Helper()
	n, e := r.ReadAt(buf, off)
	if n != len(buf) || e != nil {
		t.Fatal("native range", off, n, e)
	}
	o.read(want, off)
	if !bytes.Equal(buf, want) {
		t.Fatal("exact logical range", off)
	}
}
func TestBacklogVolumePendingLeaves640(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_640_TS"), "3.9.10.tgz"))
	if e != nil {
		t.Fatal(e)
	}
	for _, profile := range []struct {
		bs, blocks, edits int
		pattern           string
	}{{4096, 32768, 12000, "random"}, {4096, 32768, 12000, "ascending"}, {65536, 16384, 7000, "random"}, {4096, 16384, 7000, "random"}, {65536, 32768, 12000, "random"}} {
		t.Run(fmt.Sprintf("%d-%s-%d", profile.bs, profile.pattern, profile.edits), func(t *testing.T) {
			bs, blocks := profile.bs, profile.blocks
			size := int64(bs) * int64(blocks)
			o := &oracle640{bs: bs, blocks: make([][]byte, blocks), kind: make([]uint8, blocks)}
			geo := VolumeGeometry{Block: bs, Fanout: 64}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			r, e := s.VolumeCreate(size, geo)
			if e != nil {
				t.Fatal(e)
			}
			w, e := s.VolumeOpenWriter(r.Volume, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer w.Close()
			n := min(len(raw), 2<<20) / bs * bs
			body := raw[:n]
			if k, e := w.WriteAt(body, 0); e != nil || k != n {
				t.Fatal("native seed write", e, k)
			}
			o.put(0, body)
			head, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			rng := rand.New(rand.NewPCG(uint64(bs), 634))
			perm := rng.Perm(profile.edits)
			buf, want := make([]byte, bs+113), make([]byte, bs+113)
			clear640 := func(b, n int, k uint8) {
				var e error
				if k == volZero {
					e = w.WriteZeroes(int64(b)*int64(bs), int64(n)*int64(bs))
				} else {
					e = w.Discard(int64(b)*int64(bs), int64(n)*int64(bs))
				}
				if e != nil {
					t.Fatal("native volume edit", e)
				}
				o.clr(b, n, k)
			}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			for i := 0; i < profile.edits; i++ {
				index := i
				if profile.pattern == "random" {
					index = perm[i]
				}
				k := uint8(volZero)
				if i%2 == 0 {
					k = volHole
				}
				clear640(index*2, 1, k)
				if i%523 == 0 {
					off := int64(rng.IntN(blocks-4))*int64(bs) + 17
					check640(t, w, o, off, buf, want)
				}
			}
			field := reflect.ValueOf(w).Elem().FieldByName("pendLeaves")
			nativeCandidate := field.IsValid()
			promoted := nativeCandidate && !field.IsNil()
			if nativeCandidate && (promoted != (profile.pattern == "random" && profile.edits >= 12000)) {
				t.Fatal("adaptive native leaf admission", profile.pattern, promoted)
			}
			// Partial cross-block writes, range reads and subsequent hole/zero overwrites
			// exercise the pending lookup and clip path before canonical materialization.
			for i := 0; i < 128; i++ {
				b := rng.IntN(blocks - 6)
				off := int64(b*bs + bs - 31)
				v := make([]byte, 113)
				for j := range v {
					v[j] = byte((i+j)%251 + 1)
				}
				if k, e := w.WriteAt(v, off); e != nil || k != len(v) {
					t.Fatal("actual partial write", e, k)
				}
				o.put(off, v)
				check640(t, w, o, off, buf, want)
			}
			for i := 0; i < 512; i++ {
				b := rng.IntN(blocks - 16)
				n := rng.IntN(8) + 1
				k := uint8(volHole)
				if i%2 == 0 {
					k = volZero
				}
				clear640(b, n, k)
			}
			if e = w.Resize(size - int64(4*bs)); e != nil {
				t.Fatal(e)
			}
			o.clr(blocks-4, 4, volHole)
			if e = w.Resize(size); e != nil {
				t.Fatal(e)
			}
			runtime.ReadMemStats(&b)
			editWall := time.Since(start)
			// A real read of the pending representation after all operations.
			for i := 0; i < 64; i++ {
				off := int64(rng.IntN(blocks-4))*int64(bs) + 23
				check640(t, w, o, off, buf, want)
			}
			cstart := time.Now()
			r, e = w.Commit()
			if e != nil || r.Gen != head.Gen+1 {
				t.Fatal("native commit", e)
			}
			commitWall := time.Since(cstart)
			stats := w.LastCommit()
			if e = w.Close(); e != nil {
				t.Fatal(e)
			}
			rd, e := s.VolumeOpenReader(r.Volume, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer rd.Close()
			var ext []VolumeExtent
			if e = rd.Extents(func(x VolumeExtent) error { ext = append(ext, x); return nil }); e != nil {
				t.Fatal(e)
			}
			ex := o.extents()
			if !slices.Equal(ext, ex) {
				t.Fatal("exact native extents", len(ext), len(ex))
			}
			// Stream full logical data (sparse size never materialized on disk).
			buf, want = make([]byte, 1<<20), make([]byte, 1<<20)
			h := sha256.New()
			for off := int64(0); off < size; off += int64(len(buf)) {
				k := int(min(int64(len(buf)), size-off))
				check640(t, rd, o, off, buf[:k], want[:k])
				h.Write(buf[:k])
			}
			extentHash := sha256.New()
			for _, x := range ext {
				var b [17]byte
				binary.BigEndian.PutUint64(b[:8], uint64(x.Off))
				binary.BigEndian.PutUint64(b[8:16], uint64(x.Len))
				if x.Zero {
					b[16] = 1
				}
				extentHash.Write(b[:])
			}
			graph := sha256.New()
			graph.Write(r.tree.sum[:])
			for _, ref := range r.runs {
				graph.Write(ref.sum[:])
			}
			deep, e := s.Verify(true)
			if e != nil || !deep.OK() {
				t.Fatal("native complete store deep", e, deep.Issues)
			}
			t.Logf("native_exact bs=%d pattern=%s edits=%d logical=%d extents=%d digest=%x extent_digest=%x graph_digest=%x overlay_rows=%d folded=%t", bs, profile.pattern, profile.edits, size, len(ext), h.Sum(nil), extentHash.Sum(nil), graph.Sum(nil), stats.OverlayRows, stats.Folded)
			t.Logf("native_measure bs=%d pattern=%s edits=%d candidate=%t promoted=%t edit_wall=%s commit_wall=%s active_alloc=%d active_allocs=%d", bs, profile.pattern, profile.edits, nativeCandidate, promoted, editWall, commitWall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
		})
	}
}
