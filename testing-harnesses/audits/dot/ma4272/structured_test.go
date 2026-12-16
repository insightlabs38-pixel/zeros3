package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

type ma4272Trace struct {
	repSource
	sizes, reads [][32]byte
}

func (t *ma4272Trace) Size(id [32]byte) (int64, error) {
	t.sizes = append(t.sizes, id)
	return t.repSource.Size(id)
}

func (t *ma4272Trace) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	t.reads = append(t.reads, id)
	return t.repSource.ReadAt(id, p, off)
}

func (t *ma4272Trace) DirectVerified(id [32]byte) bool {
	return repAlreadyVerified(t.repSource, id)
}

type ma4272Fake struct {
	n    int64
	b    []byte
	fail error
}

func (s *ma4272Fake) Size([32]byte) (int64, error) { return s.n, s.fail }
func (s *ma4272Fake) ReadAt(_ [32]byte, p []byte, off int64) (int, error) {
	if off >= int64(len(s.b)) {
		return 0, io.EOF
	}
	n := copy(p, s.b[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func TestMA4272ErrorParity(t *testing.T) {
	b := []byte("stable content")
	sum := sha256.Sum256(b)
	off := int64(len(b))
	absent := errors.New("lookup missing")
	for _, c := range []struct {
		name      string
		src       ma4272Fake
		decl, max int64
	}{
		{"good", ma4272Fake{n: off, b: b}, off, off},
		{"unlisted", ma4272Fake{n: off, b: b}, -1, off},
		{"mismatch", ma4272Fake{n: off, b: b}, off + 1, off + 1},
		{"cap", ma4272Fake{n: off, b: b}, off, off - 1},
		{"short", ma4272Fake{n: off, b: b[:1]}, off, off},
		{"digest", ma4272Fake{n: off, b: bytes.Repeat([]byte{0}, len(b))}, off, off},
		{"neg", ma4272Fake{n: -1}, -1, off},
		{"oversize", ma4272Fake{n: 1 + 32<<20}, -1, off},
		{"size-error", ma4272Fake{n: off, b: b, fail: absent}, off, off},
	} {
		t.Run(c.name, func(t *testing.T) {
			var value [2][]byte
			var err [2]error
			var stat, reads [2]int
			for v := range 2 {
				trace := &ma4272Trace{repSource: &c.src}
				call := &repCall{env: &repEnv{Src: trace, Limits: repLimits{MaxWhole: c.max}}, Rep: &repObject{}}
				if c.decl >= 0 {
					call.Rep.Members = []repMember{{Role: repStored, SHA: sum, Size: c.decl}}
				}
				f := call.ma4272StockStructuredGet
				if v == 1 {
					f = call.structuredGet
				}
				value[v], err[v] = f(sum)
				stat[v], reads[v] = len(trace.sizes), len(trace.reads)
			}
			probe := 2
			if c.name == "neg" || c.name == "oversize" || c.name == "size-error" {
				probe = 1
			}
			if !bytes.Equal(value[0], value[1]) || fmt.Sprint(err[0]) != fmt.Sprint(err[1]) || reads[0] != reads[1] || stat != [2]int{probe, 1} {
				t.Fatal("changed bytes/error/read trace", err, stat, reads)
			}
			if c.name != "good" && c.name != "unlisted" && err[1] == nil {
				t.Fatal("fixture unexpectedly successful", c.name)
			}
		})
	}
}

func TestMA4272NativeTrace(t *testing.T) {
	dir := os.Getenv("ZEROS3_MA4272_FIXTURES")
	m, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	mustOK(t, e)
	var files []struct {
		File, Sha256 string
		Size         int
	}
	mustOK(t, json.Unmarshal(m, &files))
	counts := map[repKind]int{}
	for _, f := range files {
		t.Run(f.File, func(t *testing.T) {
			data, e := os.ReadFile(filepath.Join(dir, "data", f.File))
			mustOK(t, e)
			if len(data) != f.Size || fmt.Sprintf("%x", sha256.Sum256(data)) != f.Sha256 {
				t.Fatal("wrong fixture", f)
			}
			l := newAuthLab(t)
			l.put(f.File, data)
			l.s.rep.hardCodecs.Store(true)
			mem := map[[32]byte][]byte{}
			root, _, e := l.s.repConstructMem(l.man(f.File), bytes.NewReader(data), nil, 0, true, mem)
			if root == nil || e != nil {
				return
			}
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			src.mem = mem
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			rep := c.Rep
			if rep.Kind != repKindParquet && rep.Kind != repKindSST {
				return
			}
			counts[rep.Kind]++
			n := int64(len(data))
			var measured [3]int
			signed := gf2SignedReader(t, l)
			for _, q := range [][2]int64{{0, 1}, {n - 8, 8}, {n / 3, min(4096, n/2)}, {n / 2, 0}, {0, n}} {
				var stats [2]*ma4272Trace
				var emits [2]any
				for i := range 2 {
					tr := &ma4272Trace{repSource: src, sizes: make([][32]byte, 0, 256), reads: make([][32]byte, 0, 128)}
					call := &repCall{env: &repEnv{Src: tr, Limits: repProdLimits}, Rep: rep}
					out := &bytes.Buffer{}
					var e error
					if rep.Kind == repKindParquet {
						if i == 1 {
							emits[i], e = repSCParquetRangeTo(call, out, q[0], q[1])
						} else {
							wire, e := repSCparquetRecipe(call)
							mustOK(t, e)
							emits[i], e = repPQDecodeRange(out, wire, call.ma4272StockStructuredGet, q[0], q[1], repStructuredParquetLimits())
							mustOK(t, e)
						}
					} else if i == 1 {
						var b []byte
						b, emits[i], e = repSCReadSSTRange(call, q[0], q[1])
						out.Write(b)
					} else {
						wire, e := repSCsstRecipe(call)
						mustOK(t, e)
						emits[i], e = repSSDecodeRange(out, wire, call.ma4272StockStructuredGet, q[0], q[1], repStructuredSSTLimits())
						mustOK(t, e)
					}
					mustOK(t, e)
					if !bytes.Equal(out.Bytes(), data[q[0]:q[0]+q[1]]) {
						t.Fatal("typed bytes differ", q)
					}
					stats[i] = tr
				}
				x, y := stats[0], stats[1]
				if !reflect.DeepEqual(emits[0], emits[1]) || !reflect.DeepEqual(x.reads, y.reads) || len(x.sizes) != 2*len(y.sizes) {
					t.Fatal("component operations differ", q, emits, len(x.sizes), len(y.sizes))
				}
				for k, id := range y.sizes {
					if x.sizes[2*k] != id || x.sizes[2*k+1] != id {
						t.Fatal("size operation order differs")
					}
				}
				measured[0] += len(x.sizes)
				measured[1] += len(y.sizes)
				measured[2] += len(y.reads)
				if q[1] > 0 {
					start, count := int(q[0]), int(q[1])
					if q[1] == n {
						start, count = 0, 0
					}
					if !bytes.Equal(signed(f.File, start, count), data[q[0]:q[0]+q[1]]) {
						t.Fatal("signed output differs", q)
					}
				}
			}
			if measured[1] == 0 {
				t.Fatal("no structured component was fetched", rep.Kind)
			}
			t.Logf("MA4272 exact fixture=%s kind=%v size_stock=%d size_candidate=%d reads_each=%d", f.File, rep.Kind, measured[0], measured[1], measured[2])
		})
	}
	if counts[repKindSST] < 2 || counts[repKindParquet] < 2 {
		t.Fatal("insufficient exact typed native coverage", counts, strings.TrimSpace(dir))
	}
}

func TestMA4272NativePhysical(t *testing.T) {
	s := repOpenStore(t, repModePrefer)
	const n = 128
	var ids [n][32]byte
	var payload [n][]byte
	var members []repMember
	for i := range n {
		b := make([]byte, 2048+(i%8)*193)
		for k := 0; k < len(b); k += 32 {
			v := sha256.Sum256(binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint64(nil, uint64(i)), uint64(k)))
			copy(b[k:], v[:])
		}
		id, e := s.casWrite(b)
		mustOK(t, e)
		if _, ok := s.packLookup(id); ok {
			t.Fatal("not a loose-only control")
		}
		ids[i], payload[i] = id, b
		members = append(members, repMember{Role: repStored, SHA: id, Size: int64(len(b))})
	}
	for _, placement := range []string{"loose", "sealed"} {
		if placement == "sealed" {
			b, e := s.newPackBuilder(tierHot, nil, n)
			mustOK(t, e)
			defer b.Abort()
			for i, id := range ids {
				b.Add(id, payload[i])
			}
			staged, entries, e := b.Finish()
			mustOK(t, e)
			_, e = s.publishPack(tierHot, staged, entries)
			mustOK(t, e)
			for _, id := range ids {
				if _, ok := s.packLookup(id); !ok {
					t.Fatal("missing sealed control")
				}
			}
		}
		trials := 6
		if testRace {
			trials = 1
		}
		for round := range trials {
			for arm := range 2 {
				v := (arm + round) & 1
				src := s.newRepSource(nil, nil)
				tr := &ma4272Trace{repSource: src, sizes: make([][32]byte, 0, 256), reads: make([][32]byte, 0, 128)}
				call := &repCall{env: &repEnv{Src: tr, Limits: repProdLimits}, Rep: &repObject{Members: members}}
				f := call.ma4272StockStructuredGet
				if v == 1 {
					f = call.structuredGet
				}
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				start := time.Now()
				for i, id := range ids {
					b, e := f(id)
					mustOK(t, e)
					if !bytes.Equal(b, payload[i]) {
						t.Fatal("physical bytes differ", i, placement)
					}
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&m1)
				src.close()
				if len(tr.sizes) != (2-v)*n || len(tr.reads) != n {
					t.Fatal("physical calls differ", placement, v, len(tr.sizes), len(tr.reads))
				}
				t.Logf("MA4272 physical placement=%s round=%d arm=%d stat=%d reads=%d ns=%d alloc=%d", placement, round, v, len(tr.sizes), len(tr.reads), ns, m1.TotalAlloc-m0.TotalAlloc)
			}
		}
	}
}
