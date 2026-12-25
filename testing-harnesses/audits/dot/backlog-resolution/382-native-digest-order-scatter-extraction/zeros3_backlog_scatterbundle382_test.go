package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type sc382Place struct {
	file   int
	off, n int64
}
type sc382FD struct {
	idx int
	f   *os.File
}

func sc382Path(dir string, i int) string { return filepath.Join(dir, fmt.Sprintf("%04d", i)) }
func sc382Hash(t *testing.T, path string) [32]byte {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		t.Fatal(e)
	}
	return [32]byte(h.Sum(nil))
}
func sc382Physical(t *testing.T, dir string, n int) int64 {
	t.Helper()
	var sum int64
	for i := range n {
		st, e := os.Stat(sc382Path(dir, i))
		if e != nil {
			t.Fatal(e)
		}
		sum += st.Sys().(*syscall.Stat_t).Blocks * 512
	}
	return sum
}
func TestBacklogScatterBundle382(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	cldr, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	elf, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const count = 128
	wants := make([][32]byte, count)
	for i := range count {
		src := cldr
		if i%2 == 1 {
			src = elf
		}
		// Each group of eight intentionally shares actual authentic payload
		// slices with another group; actual native CDC chooses the boundaries.
		j := i % 32
		off := 1<<20 + j*97123
		n := 64<<10 + (j%5)*(32<<10)
		p := src[off : off+n]
		wants[i] = sha256.Sum256(p)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(n)})
		if e != nil {
			done()
			t.Fatal(e)
		}
		_, e = s.commitIngested("b", fmt.Sprintf("file/%04d", i), ing, "application/octet-stream", nil, putCondition{})
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b"}
	d.Entries, e = s.captureSnapshotEntries("b", "")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.publishSnapshot(d); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "source.bundle")
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.exportBundle(d.SnapshotID, f, true); e != nil {
		t.Fatal(e)
	}
	f.Close()
	v, e := openBundles([]string{path}, true)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(v)
	sv, e := v.SnapshotOpenView(d.SnapshotID)
	if e != nil {
		t.Fatal(e)
	}
	defer sv.Close()
	bf := v.bundles.files[0]
	for _, n := range []int{16, 128} {
		// Count the ordinary file-order logical lookup schedule. This is not
		// an observed syscall trace (the real native baseline is timed below).
		var backwards, refs int
		var planBytes, prior int64
		for i, ent := range sv.d.Entries[:n] {
			sf, e := sv.open(&ent)
			if e != nil {
				t.Fatal(e)
			}
			if sf.sm.list != nil {
				t.Fatal("fixture flat manifest")
			}
			for k := range sf.sm.chunkCount() {
				sum := sf.sm.sum(k)
				r, ok := bf.find(&sum)
				if !ok {
					t.Fatal("record")
				}
				if refs > 0 && r.off < prior {
					backwards++
				}
				prior = r.off
				refs++
				planBytes += int64(r.stored) + bundleChunkHdr
			}
			if sf.Size != d.Entries[i].Size {
				t.Fatal("native metadata")
			}
		}
		for _, scatter := range []bool{false, true} {
			dir := t.TempDir()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			start := time.Now()
			var readBytes int64
			var decoded, places, unique, opens int
			if !scatter {
				buf := make([]byte, 1<<20)
				for i, ent := range sv.d.Entries[:n] {
					sf, e := sv.open(&ent)
					if e != nil {
						t.Fatal(e)
					}
					out, e := os.Create(sc382Path(dir, i))
					if e != nil {
						t.Fatal(e)
					}
					e = sf.copyFile(out, buf)
					ce := out.Close()
					if e != nil || ce != nil {
						t.Fatal(e, ce)
					}
				}
			} else {
				plan := map[[32]byte][]sc382Place{}
				for i, ent := range sv.d.Entries[:n] {
					sf, e := sv.open(&ent)
					if e != nil {
						t.Fatal(e)
					}
					if sf.sm.list != nil {
						t.Fatal("paged fixture")
					}
					out, e := os.Create(sc382Path(dir, i))
					if e != nil {
						t.Fatal(e)
					}
					if e = out.Truncate(sf.Size); e != nil {
						t.Fatal(e)
					}
					out.Close()
					for k := range sf.sm.chunkCount() {
						sum := sf.sm.sum(k)
						lo, hi := sf.sm.start(k), sf.sm.start(k+1)
						plan[sum] = append(plan[sum], sc382Place{i, lo, hi - lo})
						places++
					}
				}
				unique = len(plan)
				var handles []sc382FD
				get := func(i int) *os.File {
					for _, x := range handles {
						if x.idx == i {
							return x.f
						}
					}
					q, e := os.OpenFile(sc382Path(dir, i), os.O_WRONLY, 0)
					if e != nil {
						t.Fatal(e)
					}
					opens++
					if len(handles) == 32 {
						handles[0].f.Close()
						handles = handles[1:]
					}
					handles = append(handles, sc382FD{i, q})
					return q
				}
				first := bf.recs[0].off - bundleChunkHdr
				last := bf.recs[len(bf.recs)-1]
				end := last.off + int64(last.stored)
				seq := io.NewSectionReader(bf.f, first, end-first)
				var buf []byte
				at := first
				for i, rec := range bf.recs {
					if rec.off-bundleChunkHdr != at {
						t.Fatal("noncontiguous native record")
					}
					lenWire := bundleChunkHdr + int(rec.stored)
					if cap(buf) < lenWire {
						buf = make([]byte, lenWire)
					} else {
						buf = buf[:lenWire]
					}
					if _, e = io.ReadFull(seq, buf); e != nil {
						t.Fatal(e)
					}
					readBytes += int64(lenWire)
					at += int64(lenWire)
					rows := plan[bf.sums[i]]
					if len(rows) == 0 {
						continue
					}
					data, e := decodePackPayload(rec.codec, buf[bundleChunkHdr:], rec.logical, bf.sums[i], nil)
					if e != nil || sha256.Sum256(data) != bf.sums[i] {
						t.Fatal("native record proof", e)
					}
					decoded++
					for _, r := range rows {
						if r.n != int64(len(data)) {
							t.Fatal("placement length")
						}
						// Newly truncated output has zero holes; full-zero
						// chunks need no physical write. Other bytes exact.
						if allZero(data) {
							continue
						}
						if k, e := get(r.file).WriteAt(data, r.off); e != nil || k != len(data) {
							t.Fatal(e, k)
						}
					}
					delete(plan, bf.sums[i])
				}
				if len(plan) != 0 || at != end {
					t.Fatal("incomplete scatter", len(plan))
				}
				for _, x := range handles {
					x.f.Close()
				}
				// Complete output proofs in logical order, since scatter
				// cannot increment the whole-object hash in source order.
				for i := range n {
					if sc382Hash(t, sc382Path(dir, i)) != wants[i] {
						t.Fatal("scatter whole proof", i)
					}
				}
			}
			wall := time.Since(start)
			runtime.ReadMemStats(&m1)
			for i := range n {
				if sc382Hash(t, sc382Path(dir, i)) != wants[i] {
					t.Fatal("native whole proof", i)
				}
			}
			t.Logf("selected=%d scatter=%v original_file_order_plan_refs=%d original_file_order_plan_backward=%d original_file_order_plan_bytes=%d actual_scatter_source_bytes=%d scatter_unique=%d scatter_decoded=%d scatter_places=%d scatter_destination_opens=%d dest_physical=%d wall=%s alloc=%d exact=true", n, scatter, refs, backwards, planBytes, readBytes, unique, decoded, places, opens, sc382Physical(t, dir, n), wall, m1.TotalAlloc-m0.TotalAlloc)
			if e = os.RemoveAll(dir); e != nil {
				t.Fatal(e)
			}
		}
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal(e, vr.Issues)
	}
}
