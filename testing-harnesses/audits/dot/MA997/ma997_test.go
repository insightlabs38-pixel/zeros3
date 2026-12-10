package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"sort"
	"sync/atomic"
	"testing"
	"time"
)

var ma997Mode atomic.Int64

func TestMA997ExecutableReplay(t *testing.T) {
	for _, name := range []string{"go-linux", "gofmt-windows.exe"} {
		t.Run(name, func(t *testing.T) {
			b, e := os.ReadFile("../../ma990/data/" + name)
			mustOK(t, e)
			native, e := exeParse(b)
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("exe", b)
			root, can, e := l.s.repConstructCanon(l.man("exe"), nil, 0, nil, true)
			mustOK(t, e)
			defer can.close()
			body, e := io.ReadAll(io.NewSectionReader(can.File, 0, can.Size))
			mustOK(t, e)
			id, e := g1Pin(l.s, body)
			mustOK(t, e)
			if id != can.SHA {
				t.Fatal("canonical executable digest changed")
			}
			hash := sha256.Sum256(b)
			mustOK(t, l.s.authPublish(&authRecord{SHA: hash, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Depth: 1, Bases: []xdBaseRef{{SHA: can.SHA, Size: can.Size}}, Sketch: make([]uint64, 16)}))
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			env := &repEnv{Src: src, Limits: repProdLimits, Body: func(h [32]byte, n int64) (io.ReaderAt, error) {
				if h != can.SHA || n != can.Size {
					return nil, errRepMissing
				}
				return can.File, nil
			}}
			cr := Credentials{AccessKeyID: "MA997_LOCAL", SecretAccessKey: "local-fixture-only"}
			signer := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
			defer srv.Close()
			var code, pointer exeRegion
			for _, r := range native.regions {
				if r.code && r.size > code.size {
					code = r
				} else if !r.code && r.size > pointer.size {
					pointer = r
				}
			}
			if code.size < 8192 || pointer.size < 8192 {
				t.Fatal("insufficient native region fixtures")
			}
			modes := []int64{0, 1, 2, 8}
			var sizeUnits int
			for _, arm := range modes {
				ma997Mode.Store(arm)
				call, e := env.open(root.Rep)
				mustOK(t, e)
				table, _, e := exeLoad(call)
				mustOK(t, e)

				wantCompact := arm == 1 || arm == 2
				if (table.compact != nil) != wantCompact {
					t.Fatalf("unexpected replay lookup choice arm=%d compact=%v", arm, table.compact != nil)
				}
				sizeUnits = len(native.units)
				for _, u := range native.units {
					if v, ok := table.ma997Find(u.hash); !ok || v != u.va {
						t.Fatal("native roster differs")
					}
				}
				if wantCompact {
					t.Logf("MA997 compact fixture=%s arm=%d slots=%d bytes=%d", name, arm, len(table.compact.rows), len(table.compact.rows)*8+len(table.compact.fan)*4)
				}

				var exact bytes.Buffer
				n, h, e := env.reconstruct(root.Rep, &exact)
				mustOK(t, e)
				if h != hash || n != int64(len(b)) || !bytes.Equal(exact.Bytes(), b) {
					t.Fatal("native whole image changed")
				}
			}
			t.Logf("MA997 units fixture=%s n=%d canonical=%x", name, sizeUnits, can.SHA)
			for round := range 4 {
				for j := range modes {
					arm := modes[(round+j)%len(modes)]
					ma997Mode.Store(arm)
					for _, fresh := range []bool{false, true} {
						for _, q := range []struct {
							lane   string
							off, n int64
						}{
							{"raw-header", 0, 100}, {"code-4k", code.off + 261, 4096}, {"pointer-4k", pointer.off + 109, 4096},
							{"wide-code", code.off + 32, min(2<<20, code.size-32)}, {"full-prefix", 0, min(2<<20, int64(len(b)))},
						} {
							headers := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", q.off, q.off+q.n-1)}
							exact := fmt.Sprintf("bytes %d-%d/%d", q.off, q.off+q.n-1, len(b))
							read := func() {
								r := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, "/b/exe", nil, headers)
								got, e := io.ReadAll(r.Body)
								r.Body.Close()
								mustOK(t, e)
								if r.StatusCode != 206 || r.Header.Get("Content-Range") != exact || !bytes.Equal(got, b[q.off:q.off+q.n]) {
									t.Fatal("signed image bytes differ")
								}
							}
							l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
							if !fresh {
								read()
							}
							runtime.GC()
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							var observations []int64
							r0 := l.s.rep.rangeReads.Load()
							base := time.Now()
							for range 4 {
								if fresh {
									l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
								}
								w := time.Now()
								read()
								observations = append(observations, time.Since(w).Nanoseconds())
							}
							wall := time.Since(base).Nanoseconds()
							runtime.ReadMemStats(&z)
							sort.Slice(observations, func(i, j int) bool { return observations[i] < observations[j] })
							if l.s.rep.rangeReads.Load()-r0 != 4 {
								t.Fatal("missed native executable read")
							}
							t.Logf("MA997 fixture=%s lane=%s fresh=%v round=%d arm=%d B=%d N=%d wall=%d max=%d", name, q.lane, fresh, round, arm, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, wall, observations[len(observations)-1])
						}
					}
				}
			}
		})
	}
	ma997Mode.Store(0)
}

type ma997Row struct{ key, off uint32 }
type ma997Units struct {
	rows []ma997Row
	fan  []uint32
	base uint64
	z    uint32
	n    uint32
	zOK  bool
}

