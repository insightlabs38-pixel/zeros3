package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"fmt"
	"io"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func snapStr971(b []byte, s string) []byte {
	b = binary.AppendUvarint(b, uint64(len(s)))
	return append(b, s...)
}
func snapRow971(b []byte, r snapshotRoot) []byte {
	b = snapStr971(b, r.key)
	b = snapStr971(b, r.uuid)
	return append(b, r.sha[:]...)
}
func encodeSnap971(sets []snapshotRootSet, catalog bool) []byte {
	var b []byte
	var entries []snapshotRoot
	var m map[snapshotRoot]uint64
	if catalog {
		m = map[snapshotRoot]uint64{}
		for _, s := range sets {
			for _, r := range s.roots {
				if _, ok := m[r]; !ok {
					m[r] = uint64(len(entries))
					entries = append(entries, r)
				}
			}
		}
	}
	b = binary.AppendUvarint(b, uint64(len(entries)))
	for _, r := range entries {
		b = snapRow971(b, r)
	}
	b = binary.AppendUvarint(b, uint64(len(sets)))
	for _, s := range sets {
		b = snapStr971(b, s.id)
		b = snapStr971(b, s.bucket)
		b = append(b, s.fp[:]...)
		b = binary.AppendUvarint(b, uint64(len(s.roots)))
		for _, r := range s.roots {
			if catalog {
				b = binary.AppendUvarint(b, m[r])
			} else {
				b = snapRow971(b, r)
			}
		}
	}
	return b
}

type readSnap971 struct {
	b   []byte
	err error
}

func (r *readSnap971) n() int {
	if r.err != nil {
		return 0
	}
	x, n := binary.Uvarint(r.b)
	if n <= 0 || x > 1<<28 {
		r.err = fmt.Errorf("reference count")
		return 0
	}
	r.b = r.b[n:]
	return int(x)
}
func (r *readSnap971) take(n int) []byte {
	if r.err != nil {
		return nil
	}
	if n < 0 || n > len(r.b) {
		r.err = io.ErrUnexpectedEOF
		return nil
	}
	p := r.b[:n]
	r.b = r.b[n:]
	return p
}
func (r *readSnap971) str() string { return string(r.take(r.n())) }
func (r *readSnap971) row() snapshotRoot {
	var q snapshotRoot
	q.key = r.str()
	q.uuid = r.str()
	copy(q.sha[:], r.take(32))
	return q
}
func decodeSnap971(b []byte, catalog bool) ([]snapshotRootSet, error) {
	r := readSnap971{b: b}
	rows := make([]snapshotRoot, r.n())
	for i := range rows {
		rows[i] = r.row()
	}
	sets := make([]snapshotRootSet, r.n())
	for i := range sets {
		p := &sets[i]
		p.id = r.str()
		p.bucket = r.str()
		copy(p.fp[:], r.take(32))
		p.roots = make([]snapshotRoot, r.n())
		for j := range p.roots {
			if catalog {
				n := r.n()
				if n >= len(rows) {
					return nil, fmt.Errorf("reference row index")
				}
				p.roots[j] = rows[n]
			} else {
				p.roots[j] = r.row()
			}
		}
	}
	if r.err != nil || len(r.b) != 0 {
		return nil, fmt.Errorf("reference decode: %v remaining=%d", r.err, len(r.b))
	}
	return sets, nil
}
func cpuSnap971() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func eqSnap971(a, b []snapshotRootSet) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].id != b[i].id || a[i].bucket != b[i].bucket || a[i].fp != b[i].fp || !slices.Equal(a[i].roots, b[i].roots) {
			return false
		}
	}
	return true
}
func studySnapCodec971(t *testing.T, sets []snapshotRootSet) {
	for trial := 0; trial < 4; trial++ {
		for j := 0; j < 4; j++ {
			mode := (trial + j) % 4
			catalog := mode&1 != 0
			compressed := mode&2 != 0
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			cpu := cpuSnap971()
			at := time.Now()
			wire := encodeSnap971(sets, catalog)
			raw := len(wire)
			if compressed {
				var out bytes.Buffer
				z, e := flate.NewWriter(&out, flate.BestSpeed)
				if e != nil {
					t.Fatal(e)
				}
				if _, e = z.Write(wire); e != nil {
					t.Fatal(e)
				}
				if e = z.Close(); e != nil {
					t.Fatal(e)
				}
				wire = out.Bytes()
			}
			encWall, encCPU := time.Since(at), cpuSnap971()-cpu
			runtime.ReadMemStats(&b)
			encAlloc := b.TotalAlloc - a.TotalAlloc
			runtime.GC()
			runtime.ReadMemStats(&a)
			cpu = cpuSnap971()
			at = time.Now()
			p := wire
			if compressed {
				z := flate.NewReader(bytes.NewReader(p))
				var e error
				p, e = io.ReadAll(z)
				z.Close()
				if e != nil {
					t.Fatal(e)
				}
			}
			got, e := decodeSnap971(p, catalog)
			if e != nil {
				t.Fatal(e)
			}
			decWall, decCPU := time.Since(at), cpuSnap971()-cpu
			runtime.ReadMemStats(&b)
			decAlloc := b.TotalAlloc - a.TotalAlloc
			if !eqSnap971(sets, got) {
				t.Fatal("full exact snapshot map reconstruction")
			}
			t.Logf("codec971 trial=%d mode=%d snapshots=%d raw=%d wire=%d enc_cpu_ns=%d enc_wall=%s enc_alloc=%d dec_cpu_ns=%d dec_wall=%s dec_alloc=%d", trial, mode, len(sets), raw, len(wire), encCPU, encWall, encAlloc, decCPU, decWall, decAlloc)
		}
	}
}
