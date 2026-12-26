package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

type verifiedVolumeDiff1790 struct {
	Data, Allocation     []VolumeRange
	ByteCount, ReadBytes int64
}

func classifyVolume1790(r *VolumeReader, off int64) (uint8, error) {
	if off >= r.root.Size {
		return 255, nil
	}
	x, e := r.view.lookup(uint64(off) >> r.root.geo.blockLog)
	return x.kind, e
}
func verifiedVolume1790(s *Store, id string, a, b uint64, all bool) (v verifiedVolumeDiff1790, e error) {
	x, e := s.VolumeOpenReader(id, a)
	if e != nil {
		return v, e
	}
	defer x.Close()
	y, e := s.VolumeOpenReader(id, b)
	if e != nil {
		return v, e
	}
	defer y.Close()
	block := x.root.geo.block()
	end := max(x.root.Size, y.root.Size)
	common := min(x.root.Size, y.root.Size)
	var cand []VolumeRange
	if all {
		cand = []VolumeRange{{0, end}}
	} else {
		var off int64
		for {
			l, next, e := s.VolumeChanges(id, a, b, off, 16)
			if e != nil {
				return v, e
			}
			cand = append(cand, l...)
			if next == 0 {
				break
			}
			if next <= off {
				return v, fmt.Errorf("non-progress")
			}
			off = next
		}
	}
	aBuf, bBuf := make([]byte, block), make([]byte, block)
	read := func(r *VolumeReader, buf []byte, off int64) error {
		clear(buf)
		if off >= r.root.Size {
			return nil
		}
		n := min(int64(len(buf)), r.root.Size-off)
		got, e := r.ReadAt(buf[:n], off)
		if e != nil && e != io.EOF {
			return e
		}
		if got != int(n) {
			return io.ErrUnexpectedEOF
		}
		v.ReadBytes += n
		return nil
	}
	// Candidate ranges are block aligned except the unconditional final size
	// interval. Coalesce clipped block coverage without rereading a boundary.
	var last int64 = -1
	for _, r := range cand {
		for off := r.Off / block * block; off < r.Off+r.Len; off += block {
			if off <= last {
				continue
			}
			last = off
			n := min(block, end-off)
			if n <= 0 {
				continue
			}
			ka, e := classifyVolume1790(x, off)
			if e != nil {
				return v, e
			}
			kb, e := classifyVolume1790(y, off)
			if e != nil {
				return v, e
			}
			if ka != kb {
				v.Allocation = imgAddRange(v.Allocation, off, n)
			}
			if off >= common {
				v.Data = imgAddRange(v.Data, off, n)
				v.ByteCount += n
				continue
			}
			if e = read(x, aBuf, off); e != nil {
				return v, e
			}
			if e = read(y, bBuf, off); e != nil {
				return v, e
			}
			if !bytes.Equal(aBuf[:n], bBuf[:n]) || off+n > common {
				v.Data = imgAddRange(v.Data, off, n)
				for i := int64(0); i < n; i++ {
					if off+i >= common || aBuf[i] != bBuf[i] {
						v.ByteCount++
					}
				}
			}
		}
	}
	return v, nil
}
func TestBacklogNativeVerifiedVolumeDiff1790(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	v, e := s.VolumeCreate(16<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	ok(e)
	w.keep = true
	_, e = w.WriteAt(src[1<<20:5<<20], 2<<20)
	ok(e)
	a, e := w.Commit()
	ok(e)
	ok(w.Close())
	// Choose genuine multi-block native extent then force a same-byte
	// single-block rewrite in its middle, changing mapping but not data.
	r, e := s.VolumeOpenReader(v.Volume, a.Gen)
	ok(e)
	rows, e := r.view.rows(512, 1536)
	ok(e)
	var off int64 = -1
	for _, x := range rows {
		if x.kind == volData && x.n >= 3 && x.whole() {
			off = int64(x.start+1) * 4096
			break
		}
	}
	if off < 0 {
		t.Fatal("no multiblock extent")
	}
	buf := make([]byte, 4096)
	_, e = r.ReadAt(buf, off)
	ok(e)
	ok(r.Close())
	w, e = s.VolumeOpenWriter(v.Volume, a.Gen)
	ok(e)
	w.keep = true
	_, e = w.WriteAt(buf, off)
	ok(e)
	b, e := w.Commit()
	ok(e)
	ok(w.Close())
	w, e = s.VolumeOpenWriter(v.Volume, b.Gen)
	ok(e)
	buf[123] ^= 1
	_, e = w.WriteAt(buf, off)
	ok(e)
	ok(w.WriteZeroes(12<<20, 4096))
	ok(w.Resize((17 << 20) + 17))
	c, e := w.Commit()
	ok(e)
	ok(w.Close())
	aa, _, e := s.VolumeDigest(v.Volume, a.Gen)
	ok(e)
	bb, _, e := s.VolumeDigest(v.Volume, b.Gen)
	ok(e)
	if aa != bb {
		t.Fatal("same-body rewrite changed full digest")
	}
	for _, p := range [][2]uint64{{a.Gen, b.Gen}, {b.Gen, c.Gen}, {c.Gen, b.Gen}, {a.Gen, c.Gen}, {a.Gen, a.Gen}} {
		ref, e := verifiedVolume1790(s, v.Volume, p[0], p[1], false)
		ok(e)
		base, e := verifiedVolume1790(s, v.Volume, p[0], p[1], true)
		ok(e)
		if !slices.Equal(ref.Data, base.Data) || !slices.Equal(ref.Allocation, base.Allocation) || ref.ByteCount != base.ByteCount {
			t.Fatal("verify", p, ref, base)
		}
		got, e := s.VolumeVerifiedChanges(t.Context(), v.Volume, p[0], p[1], 10000)
		ok(e)
		if !slices.Equal(got.Data.Ranges, base.Data) || !slices.Equal(got.Allocation.Ranges, base.Allocation) || got.DifferentBytes != base.ByteCount || got.Data.Count != int64(len(base.Data)) || got.Allocation.Count != int64(len(base.Allocation)) {
			t.Fatal("native verified", p, got, base)
		}
		if got.ReadDataBytes > ref.ReadBytes {
			t.Fatal("native read more than logical candidate oracle", got, ref)
		}

		m, _, e := s.VolumeChanges(v.Volume, p[0], p[1], 0, 0)
		ok(e)
		var mapped int64
		for _, q := range m {
			mapped += q.Len
		}
		t.Logf("verifiedDiff1790 %d->%d mapBytes=%d data=%v alloc=%v changedBytes=%d candidateRead=%d fullRead=%d", p[0], p[1], mapped, ref.Data, ref.Allocation, ref.ByteCount, ref.ReadBytes, base.ReadBytes)
		if p[0] == a.Gen && p[1] == b.Gen && (mapped == 0 || ref.ByteCount != 0 || len(ref.Allocation) != 0) {
			t.Fatal("not actual map-only rewrite")
		}
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}

func TestBacklogNativeVerifiedVolumeCLI1799(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if os.Getenv("ZS_VERIFIED_DIFF_CLI_1799") == "1" {
		runVolume([]string{"changes-verified", "-store", os.Getenv("ZS_VERIFIED_DIFF_STORE_1799"), "-from", os.Getenv("ZS_VERIFIED_DIFF_FROM_1799"), "-gen", os.Getenv("ZS_VERIFIED_DIFF_TO_1799"), "-limit", "17", os.Getenv("ZS_VERIFIED_DIFF_VOL_1799")})
		os.Exit(0)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok(e)
	defer func() { s.Close() }()
	a, e := s.VolumeCreate(64<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := s.VolumeOpenWriter(a.Volume, a.Gen)
	ok(e)
	for i := range 2048 {
		_, e = w.WriteAt(bytes.Repeat([]byte{17}, 4096), int64(i)*16384)
		ok(e)
	}
	b, e := w.Commit()
	ok(e)
	ok(w.Close())
	v, e := s.VolumeVerifiedChanges(t.Context(), a.Volume, a.Gen, b.Gen, 17)
	ok(e)
	if v.Data.Count != 2048 || v.Data.Bytes != 2048*4096 || v.DifferentBytes != 2048*4096 || len(v.Data.Ranges) != 17 || !v.Data.More || v.Allocation.Count != 2048 || v.Allocation.Bytes != 2048*4096 || v.ReadDataBytes != 2048*4096 || !v.Allocation.More {
		t.Fatal(v)
	}
	for i, r := range v.Data.Ranges {
		if r.Off != int64(i)*16384 || r.Len != 4096 {
			t.Fatal(r)
		}
	}
	z, e := s.VolumeVerifiedChanges(t.Context(), a.Volume, a.Gen, b.Gen, 0)
	ok(e)
	if z.DifferentBytes != v.DifferentBytes || z.Data.Count != v.Data.Count || len(z.Data.Ranges) != 0 || !z.Data.More {
		t.Fatal(z)
	}
	cctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, e = s.VolumeVerifiedChanges(cctx, a.Volume, a.Gen, b.Gen, 17); e == nil {
		t.Fatal("cancel")
	}
	w, e = s.VolumeOpenWriter(a.Volume, b.Gen)
	ok(e)
	c, e := w.CommitNote([]byte(`{"metadata":"only"}`))
	ok(e)
	ok(w.Close())
	note, e := s.VolumeVerifiedChanges(t.Context(), a.Volume, b.Gen, c.Gen, 17)
	ok(e)
	if !note.NoteChanged || note.Data.Count != 0 || note.DifferentBytes != 0 || note.Allocation.Count != 0 {
		t.Fatal(note)
	}
	ok(s.Close())
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeVerifiedVolumeCLI1799$")
	cmd.Env = append(os.Environ(), "ZS_VERIFIED_DIFF_CLI_1799=1", "ZS_VERIFIED_DIFF_STORE_1799="+dir, "ZS_VERIFIED_DIFF_FROM_1799="+fmt.Sprint(a.Gen), "ZS_VERIFIED_DIFF_TO_1799="+fmt.Sprint(b.Gen), "ZS_VERIFIED_DIFF_VOL_1799="+a.Volume)
	raw, e := cmd.Output()
	ok(e)
	var got VolumeVerifiedDiff
	ok(json.Unmarshal(raw, &got))
	if got.DifferentBytes != v.DifferentBytes || got.FromCommitment != v.FromCommitment || got.ToCommitment != v.ToCommitment || !slices.Equal(got.Data.Ranges, v.Data.Ranges) {
		t.Fatal(got, v)
	}
	s, e = OpenStore(dir)
	ok(e)
	verify, e := s.Verify(true)
	ok(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	t.Log("native verified 2048 fragmented ranges across mapping pages; exact summary and bounded list, note-only state, stopped-store CLI and deep")
}

func TestBacklogNativeVerifiedMappingReuse1837(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, n := range []int{4096, 16384, 65536} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			v, e := s.VolumeCreate(int64(n)*8192, VolumeGeometry{Block: 4096, Fanout: 64})
			ok(e)
			w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
			ok(e)
			for i := range n {
				off := int64(i) * 8192
				if i%128 == 0 {
					at := (i * 13) % (len(src) - 4096)
					_, e = w.WriteAt(src[at:at+4096], off)
					ok(e)
				} else {
					ok(w.WriteZeroes(off, 4096))
				}
			}
			b, e := w.Commit()
			ok(e)
			ok(w.Close())
			for _, rev := range []bool{false, true} {
				from, to := v.Gen, b.Gen
				if rev {
					from, to = to, from
				}
				var want VolumeVerifiedDiff
				for trial := range 2 {
					for arm := range 2 {
						stock := (trial+arm)%2 == 0
						runtime.GC()
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						st := time.Now()
						var got VolumeVerifiedDiff
						if stock {
							got, e = s.stockVolumeVerifiedChanges1814(t.Context(), v.Volume, from, to, 17)
						} else {
							got, e = s.VolumeVerifiedChanges(t.Context(), v.Volume, from, to, 17)
						}
						ns := time.Since(st).Nanoseconds()
						runtime.ReadMemStats(&y)
						ok(e)
						if trial == 0 && arm == 0 {
							want = got
						} else if !reflect.DeepEqual(want, got) {
							t.Fatal("exact native verification mismatch", n, rev, want, got)
						}
						if got.Allocation.Count != int64(n) || len(got.Allocation.Ranges) != 17 || !got.Allocation.More {
							t.Fatal("bounded result geometry", got)
						}
						t.Logf("n=%d reverse=%v stock=%v trial=%d ns=%d alloc=%d count=%d reads=%d", n, rev, stock, trial, ns, y.TotalAlloc-x.TotalAlloc, got.Allocation.Count, got.ReadDataBytes)
					}
				}
			}
			q, e := s.Verify(true)
			ok(e)
			if !q.OK() {
				t.Fatal(q.Issues)
			}
		})
	}
}