const ma997ProbeLimit = 96
const ma997BucketLimit = 96

func ma997Mix(x uint32) uint32 {
	x ^= x >> 16
	x *= 0x7feb352d
	x ^= x >> 15
	x *= 0x846ca68b
	return x ^ (x >> 16)
}
func ma997Slot(x uint32, n int) int { return int(uint64(ma997Mix(x)) * uint64(n) >> 32) }
func (t *exeTables) ma997Find(k uint32) (uint64, bool) {
	d := t.compact
	if d == nil {
		v, ok := t.units[k]
		return v, ok
	}
	if len(d.fan) != 0 {
		j := k >> 22
		rows := d.rows[d.fan[j]:d.fan[j+1]]
		lo, hi := 0, len(rows)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if rows[mid].key < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < len(rows) && rows[lo].key == k {
			return d.base + uint64(rows[lo].off), true
		}
		return 0, false
	}
	if k == 0 {
		if d.zOK {
			return d.base + uint64(d.z), true
		}
		return 0, false
	}
	i := ma997Slot(k, len(d.rows))
	for range ma997ProbeLimit {
		v := d.rows[i]
		if v.key == k {
			return d.base + uint64(v.off), true
		}
		if v.key == 0 {
			return 0, false
		}
		i++
		if i == len(d.rows) {
			i = 0
		}
	}
	return 0, false
}

// A nil result intentionally leaves all validation and compatibility to the stock parser.
func ma997Build(b []byte, mode int64) *ma997Units {
	n, k := binary.Uvarint(b)
	if k <= 0 || n > exeMaxUnits || n > uint64(len(b)) || n == 0 {
		return nil
	}
	b = b[k:]
	d := &ma997Units{n: uint32(n)}
	next := func(r []byte, i uint64, prev uint64) (rest []byte, va uint64, key uint32, ok bool) {
		v, k := binary.Uvarint(r)
		if k <= 0 || len(r) < k+4 || (i > 0 && v == 0) {
			return nil, 0, 0, false
		}
		va = prev + v
		if i == 0 {
			d.base = va
		}
		if va < d.base || va-d.base > math.MaxUint32 {
			return nil, 0, 0, false
		}
		return r[k+4:], va, binary.LittleEndian.Uint32(r[k:]), true
	}
	if mode == 1 {
		d.rows = make([]ma997Row, (n*5+3)/4+1)
		var va uint64
		for i := range n {
			var key uint32
			var ok bool
			b, va, key, ok = next(b, i, va)
			if !ok {
				return nil
			}
			off := uint32(va - d.base)
			if key == 0 {
				if d.zOK {
					return nil
				}
				d.z, d.zOK = off, true
				continue
			}
			j := ma997Slot(key, len(d.rows))
			inserted := false
			for range ma997ProbeLimit {
				if d.rows[j].key == key {
					return nil
				}
				if d.rows[j].key == 0 {
					d.rows[j] = ma997Row{key, off}
					inserted = true
					break
				}
				j++
				if j == len(d.rows) {
					j = 0
				}
			}
			if !inserted {
				return nil
			}
		}
		if len(b) != 0 {
			return nil
		}
		return d
	}
	orig := b
	d.fan = make([]uint32, 1025)
	var va uint64
	for i := range n {
		var key uint32
		var ok bool
		b, va, key, ok = next(b, i, va)
		if !ok {
			return nil
		}
		at := (key >> 22) + 1
		d.fan[at]++
		if d.fan[at] > ma997BucketLimit {
			return nil
		}
	}
	if len(b) != 0 {
		return nil
	}
	for i := 1; i < len(d.fan); i++ {
		d.fan[i] += d.fan[i-1]
	}
	var cursor [1024]uint32
	copy(cursor[:], d.fan[:1024])
	d.rows = make([]ma997Row, n)
	b, va = orig, 0
	for i := range n {
		var key uint32
		var ok bool
		b, va, key, ok = next(b, i, va)
		if !ok {
			return nil
		}
		j := key >> 22
		d.rows[cursor[j]] = ma997Row{key, uint32(va - d.base)}
		cursor[j]++
	}
	for i := range 1024 {
		x := d.rows[d.fan[i]:d.fan[i+1]]
		if len(x) < 2 {
			continue
		}
		slices.SortFunc(x, func(a, b ma997Row) int {
			if a.key < b.key {
				return -1
			}
			if a.key > b.key {
				return 1
			}
			return 0
		})
		for j := 1; j < len(x); j++ {
			if x[j-1].key == x[j].key {
				return nil
			}
		}
	}
	return d
}
func TestMA997NarrowFallback(t *testing.T) {
	wide := []exeUnit{{va: 0, hash: 0}, {va: 1 << 33, hash: 7}}
	normal := []exeUnit{{va: 1 << 40, hash: 0}, {va: (1 << 40) + math.MaxUint32, hash: 7}}
	for _, m := range []int64{1, 2} {
		if ma997Build(exeUnitTable(wide), m) != nil {
			t.Fatal("did not fall back for wide addresses")
		}
		u := ma997Build(exeUnitTable(normal), m)
		if u == nil {
			t.Fatal("ordinary boundary was rejected")
		}
		tab := &exeTables{compact: u}
		for _, q := range normal {
			if v, ok := tab.ma997Find(q.hash); !ok || v != q.va {
				t.Fatal("exact value was not preserved")
			}
		}
		if _, ok := tab.ma997Find(6); ok {
			t.Fatal("treated missing key as present")
		}
	}
}
