package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu844() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

func (s *Store) volLogScanStock844(vol string, base uint64, prev [32]byte, geo volGeo, fn func(r *volLogRec) error) (head *volLogHead, info VolumeLogInfo, err error) {
	path := s.volLogPath(vol, base)
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, info, nil
	}
	if err != nil {
		return nil, info, err
	}
	wrap := func(err error) error { return fmt.Errorf("%s/%s: %w", vol, filepath.Base(path), err) }
	h, n, seed, err := parseVolLogHead(b, vol, geo)
	if err != nil {
		return nil, info, wrap(err)
	}
	if h.base != base || h.prev != prev {
		return nil, info, wrap(fmt.Errorf("%w: it belongs to another generation", errVolumeLog))
	}
	info.Sequence = h.seq
	for b = b[n:]; len(b) > 0; b = b[n:] {
		r, k, ok := parseVolLogRec(b, seed, geo)
		if !ok {
			// The end: space not used yet, an older log's records or a record that was never finished. If a later
			// flush follows, though, this one was acknowledged.
			for at := 1; ; at++ {
				i := bytes.Index(b[at:], []byte(volLogRecMagic))
				if i < 0 {
					break
				}
				at += i
				if x, _, ok := parseVolLogRec(b[at:], seed, geo); ok && x.prev >= info.Sequence {
					return nil, info, wrap(fmt.Errorf("%w: a record after sequence %d is unreadable and later ones follow", errVolumeLog, info.Sequence))
				}
			}
			break
		}
		if r.prev != info.Sequence {
			return nil, info, wrap(fmt.Errorf("%w: a record follows sequence %d, not %d", errVolumeLog, r.prev, info.Sequence))
		}
		if fn != nil {
			if err := fn(&r); err != nil {
				return nil, info, err
			}
		}
		n = k
		info.Records, info.Bytes, info.Sequence, info.size, h.session = info.Records+1, info.Bytes+int64(k), r.seq, r.size, r.session
	}
	return &h, info, nil
}

func TestBacklogVolLog844(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_844_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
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
			stockH, stockInfo, e := s.volLogScanStock844(base.Volume, base.Gen, base.Parent, base.geo, nil)
			if e != nil || stockH == nil || stockInfo.Records != records {
				t.Fatal("exact actual log", e, stockInfo)
			}
			path := s.volLogPath(base.Volume, base.Gen)
			_, _, fast := s.volLogInspectBounded(path, base.Volume, base.Gen, base.Parent, base.geo)
			t.Logf("vollog844 native healthy fast=%t geom=%d records=%d", fast, geom, records)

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
					cpu := cpu844()
					var h *volLogHead
					var got VolumeLogInfo
					if mode == 0 {
						h, got, e = s.volLogScanStock844(base.Volume, base.Gen, base.Parent, base.geo, nil)
					} else {
						h, got, e = s.volLogScan(base.Volume, base.Gen, base.Parent, base.geo, nil)
					}
					wall := time.Since(start)
					cpu = cpu844() - cpu
					runtime.ReadMemStats(&b)
					if e != nil || got != stockInfo || !reflect.DeepEqual(h, stockH) {
						t.Fatal("exact native inspection", e, got)
					}
					t.Logf("vollog844 geom=%d records=%d rep=%d mode=%d bytes=%d allocated_file=%d alloc=%d cpu=%s wall=%s", geom, records, rep, mode, got.Bytes, stat.Size(), b.TotalAlloc-a.TotalAlloc, cpu, wall)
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

func TestBacklogVolLog844LiveAndRecycled(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_844_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 4<<20 {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	base, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 65536})
	if e != nil {
		t.Fatal(e)
	}
	d, e := s.VolumeOpenSession(base.Volume, base.Gen, [16]byte{43})
	if e != nil {
		t.Fatal(e)
	}
	expected := make([]byte, 4<<20)
	// Actual first layer leaves a reusable retired log on publish.
	for i := 0; i < 64; i++ {
		at := (i * 32011) % (len(raw) - 65536)
		off := (i % 16) * 65536
		copy(expected[off:off+65536], raw[at:at+65536])
		if _, e = d.WriteAt(raw[at:at+65536], int64(off)); e != nil {
			t.Fatal(e)
		}
		if e = d.Flush(); e != nil {
			t.Fatal(e)
		}
	}
	r, _, e := d.Publish()
	if e != nil {
		t.Fatal(e)
	}
	// Real re-use/next generation without synthetic malformed inputs.
	if _, e = d.WriteAt(raw[:65536], 0); e != nil {
		t.Fatal(e)
	}
	copy(expected[:65536], raw[:65536])
	if e = d.Flush(); e != nil {
		t.Fatal(e)
	}
	head, e := s.VolumeRootAt(r.Volume, 0)
	if e != nil {
		t.Fatal(e)
	}
	compare := func() {
		t.Helper()
		a, ai, e := s.volLogScanStock844(head.Volume, head.Gen, head.Parent, head.geo, nil)
		if e != nil {
			t.Fatal(e)
		}
		b, bi, e := s.volLogScan(head.Volume, head.Gen, head.Parent, head.geo, nil)
		if e != nil || ai != bi || !reflect.DeepEqual(a, b) {
			t.Fatal("exact native recycled inspection", e, ai, bi)
		}
		_, _, fast := s.volLogInspectBounded(s.volLogPath(head.Volume, head.Gen), head.Volume, head.Gen, head.Parent, head.geo)
		t.Logf("vollog844 live stable records=%d sequence=%d fast=%t", bi.Records, bi.Sequence, fast)
	}
	compare()
	// Native concurrent writer plus observer. No corruption injection; compare
	// only when writer is quiescent, since reads may sample different sequences.
	finished := make(chan error, 1)
	go func() {
		for i := 0; i < 64; i++ {
			at := (i*9779 + 81) % (len(raw) - 65536)
			off := (i % 16) * 65536
			copy(expected[off:off+65536], raw[at:at+65536])
			if _, e := d.WriteAt(raw[at:at+65536], int64(off)); e != nil {
				finished <- e
				return
			}
			if e := d.Flush(); e != nil {
				finished <- e
				return
			}
		}
		finished <- nil
	}()
	scans := 0
	wait := func() error {
		var observed error
		for {
			select {
			case e := <-finished:
				if observed != nil {
					return observed
				}
				return e
			default:
			}
			if _, e := s.VolumeLog(r.Volume); e != nil && observed == nil {
				observed = e
			}
			scans++
			time.Sleep(time.Millisecond)
		}
	}
	if e = wait(); e != nil {
		t.Fatal(e)
	}
	compare()
	target, _, e := d.Publish()
	if e != nil {
		t.Fatal(e)
	}
	if e = d.Close(); e != nil {
		t.Fatal(e)
	}
	sha, root, e := s.VolumeDigest(target.Volume, target.Gen)
	if e != nil || sha != sha256.Sum256(expected) || root.Commitment() != target.Commitment() {
		t.Fatal("exact published volume", e)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
	t.Logf("vollog844 concurrent inspection scans=%d", scans)
}
