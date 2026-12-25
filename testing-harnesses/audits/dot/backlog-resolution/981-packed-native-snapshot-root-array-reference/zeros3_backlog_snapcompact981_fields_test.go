package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

type packedRoots981 struct {
	keys   []byte
	ends   []uint32
	ids    []uint32
	uuid   [][16]byte
	sums   [][32]byte
	starts []uint32
}

func compactRoots981(sets []snapshotRootSet) (packedRoots981, error) {
	var p packedRoots981
	keys := map[string]uint32{}
	n := 0
	for _, s := range sets {
		n += len(s.roots)
	}
	p.ids = make([]uint32, 0, n)
	p.uuid = make([][16]byte, 0, n)
	p.sums = make([][32]byte, 0, n)
	p.starts = make([]uint32, 0, len(sets)+1)
	for _, s := range sets {
		p.starts = append(p.starts, uint32(len(p.ids)))
		for _, r := range s.roots {
			u, ok := nsParseUUID(r.uuid)
			if !ok || string(nsAppendUUID(nil, u[:])) != r.uuid {
				return p, fmt.Errorf("noncanonical UUID reference")
			}
			id, ok := keys[r.key]
			if !ok {
				id = uint32(len(p.ends))
				keys[r.key] = id
				p.keys = append(p.keys, r.key...)
				p.ends = append(p.ends, uint32(len(p.keys)))
			}
			p.ids = append(p.ids, id)
			p.uuid = append(p.uuid, u)
			p.sums = append(p.sums, r.sha)
		}
	}
	p.starts = append(p.starts, uint32(len(p.ids)))
	return p, nil
}
func (p *packedRoots981) key(i int) []byte {
	j := p.ids[i]
	lo := uint32(0)
	if j > 0 {
		lo = p.ends[j-1]
	}
	return p.keys[lo:p.ends[j]]
}
func cpu981() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func studySnapCompact981(t *testing.T, sets []snapshotRootSet) {
	var rows, originalStrings, distinctBacking int64
	type strRef struct {
		p *byte
		n int
	}
	seenBacking := map[strRef]bool{}
	type str struct{ value string }
	keys, uuids := map[str]bool{}, map[str]bool{}
	for _, s := range sets {
		for _, r := range s.roots {
			rows++
			originalStrings += int64(len(r.key) + len(r.uuid))
			for _, v := range []string{r.key, r.uuid} {
				if len(v) > 0 {
					k := strRef{unsafe.StringData(v), len(v)}
					if !seenBacking[k] {
						seenBacking[k] = true
						distinctBacking += int64(len(v))
					}
				}
			}
			keys[str{r.key}] = true
			uuids[str{r.uuid}] = true
		}
	}
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	cpu, at := cpu981(), time.Now()
	p, e := compactRoots981(sets)
	if e != nil {
		t.Fatal(e)
	}
	buildCPU, buildWall := cpu981()-cpu, time.Since(at)
	runtime.ReadMemStats(&b)
	packed := int64(cap(p.keys)) + 4*int64(cap(p.ends)) + 4*int64(cap(p.ids)) + 16*int64(cap(p.uuid)) + 32*int64(cap(p.sums)) + 4*int64(cap(p.starts))
	t.Logf("snap981 roots=%d unique_keys=%d unique_uuid=%d native_flat_logical=%d native_distinct_backing_estimate=%d packed_backing_cap=%d arena_len=%d build_alloc=%d build_cpu_ns=%d build_wall=%s", rows, len(keys), len(uuids), 64*rows+originalStrings, 64*rows+distinctBacking, packed, len(p.keys), b.TotalAlloc-a.TotalAlloc, buildCPU, buildWall)
	for i, s := range sets {
		if int(p.starts[i+1]-p.starts[i]) != len(s.roots) {
			t.Fatal("count")
		}
		for j, r := range s.roots {
			k := int(p.starts[i]) + j
			if !bytes.Equal(p.key(k), []byte(r.key)) || string(nsAppendUUID(nil, p.uuid[k][:])) != r.uuid || p.sums[k] != r.sha {
				t.Fatal("exact packed row", i, j)
			}
		}
	}
	// Equal full byte visitation with native key/UUID text and digest; no
	// native manifest lookup/cached authority is replaced. Packed root visitor
	// can use a bounded stack UUID scratch, or materialize text if needed.
	var wantHash [32]byte
	for trial := 0; trial < 6; trial++ {
		for j := 0; j < 3; j++ {
			mode := (trial + j) % 3
			runtime.GC()
			runtime.ReadMemStats(&a)
			cpu, at := cpu981(), time.Now()
			h := sha256.New()
			var u [36]byte
			for rep := 0; rep < 4; rep++ {
				for i, s := range sets {
					h.Write([]byte(s.id))
					h.Write([]byte(s.bucket))
					h.Write(s.fp[:])
					if mode == 0 {
						for _, r := range s.roots {
							h.Write([]byte(r.key))
							h.Write([]byte(r.uuid))
							h.Write(r.sha[:])
						}
					} else {
						for k := int(p.starts[i]); k < int(p.starts[i+1]); k++ {
							key := p.key(k)
							uuid := nsAppendUUID(u[:0], p.uuid[k][:])
							if mode == 2 { // existing string-shaped API boundary cost
								h.Write([]byte(string(key)))
								h.Write([]byte(string(uuid)))
							} else {
								h.Write(key)
								h.Write(uuid)
							}
							h.Write(p.sums[k][:])
						}
					}
				}
			}
			wall, cpu := time.Since(at), cpu981()-cpu
			runtime.ReadMemStats(&b)
			gotHash := [32]byte(h.Sum(nil))
			if trial == 0 && mode == 0 {
				wantHash = gotHash
			} else if gotHash != wantHash {
				t.Fatal("complete packed visitor identity")
			}
			t.Logf("snap981visit trial=%d mode=%d cpu_ns=%d wall=%s alloc=%d sha=%x", trial, mode, cpu, wall, b.TotalAlloc-a.TotalAlloc, h.Sum(nil))
		}
	}
}
