package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type direct479Root struct {
	reader              *VolumeReader
	prefix              []byte
	h                   hash.Hash
	membership          []int
	stored, raw, packed int64
}

func direct479Export(t *testing.T, s *Store, roots []*VolumeRoot, out *os.File) (int, int, int64) {
	t.Helper()
	rr := make([]direct479Root, len(roots))
	by := make(map[[32]byte][]int)
	var descs []bundleChunkDesc
	defer func() {
		for i := range rr {
			if rr[i].reader != nil {
				rr[i].reader.Close()
			}
		}
	}()
	for i, r := range roots {
		rd, e := s.VolumeOpenReader(r.Volume, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		rr[i].reader = rd
		done := s.beginRead()
		plan, e := s.volNeeds(rd.root, nil)
		done()
		if e != nil {
			t.Fatal(e)
		}
		if len(plan) == 0 {
			t.Fatal("nonempty reference roots only")
		}
		var bytesTotal uint64
		for _, c := range plan {
			bytesTotal += uint64(c.length)
			by[c.sha] = append(by[c.sha], i)
			descs = append(descs, c)
		}
		hdr := make([]byte, volBundleHeader)
		copy(hdr, volBundleMagic)
		binary.BigEndian.PutUint16(hdr[8:], volBundleVersion)
		binary.BigEndian.PutUint32(hdr[12:], uint32(len(rd.root.raw)))
		binary.BigEndian.PutUint64(hdr[16:], uint64(len(plan)))
		binary.BigEndian.PutUint64(hdr[24:], bytesTotal)
		rr[i].prefix = append(hdr, rd.root.raw...)
		rr[i].h = sha256.New()
		rr[i].h.Write(rr[i].prefix)
	}
	plan, e := planBundleChunks(descs)
	if e != nil {
		t.Fatal(e)
	}
	spool, e := os.CreateTemp(t.TempDir(), "direct-unique")
	if e != nil {
		t.Fatal(e)
	}
	defer spool.Close()
	var copies int
	var recHeader [bundleChunkHdr]byte
	e = s.codeBundleChunks(plan, func(int) bool { return true }, true, func(i int, c *bundleCodedChunk) error {
		d := plan[i]
		var record bytes.Buffer
		if e := writeBundleChunkRecord(&record, recHeader[:], d, c.payload, c.codec); e != nil {
			return e
		}
		decoded, e := decodePackPayload(c.codec, c.payload, d.length, d.sha, nil)
		if e != nil || len(decoded) != int(d.length) || sha256.Sum256(decoded) != d.sha {
			return fmt.Errorf("native exact record: %v", e)
		}
		if e = sb377Num(spool, uint64(record.Len())); e != nil {
			return e
		}
		if e = sb377Put(spool, record.Bytes()); e != nil {
			return e
		}
		for _, r := range by[d.sha] {
			q := &rr[r]
			q.h.Write(record.Bytes())
			q.membership = append(q.membership, i)
			q.stored += int64(len(c.payload))
			if c.codec == bundleCodecDeflate {
				q.packed++
			} else {
				q.raw++
			}
			copies++
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	st, e := spool.Stat()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = spool.Seek(0, io.SeekStart); e != nil {
		t.Fatal(e)
	}
	digest := sha256.New()
	w := io.MultiWriter(out, digest)
	if e = sb377Put(w, []byte("ZMULTI363")); e != nil {
		t.Fatal(e)
	}
	if e = sb377Num(w, uint64(len(plan))); e != nil {
		t.Fatal(e)
	}
	if n, e := io.Copy(w, spool); e != nil || n != st.Size() {
		t.Fatal("spool copy", n, e)
	}
	if e = sb377Num(w, uint64(len(rr))); e != nil {
		t.Fatal(e)
	}
	putSection := func(b []byte) {
		t.Helper()
		if e := sb377Num(w, uint64(len(b))); e != nil {
			t.Fatal(e)
		}
		if e := sb377Put(w, b); e != nil {
			t.Fatal(e)
		}
	}
	for i := range rr {
		q := &rr[i]
		footer := volBundleFooter(q.stored, q.raw, q.packed)
		q.h.Write(footer)
		nativeFinal := q.h.Sum(nil)
		q.h.Write(nativeFinal)
		orig := q.h.Sum(nil)
		suffix := append(footer, nativeFinal...)
		putSection(q.prefix)
		putSection(suffix)
		if e = sb377Put(w, orig); e != nil {
			t.Fatal(e)
		}
		bitmap := make([]byte, (len(plan)+7)/8)
		var deltas []byte
		last := -1
		for _, idx := range q.membership {
			if idx <= last {
				t.Fatal("ordinary sorted membership")
			}
			bitmap[idx/8] |= 1 << uint(idx%8)
			deltas = binary.AppendUvarint(deltas, uint64(idx-last))
			last = idx
		}
		if len(bitmap) <= len(deltas) {
			if e = sb377Put(w, []byte{0}); e != nil {
				t.Fatal(e)
			}
			putSection(bitmap)
		} else {
			if e = sb377Put(w, []byte{1}); e != nil {
				t.Fatal(e)
			}
			putSection(deltas)
		}
	}
	if e = sb377Put(out, digest.Sum(nil)); e != nil {
		t.Fatal(e)
	}
	if e = out.Sync(); e != nil {
		t.Fatal(e)
	}
	return len(plan), copies, st.Size()
}
func TestBacklogDirectBundle479(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	other, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	base := bytes.Clone(raw[1<<20 : 5<<20])
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	done := s.beginOp()
	ing, e := s.ingestStream(bytes.NewReader(base), true, ingestOptions{size: int64(len(base))})
	if e == nil {
		_, e = s.commitIngested("b", "disk.img", ing, "application/octet-stream", nil, putCondition{})
	}
	done()
	if e != nil {
		t.Fatal(e)
	}
	v, e := s.VolumeImportObject("b", "disk.img", VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	var roots []*VolumeRoot
	var wants [][32]byte
	for i := range 17 {
		r, e := s.VolumeFork(v.Volume, v.Gen)
		if e != nil {
			t.Fatal(e)
		}
		writer, e := s.VolumeOpenWriter(r.Volume, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		p := other[i*4096 : (i+1)*4096]
		off := int64((i*37 + 1) * 4096)
		if _, e = writer.WriteAt(p, off); e != nil {
			t.Fatal(e)
		}
		r, e = writer.Commit()
		writer.Close()
		if e != nil {
			t.Fatal(e)
		}
		want := bytes.Clone(base)
		copy(want[off:], p)
		wants = append(wants, sha256.Sum256(want))
		roots = append(roots, r)
	}
	dir := t.TempDir()
	for _, num := range []int{7, 17} {
		var paths []string
		var nativeBytes int64
		var nativeExportWall, nativeRootCheckWall time.Duration
		at := time.Now()
		for i, r := range roots[:num] {
			path := filepath.Join(dir, fmt.Sprintf("%d-%02d.native", num, i))
			f, e := os.Create(path)
			if e != nil {
				t.Fatal(e)
			}
			exportAt := time.Now()
			res, e := s.VolumeBundleExport(r.Volume, r.Gen, 0, f)
			f.Close()
			if e != nil {
				t.Fatal(e)
			}
			nativeExportWall += time.Since(exportAt)
			nativeBytes += res.BundleBytes
			paths = append(paths, path)
			rootAt := time.Now()
			rd, e := s.VolumeOpenReader(r.Volume, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			b := make([]byte, len(base))
			_, e = rd.ReadAt(b, 0)
			rd.Close()
			if e != nil && e != io.EOF {
				t.Fatal(e)
			}
			if sha256.Sum256(b) != wants[i] {
				t.Fatal("native root")
			}
			nativeRootCheckWall += time.Since(rootAt)
		}
		nativeWall := time.Since(at)
		gold, e := os.CreateTemp(dir, "gold")
		if e != nil {
			t.Fatal(e)
		}
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		at = time.Now()
		u, c, sp := sb377Encode(t, paths, gold)
		goldWall := time.Since(at)
		runtime.ReadMemStats(&b)
		goldAlloc := b.TotalAlloc - a.TotalAlloc
		gold.Close()
		actual, e := os.CreateTemp(dir, "direct")
		if e != nil {
			t.Fatal(e)
		}
		runtime.GC()
		runtime.ReadMemStats(&a)
		at = time.Now()
		du, dc, dsp := direct479Export(t, s, roots[:num], actual)
		directWall := time.Since(at)
		runtime.ReadMemStats(&b)
		directAlloc := b.TotalAlloc - a.TotalAlloc
		actual.Close()
		g, e := os.ReadFile(gold.Name())
		if e != nil {
			t.Fatal(e)
		}
		d, e := os.ReadFile(actual.Name())
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(g, d) || u != du || c != dc || sp != dsp {
			t.Fatal("byte-identical 377 shared wrapper", num, len(g), len(d), u, du, c, dc)
		}
		t.Logf("roots=%d native_input_bytes=%d wrapper=%d unique=%d copies=%d spool=%d native_export_wall=%s native_root_checks_wall=%s combined_wall=%s gold_writer=%s direct_writer=%s gold_alloc=%d direct_alloc=%d exact_sha=%x", num, nativeBytes, len(g), u, c, sp, nativeExportWall, nativeRootCheckWall, nativeWall, goldWall, directWall, goldAlloc, directAlloc, sha256.Sum256(g))
	}
	o441Deep(t, s)
}
