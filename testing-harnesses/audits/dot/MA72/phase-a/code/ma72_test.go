package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

func m72OK(t testing.TB, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

type m72Meter struct {
	io.ReaderAt
	body, calls int64
	limit       int64
}

func (m *m72Meter) ReadAt(p []byte, off int64) (int, error) {
	m.calls++
	if m.limit > 0 && off+int64(len(p)) > m.limit {
		return 0, io.ErrUnexpectedEOF
	}
	n, e := m.ReaderAt.ReadAt(p, off)
	m.body += int64(n)
	return n, e
}
func (m *m72Meter) reset() { m.body, m.calls = 0, 0 }

type m72Memory map[[32]byte][]byte

func (m m72Memory) Size(id [32]byte) (int64, error) {
	if b, ok := m[id]; ok {
		return int64(len(b)), nil
	}
	return 0, errRepMissing
}
func (m m72Memory) ReadAt(id [32]byte, p []byte, a int64) (int, error) {
	b, ok := m[id]
	if !ok {
		return 0, errRepMissing
	}
	if a < 0 || a > int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[a:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

type m72Case struct {
	raw []byte
	c   *repCall
	m   *m72Meter
	tab *splTable
}

func m72Check(t testing.TB, raw []byte, id [32]byte, e *repEnv, m *m72Meter) m72Case {
	t.Helper()
	n, sha, err := e.reconstruct(id, io.Discard)
	if err != nil || n != int64(len(raw)) || sha != sha256.Sum256(raw) {
		t.Fatalf("whole proof output: %x %d %v", sha, n, err)
	}
	c, err := e.open(id)
	m72OK(t, err)
	table, err := splRecipe(c)
	m72OK(t, err)
	return m72Case{raw, c, m, table}
}

func m72Pattern(n int, seed uint64) []byte {
	r := rand.New(rand.NewPCG(100972, seed))
	x := make([]byte, n)
	for i := range x {
		x[i] = byte(r.IntN(19) + 54)
	}
	return x
}
func m72Gzip(t testing.TB, raw []byte) []byte {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	_, e := w.Write(raw)
	m72OK(t, e)
	m72OK(t, w.Close())
	return b.Bytes()
}
func m72Tar(t testing.TB) []byte {
	t.Helper()
	var body bytes.Buffer
	w := tar.NewWriter(&body)
	add := func(name string, b []byte) {
		m72OK(t, w.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(b)), Format: tar.FormatUSTAR}))
		_, e := w.Write(b)
		m72OK(t, e)
	}
	for i := 0; i < 7; i++ {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		for j := range 3 {
			kind := uint16(zip.Deflate)
			if j == 1 {
				kind = zip.Store
			}
			f, e := z.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("%d.txt", j), Method: kind})
			m72OK(t, e)
			_, e = f.Write(m72Pattern(64<<10, uint64(i*3+j)))
			m72OK(t, e)
		}
		m72OK(t, z.Close())
		add(fmt.Sprintf("unit%d.jar", i), b.Bytes())
		add(fmt.Sprintf("notes%d.txt", i), m72Pattern(48<<10, uint64(i+2)))
		add(fmt.Sprintf("offset%d.gz", i), m72Gzip(t, m72Pattern(420<<10, uint64(i+7))))
	}
	m72OK(t, w.Close())
	return body.Bytes()
}
func m72Native(t testing.TB, shape string) m72Case {
	t.Helper()
	var data []byte
	if shape == "tar" {
		data = m72Tar(t)
	} else {
		paths := map[string]string{"snappy": "pa_snappy_v1.parquet", "zstd": "pa_zstd_v1.parquet", "lz4": "pa_lz4_raw.parquet", "sst": "rocksdb_lz4_small.sst"}
		var e error
		data, e = os.ReadFile(filepath.Join(os.Getenv("MA72_FIXTURES"), paths[shape]))
		m72OK(t, e)
	}
	store, e := OpenStore(t.TempDir())
	m72OK(t, e)
	t.Cleanup(func() { store.Close() })
	mem := map[[32]byte][]byte{}
	info := manifestV1{ManifestUUID: "ma72-" + shape, TotalLength: int64(len(data)), ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
	root, canon, e := store.spliceConstruct(info, bytes.NewReader(data), 0, mem, splOpts{hard: true}, nil)
	m72OK(t, e)
	t.Cleanup(canon.close)
	src := store.newRepSource(root.Descs, nil)
	src.mem = mem
	meter := &m72Meter{ReaderAt: canon.File}
	env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(24 << 20), Body: func(id [32]byte, n int64) (io.ReaderAt, error) {
		if id != canon.SHA || n != canon.Size {
			return nil, errRepMissing
		}
		return meter, nil
	}}
	return m72Check(t, data, root.Rep, env, meter)
}
func m72Synthetic(t testing.TB, count, width, piece int) m72Case {
	t.Helper()
	data := m72Pattern(count*width, 5)
	m := m72Memory{}
	sb := append([]byte(nil), splMagic...)
	sb = binary.AppendUvarint(sb, uint64(count))
	for range count {
		sb = splAppendSeg(sb, splSeg{kind: splCopy, outLen: int64(width)})
	}
	rm := []repMember{}
	for i := 0; i < len(sb); i += piece {
		part := sb[i:min(len(sb), i+piece)]
		h := sha256.Sum256(part)
		m[h] = part
		rm = append(rm, repMember{Role: repStored, SHA: h, Size: int64(len(part))})
	}
	body := sha256.Sum256(data)
	wire := binary.AppendUvarint([]byte{0}, uint64(len(rm)))
	rm = append(rm, repMember{Role: repBody, SHA: body, Size: int64(len(data))})
	r := &repObject{Kind: repKindSplice, Size: int64(len(data)), Recipe: wire, Members: rm}
	serialized, e := r.marshal()
	m72OK(t, e)
	id := sha256.Sum256(serialized)
	m[id] = serialized
	meter := &m72Meter{ReaderAt: bytes.NewReader(data)}
	env := &repEnv{Src: m, Limits: repProdLimits, Cache: newRepReadCache(64 << 20), Body: func(id [32]byte, n int64) (io.ReaderAt, error) {
		if id != body || n != int64(len(data)) {
			return nil, errRepMissing
		}
		return meter, nil
	}}
	return m72Check(t, data, id, env, meter)
}
func (x m72Case) read(t testing.TB, off, n int64, buf *bytes.Buffer) {
	t.Helper()
	x.c.work = nil
	buf.Reset()
	p, e := repRangeReader(x.c, off, n)
	m72OK(t, e)
	if p == nil {
		t.Fatal("no native splice reader")
	}
	m72OK(t, p(buf))
	if !bytes.Equal(buf.Bytes(), x.raw[off:off+n]) {
		t.Fatalf("range %d+%d differs", off, n)
	}
}
func m72Log(t testing.TB, o any) {
	j, e := json.Marshal(o)
	m72OK(t, e)
	t.Log(string(j))
}

