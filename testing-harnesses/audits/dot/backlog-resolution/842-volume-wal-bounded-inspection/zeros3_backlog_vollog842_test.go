package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu842() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

// Independent owned, quiescent inspection reference, not a replacement
// for live scans or replay callbacks. Complete native parsing/CRC remains;
// any uncertain tail falls back to the ordinary scanner from byte zero.
func stream842(s *Store, root *VolumeRoot) (head *volLogHead, info VolumeLogInfo, err error) {
	stock := func() (*volLogHead, VolumeLogInfo, error) {
		return s.volLogScan(root.Volume, root.Gen, root.Parent, root.geo, nil)
	}
	f, e := os.Open(s.volLogPath(root.Volume, root.Gen))
	if e != nil {
		return stock()
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return stock()
	}
	b := bufio.NewReaderSize(f, 65536)
	maxHead := volLogHeader + 8*volMaxOwn + 4
	hb, e := b.Peek(maxHead)
	if e != nil && e != io.EOF {
		return stock()
	}
	h, n, seed, e := parseVolLogHead(hb, root.Volume, root.geo)
	if e != nil || h.base != root.Gen || h.prev != root.Parent {
		return stock()
	}
	if _, e = b.Discard(n); e != nil {
		return stock()
	}
	pos := int64(n)
	info.Sequence = h.seq
	var scratch []byte
	tail := func() bool {
		var z [32768]byte
		for {
			k, e := b.Read(z[:])
			for _, v := range z[:k] {
				if v != 0 {
					return false
				}
			}
			if e == io.EOF {
				return true
			}
			if e != nil {
				return false
			}
		}
	}
	for pos < st.Size() {
		p, e := b.Peek(volRecHeader)
		if e != nil || string(p[:4]) != volLogRecMagic {
			if !tail() {
				return stock()
			}
			break
		}
		nr, nb := uint64(binary.LittleEndian.Uint32(p[48:])), uint64(binary.LittleEndian.Uint32(p[52:]))
		total := uint64(volRecHeader) + 16*nr + nb*(8+uint64(root.geo.block()))
		if total > uint64(st.Size()-pos) || total > 64<<20 {
			return stock()
		}
		if cap(scratch) < int(total) {
			scratch = make([]byte, int(total))
		}
		scratch = scratch[:total]
		if _, e = io.ReadFull(b, scratch); e != nil {
			return stock()
		}
		rec, k, ok := parseVolLogRec(scratch, seed, root.geo)
		if !ok || k != int(total) || rec.prev != info.Sequence {
			return stock()
		}
		pos += int64(k)
		info.Records++
		info.Bytes += int64(k)
		info.Sequence = rec.seq
		info.size = rec.size
		h.session = rec.session
	}
	// This test-only reference is evaluated on quiescent completed native log
	// files. A changing length is not considered a valid streaming receipt.
	end, e := f.Stat()
	if e != nil || end.Size() != st.Size() {
		return stock()
	}
	return &h, info, nil
}
func TestBacklogVolLog842(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_842_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 4<<20 {
		t.Fatal(e)
	}
	for _, arm := range [][2]int{{4096, 16}, {4096, 512}, {65536, 128}, {65536, 512}} {
		geom, records := arm[0], arm[1]
		t.Run(fmt.Sprint(arm), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			base, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: geom})
			if e != nil {
				t.Fatal(e)
			}
			d, e := s.VolumeOpenSession(base.Volume, base.Gen, [16]byte{42})
			if e != nil {
				t.Fatal(e)
			}
			expected := make([]byte, 4<<20)
			for i := 0; i < records; i++ {
				start := (i * 7919) % (len(raw) - geom)
				p := raw[start : start+geom]
				off := (i % 16) * geom
				copy(expected[off:off+geom], p)
				if n, e := d.WriteAt(p, int64(off)); e != nil || n != geom {
					t.Fatal(e, n)
				}
				if e = d.Flush(); e != nil {
					t.Fatal(e)
				}
			}
			current, e := s.VolumeRootAt(base.Volume, 0)
			if e != nil || current.Gen != base.Gen {
				t.Fatal("unexpected background checkpoint", e)
			}
			stockH, stockInfo, e := s.volLogScan(base.Volume, base.Gen, base.Parent, base.geo, nil)
			if e != nil || stockH == nil || stockInfo.Records != records {
				t.Fatal("exact actual log", e, stockInfo)
			}
			path := s.volLogPath(base.Volume, base.Gen)
			stat, e := os.Stat(path)
			if e != nil {
				t.Fatal(e)
			}
			for rep := 0; rep < 6; rep++ {
				for j := 0; j < 2; j++ {
					mode := (rep + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					cpu := cpu842()
					var h *volLogHead
					var got VolumeLogInfo
					if mode == 0 {
						h, got, e = s.volLogScan(base.Volume, base.Gen, base.Parent, base.geo, nil)
					} else {
						h, got, e = stream842(s, base)
					}
					wall := time.Since(start)
					cpu = cpu842() - cpu
					runtime.ReadMemStats(&b)
					if e != nil || got != stockInfo || !reflect.DeepEqual(h, stockH) {
						t.Fatal("exact native inspection", e, got)
					}
					t.Logf("vollog842 geom=%d records=%d rep=%d mode=%d bytes=%d allocated_file=%d alloc=%d cpu=%s wall=%s", geom, records, rep, mode, got.Bytes, stat.Size(), b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
			target, _, e := d.Publish()
			if e != nil {
				t.Fatal(e)
			}
			if e = d.Close(); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			got, r, e := s.VolumeDigest(target.Volume, target.Gen)
			if e != nil || got != sha256.Sum256(expected) || r.Commitment() != target.Commitment() {
				t.Fatal("exact published volume", e)
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
		})
	}
}
