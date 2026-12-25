package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/adler32"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

type hdfChunk924 struct {
	Coord               []int
	Offset, Bytes, Mask int
	SHA256              string
}
type hdfFilter924 struct{ Code int }
type hdfShape924 struct {
	Source, Dataset   string
	Shape, ChunkShape []int
	Itemsize          int
	Filters           []hdfFilter924
	Chunks            []hdfChunk924
}
type irSink924 struct {
	plain bytes.Buffer
	units [][]byte
}

func (s *irSink924) Plain(b []byte) error { _, e := s.plain.Write(b); return e }
func (s *irSink924) Unit(i int, b []byte) error {
	if i != len(s.units) {
		return fmt.Errorf("unit order")
	}
	s.units = append(s.units, bytes.Clone(b))
	return nil
}

type hdfView924 struct {
	gap, table, plain, unshuffle []byte
	raw                          []byte
	shape                        hdfShape924
}

func cpu924() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func num924(p []byte, w int, decode bool) []byte {
	if w <= 1 {
		return p
	}
	if len(p)%w != 0 {
		panic("exact type width")
	}
	n := len(p) / w
	out := make([]byte, len(p))
	for i := range n {
		for j := range w {
			if decode {
				out[i*w+j] = p[j*n+i]
			} else {
				out[j*n+i] = p[i*w+j]
			}
		}
	}
	return out
}
func field924(b []byte, n int) []byte  { return binary.AppendUvarint(b, uint64(n)) }
func appendBlob924(b, x []byte) []byte { return append(field924(b, len(x)), x...) }
func makeHDF924(t *testing.T, raw []byte, shape hdfShape924) hdfView924 {
	t.Helper()
	v := hdfView924{raw: raw, shape: shape, table: field924(nil, len(shape.Chunks))}
	// metadata rows were obtained from public HDF5 library, source offset order checked by independent Python.
	sort.Slice(shape.Chunks, func(i, j int) bool { return shape.Chunks[i].Offset < shape.Chunks[j].Offset })
	prev := 0
	plainLen := shape.Itemsize
	for _, n := range shape.ChunkShape {
		plainLen *= n
	}
	var totalDeflate, totalSketch, totalUnits int
	at, cpu := time.Now(), cpu924()
	for i, c := range shape.Chunks {
		if c.Offset < prev || c.Bytes < 6 || c.Offset > len(raw)-c.Bytes || c.Mask != 0 {
			t.Fatal("verified known physical chunk extent")
		}
		orig := raw[c.Offset : c.Offset+c.Bytes]
		x := sha256.Sum256(orig)
		want, e := hex.DecodeString(c.SHA256)
		if e != nil || !bytes.Equal(x[:], want) {
			t.Fatal("chunk source identity")
		}
		if orig[0]&15 != 8 || orig[1]&0x20 != 0 || ((int(orig[0])<<8)|int(orig[1]))%31 != 0 {
			t.Fatal("known zlib header")
		}
		r, e := zlib.NewReader(bytes.NewReader(orig))
		if e != nil {
			t.Fatal(e)
		}
		plain, e := io.ReadAll(io.LimitReader(r, int64(plainLen)+1))
		if e != nil || r.Close() != nil || len(plain) != plainLen {
			t.Fatal("exact zlib decoded extent", e)
		}
		if adler32.Checksum(plain) != binary.BigEndian.Uint32(orig[len(orig)-4:]) {
			t.Fatal("zlib trailer")
		}
		sink := &irSink924{}
		st, rest, e := repIREncodeStream(bytes.NewReader(orig[2:len(orig)-4]), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Mode: "balanced", PlainHint: int64(plainLen), Workers: 1}, sink)
		if e != nil || len(rest) != 0 || st.StreamLen != int64(len(orig)-6) || st.PlainLen != int64(len(plain)) || !bytes.Equal(sink.plain.Bytes(), plain) {
			t.Fatal("native exact deflate model", shape.Source, i, e, len(rest))
		}
		var out bytes.Buffer
		e = repIRReconstructStream(&out, st.Skeleton, func(i int) ([]byte, error) {
			if i < 0 || i >= len(sink.units) {
				return nil, fmt.Errorf("unit")
			}
			return sink.units[i], nil
		}, bytes.NewReader(plain), repIRStreamDecodeOptions{Workers: 1})
		if e != nil || !bytes.Equal(out.Bytes(), orig[2:len(orig)-4]) {
			t.Fatal("native exact deflate stream", shape.Source, i, e)
		}
		gap := raw[prev:c.Offset]
		v.gap = append(v.gap, gap...)
		v.table = field924(v.table, len(gap))
		v.table = field924(v.table, plainLen)
		v.table = field924(v.table, len(orig))
		v.table = append(v.table, orig[:2]...)
		v.table = append(v.table, orig[len(orig)-4:]...)
		v.table = appendBlob924(v.table, st.Skeleton)
		v.table = field924(v.table, len(sink.units))
		for _, u := range sink.units {
			v.table = appendBlob924(v.table, u)
			totalUnits += len(u)
		}
		v.plain = append(v.plain, plain...)
		v.unshuffle = append(v.unshuffle, num924(plain, shape.Itemsize, true)...)
		totalDeflate += len(orig)
		totalSketch += len(st.Skeleton)
		prev = c.Offset + c.Bytes
	}
	v.gap = append(v.gap, raw[prev:]...)
	id := sha256.Sum256(raw)
	v.table = append(v.table, id[:]...)
	t.Logf("source924 file=%s chunks=%d compressed=%d plain=%d skeleton=%d units=%d table=%d gaps=%d cpu=%s wall=%s", shape.Source, len(shape.Chunks), totalDeflate, len(v.plain), totalSketch, totalUnits, len(v.table), len(v.gap), cpu924()-cpu, time.Since(at))
	return v
}
func replayHDF924(t *testing.T, gap, table, plain []byte, w int, unshuffle bool) []byte {
	t.Helper()
	read := func() int {
		n, k := binary.Uvarint(table)
		if k <= 0 || n > 1<<30 {
			t.Fatal("recipe integer")
		}
		table = table[k:]
		return int(n)
	}
	take := func(n int) []byte {
		if n < 0 || n > len(table) {
			t.Fatal("table extent")
		}
		p := table[:n]
		table = table[n:]
		return p
	}
	var out []byte
	g, p := 0, 0
	n := read()
	if n < 1 || n > 10000 {
		t.Fatal("count")
	}
	for range n {
		ng, np, nc := read(), read(), read()
		if ng > len(gap)-g || np > len(plain)-p || nc < 6 {
			t.Fatal("component extent")
		}
		hdr := take(2)
		tail := take(4)
		sk := take(read())
		nu := read()
		if nu > 10000 {
			t.Fatal("units")
		}
		units := make([][]byte, nu)
		for i := range units {
			units[i] = take(read())
		}
		b := plain[p : p+np]
		if unshuffle {
			b = num924(b, w, false)
		}
		var encoded bytes.Buffer
		e := repIRReconstructStream(&encoded, sk, func(i int) ([]byte, error) {
			if i < 0 || i >= len(units) {
				return nil, fmt.Errorf("unit")
			}
			return units[i], nil
		}, bytes.NewReader(b), repIRStreamDecodeOptions{Workers: 1})
		if e != nil || encoded.Len()+6 != nc || adler32.Checksum(b) != binary.BigEndian.Uint32(tail) {
			t.Fatal("exact zlib reconstruction", e)
		}
		out = append(out, gap[g:g+ng]...)
		out = append(out, hdr...)
		out = append(out, encoded.Bytes()...)
		out = append(out, tail...)
		g += ng
		p += np
	}
	out = append(out, gap[g:]...)
	id := sha256.Sum256(out)
	if p != len(plain) || len(table) != 32 || !bytes.Equal(table, id[:]) {
		t.Fatal("exact complete HDF5 source")
	}
	return out
}
func TestBacklogHDFDeflate924(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	root := os.Getenv("ZEROS3_BACKLOG_924_ROOT")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile(filepath.Join(root, "hdfgeometry923-study", "geometry.json"))
	must(e)
	// The geometry JSON uses underscore keys; decode actual chunks separately into a typed alias.
	var rows []struct {
		Source, Dataset string
		Shape           []int
		ChunkShape      []int `json:"chunk_shape"`
		Itemsize        int
		Filters         []hdfFilter924
		Chunks          []hdfChunk924
	}
	must(json.Unmarshal(b, &rows))
	if len(rows) != 2 {
		t.Fatal("two genuine datasets")
	}
	var views []hdfView924
	for _, r := range rows {
		raw, e := os.ReadFile(filepath.Join(root, "stem918-corpus", r.Source))
		must(e)
		shape := hdfShape924{r.Source, r.Dataset, r.Shape, r.ChunkShape, r.Itemsize, r.Filters, r.Chunks}
		v := makeHDF924(t, raw, shape)
		if !bytes.Equal(replayHDF924(t, v.gap, v.table, v.plain, shape.Itemsize, false), raw) || !bytes.Equal(replayHDF924(t, v.gap, v.table, v.unshuffle, shape.Itemsize, true), raw) {
			t.Fatal("exact source projection")
		}
		views = append(views, v)
	}
	for mode := 0; mode < 3; mode++ {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			defer func() { s.Close() }()
			must(s.CreateBucket("b"))
			put := func(k string, b []byte) {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				must(e)
			}
			for i, v := range views {
				k := fmt.Sprint(i)
				if mode == 0 {
					put(k, v.raw)
				} else {
					p := v.plain
					if mode == 2 {
						p = v.unshuffle
					}
					put(k+"/data", p)
					put(k+"/gap", v.gap)
					put(k+"/table", v.table)
				}
			}
			must(s.Close())
			co := defaultCompactOptions()
			co.TargetBytes = 2 << 20
			co.MinBytes = 1
			co.Compress = true
			co.PackSmall = true
			_, e = compactStore(dir, co)
			must(e)
			rp, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, KeepUnchanged: true})
			must(e)
			if !rp.LiveSetOK {
				t.Fatal("native recode proof")
			}
			s, e = OpenStore(dir)
			must(e)
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			if !rr.OK() {
				t.Fatal(rr.Issues)
			}
			var packed int64
			var records int
			for _, u := range s.packUsagesLive(rr.liveSet()) {
				packed += u.Size
				records += u.Records
			}
			var phys, logical int64
			must(filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if d.Type().IsRegular() {
					f, e := d.Info()
					if e != nil {
						return e
					}
					logical += f.Size()
					phys += f.Sys().(*syscall.Stat_t).Blocks * 512
				}
				return nil
			}))
			t.Logf("store924 mode=%d packbytes=%d logical=%d physical=%d records=%d", mode, packed, logical, phys, records)
			read := func(k string, w []byte) []byte {
				_, sm, e := s.headServed("b", k)
				must(e)
				b, e := s.readServedRange(sm, 0, int64(len(w)))
				must(e)
				if !bytes.Equal(b, w) {
					t.Fatal("exact native component")
				}
				return b
			}
			for i, v := range views {
				for rep := 0; rep < 2; rep++ {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at, cpu := time.Now(), cpu924()
					tr := &packTrace{}
					s.packTrace = tr
					k := fmt.Sprint(i)
					var got []byte
					if mode == 0 {
						got = read(k, v.raw)
					} else {
						p := v.plain
						if mode == 2 {
							p = v.unshuffle
						}
						got = replayHDF924(t, read(k+"/gap", v.gap), read(k+"/table", v.table), read(k+"/data", p), v.shape.Itemsize, mode == 2)
					}
					wall, spent := time.Since(at), cpu924()-cpu
					runtime.ReadMemStats(&b)
					s.packTrace = nil
					if !bytes.Equal(got, v.raw) {
						t.Fatal("complete original file")
					}
					t.Logf("read924 mode=%d file=%d rep=%d cpu=%s wall=%s alloc=%d stored=%d calls=%d", mode, i, rep, spent, wall, b.TotalAlloc-a.TotalAlloc, tr.StoredBytes.Load(), tr.ReadAts.Load())
				}
			}
			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
		})
	}
}