var m72NativeShapes = []string{"tar", "snappy", "zstd", "lz4", "sst"}

func TestMA72Boundary(t *testing.T) {
	for _, name := range append([]string{"synthetic"}, m72NativeShapes...) {
		t.Run(name, func(t *testing.T) {
			var x m72Case
			if name == "synthetic" {
				x = m72Synthetic(t, 2048, 128, 8192)
			} else {
				x = m72Native(t, name)
			}
			var b bytes.Buffer
			kinds := map[byte]int{}
			seen := 0
			for i, s := range x.tab.segs {
				kinds[s.kind]++
				if i > 0 && seen < 80 {
					for _, width := range []int64{1, 7, 128, 4096} {
						a := max(0, s.out-3)
						n := min(width, int64(len(x.raw))-a)
						x.m.reset()
						x.read(t, a, n, &b)
						if i < 8 && width == 128 {
							m72Log(t, map[string]any{"type": "boundary", "shape": name, "index": i, "want": n, "logical_B": x.m.body, "calls": x.m.calls, "left": x.tab.segs[i-1].kind, "right": s.kind})
						}
					}
					seen++
				}
			}
			m72Log(t, map[string]any{"type": "scope", "shape": name, "rep": fmt.Sprintf("%x", x.c.ID), "target": fmt.Sprintf("%x", sha256.Sum256(x.raw)),
				"segs": len(x.tab.segs), "table_B": x.tab.raw, "deep_B": x.tab.plain, "kinds": kinds, "boundary_count": seen})
		})
	}
}
func BenchmarkMA72Table(b *testing.B) {
	for _, pair := range []struct{ count, piece int }{{512, 32768}, {8192, 32768}, {32768, 4096}, {32768, 128 << 10}} {
		b.Run(fmt.Sprintf("%d/%d", pair.count, pair.piece), func(b *testing.B) {
			x := m72Synthetic(b, pair.count, 24, pair.piece)
			x.c.env.Cache = nil
			b.ReportAllocs()
			for b.Loop() {
				table, e := splRecipe(x.c)
				m72OK(b, e)
				if len(table.segs) != pair.count {
					b.Fatal("segment count")
				}
			}
		})
	}
}
func BenchmarkMA72Ranges(b *testing.B) {
	for _, name := range append([]string{"synthetic"}, m72NativeShapes...) {
		b.Run(name, func(b *testing.B) {
			var x m72Case
			if name == "synthetic" {
				x = m72Synthetic(b, 4096, 128, 8192)
			} else {
				x = m72Native(b, name)
			}
			for _, width := range []int64{128, 4096, 65536} {
				b.Run(fmt.Sprint(width), func(b *testing.B) {
					if len(x.tab.segs) < 2 {
						b.Fatal("metadata lacks boundary")
					}
					o := max(0, x.tab.segs[len(x.tab.segs)/2].out-5)
					n := min(width, int64(len(x.raw))-o)
					var buf bytes.Buffer
					buf.Grow(int(n))
					x.m.reset()
					b.ReportAllocs()
					for b.Loop() {
						x.read(b, o, n, &buf)
					}
					b.ReportMetric(float64(x.m.body)/float64(b.N), "bodyB/op")
					b.ReportMetric(float64(x.m.calls)/float64(b.N), "bodyCalls/op")
				})
			}
		})
	}
}
