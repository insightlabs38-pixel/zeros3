//go:build df248lab

package main

// DF248 lab: one arm a process, so that its peak memory is its own (testing-harnesses/deep-frontier/DF248/code/lab.sh).
// DF248_IN: what code/prep.py made. DF248_ARM: DATASET LAYOUT TARGET, LAYOUT being
//
//	block   a field of vectors, blocks of TARGET KiB (0: as shipped)
//	binary  the naive way on the same collection: a field of binary per row, read by a scan
//	flat    no store: the file's array in memory and the same kernels (what a layout can reach at best)
//
// It prints a line of JSON: load, disk, update, cold and warm queries, and the found neighbours' digest, which every arm has to share.

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func df248HWM(reset bool) int64 {
	if reset {
		debug.FreeOSMemory()
		os.WriteFile("/proc/self/clear_refs", []byte("5"), 0)
	}
	b, _ := os.ReadFile("/proc/self/status")
	_, v, _ := strings.Cut(string(b), "VmHWM:")
	n, _ := strconv.ParseInt(strings.Fields(v)[0], 10, 64)
	return n >> 10
}

func df248CPU() float64 {
	var u syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return float64(u.Utime.Nano()+u.Stime.Nano()) / 1e6
}

func df248Disk(dir string) (n int64) {
	filepath.Walk(dir, func(_ string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			n += fi.Sys().(*syscall.Stat_t).Blocks * 512
		}
		return nil
	})
	return n
}

// df248Drop takes a directory's files out of the page cache.
func df248Drop(dir string) {
	syscall.Sync()
	filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			if f, err := os.Open(p); err == nil {
				syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
				f.Close()
			}
		}
		return nil
	})
}

func TestDF248Lab(t *testing.T) {
	in := os.Getenv("DF248_IN")
	arm := strings.Fields(os.Getenv("DF248_ARM"))
	if in == "" || len(arm) != 3 {
		t.Skip("DF248_IN, DF248_ARM")
	}
	set, layout := arm[0], arm[1]
	if k := must2(strconv.Atoi(arm[2])); k > 0 {
		vecBlockMin, vecBlockTarget, vecBlockMax = k<<8, k<<10, k<<12
	}
	base, test, metric := set+".train.npy", set+".test.npy", VectorL2
	nq, hold := 100, 2000
	switch set {
	case "glove":
		metric = VectorCosine
	case "dbpedia":
		base, test, metric = "dbpedia.f64.npy", "", VectorCosine
	case "kos", "nips":
		base, test, metric = set+".npz", "", VectorCosine
	}
	limit := math.MaxInt
	if v := os.Getenv("DF248_ROWS"); v != "" {
		limit = must2(strconv.Atoi(v))
	}
	file, done, err := vecOpen(filepath.Join(in, base))
	mustOK(t, err)
	typ := TypedType{Kind: TypedVector, Elem: TypedFloat32, Dim: uint32(file.dim)}
	if set == "dbpedia" {
		typ.Elem = TypedFloat64
	}
	if strings.HasSuffix(base, ".npz") {
		typ.Kind = TypedSparse
	}
	var vecs [][]byte
	for len(vecs) < limit {
		idx, x, err := file.next()
		if err == io.EOF {
			break
		}
		mustOK(t, err)
		vecs = append(vecs, must2(typ.vecOf(idx, x, false)))
	}
	done()
	var qs [][]byte
	if test != "" {
		file, done, err := vecOpen(filepath.Join(in, test))
		mustOK(t, err)
		for range nq {
			idx, x, err := file.next()
			mustOK(t, err)
			qs = append(qs, must2(typ.vecOf(idx, x, false)))
		}
		done()
	} else { // held out of the base
		qs, vecs = vecs[len(vecs)-nq:], vecs[:len(vecs)-nq]
	}
	rows := len(vecs) - min(hold, len(vecs)/3)
	vecs, extra := vecs[:rows], slices.Clip(vecs[rows:]) // the queries may follow
	for len(extra) < hold {                              // of small sets some go in more than once
		extra = append(extra, extra...)
	}
	out := map[string]any{"set": set, "layout": layout, "target_kib": must2(strconv.Atoi(arm[2])), "rows": len(vecs), "type": typ.String(), "metric": metric}
	show := func() {
		b := must2(json.Marshal(out))
		f := bufio.NewWriter(os.Stdout)
		fmt.Fprintf(f, "LAB %s\n", b)
		f.Flush()
	}
	defer show()
	ms := func(d time.Duration) float64 { return math.Round(float64(d.Microseconds())/10) / 100 }
	pct := func(name string, d []time.Duration) {
		slices.Sort(d)
		out[name] = []float64{ms(d[len(d)/2]), ms(d[len(d)*95/100]), ms(d[len(d)*99/100])}
	}
	digest := func(l [][]VectorCandidate) string {
		h := sha256.New()
		for _, c := range l {
			for _, x := range c {
				fmt.Fprintf(h, "%x %x\n", x.Tuple, math.Float64bits(x.Distance))
			}
		}
		return fmt.Sprintf("%x", h.Sum(nil)[:6])
	}
	const k = 10
	key := func(i int) []TypedValue { return []TypedValue{TypedInt(int64(i))} }
	schema := &TypedSchema{Number: 1, Next: 3, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedInt32}, Since: 1}, {ID: 2, Name: "v", Type: typ, Since: 1}}, Key: []uint32{1}}
	if layout == "binary" {
		schema.Fields[1].Type = TypedType{Kind: TypedBinary}
	}
	mustOK(t, schema.seal())
	brute := func(q []byte, each func(fn func(tuple string, v []byte))) []VectorCandidate { // over rows of bytes, by the same kernels
		p := must2(NewVectorProbe(typ, metric, q))
		h := vecTop{k: k}
		var s vecScratch
		b := &vecBlock{typ: typ, code: map[TypedKind]byte{TypedFloat32: vecF32, TypedFloat64: vecF64}[typ.Elem], keys: []string{""}}
		each(func(tuple string, v []byte) {
			idx, e, n := typ.vecParts(v)
			x := &vecBlock{typ: b.typ, code: b.code, keys: b.keys, elems: e, norms: make([]atomic.Uint64, 1)}
			if typ.Kind == TypedSparse {
				x.at = []uint32{0, uint32(n)}
				for i := range n {
					x.idx = append(x.idx, le32(idx[4*i:]))
				}
			}
			most := math.Inf(1)
			if len(h.c) == k {
				most = h.c[0].Distance
			}
			if d, ok := x.distance(p, 0, most, &s); ok && d <= most {
				h.add(VectorCandidate{strings.Clone(tuple), d})
			}
		})
		slices.SortFunc(h.c, VectorCandidate.cmp)
		return h.c
	}
	if layout == "flat" {
		code := map[TypedKind]byte{TypedFloat32: vecF32, TypedFloat64: vecF64}[typ.Elem]
		b := &vecBlock{typ: typ, code: code, norms: make([]atomic.Uint64, len(vecs)), at: []uint32{0}}
		var scratch vecScratch
		for i, v := range vecs {
			b.keys = append(b.keys, string(must2(schema.Tuple(key(i)))))
			idx, e, n := typ.vecParts(v)
			for j := range len(idx) / 4 {
				b.idx = append(b.idx, le32(idx[4*j:]))
			}
			b.elems, b.at = append(b.elems, e...), append(b.at, uint32(len(b.idx)))
			_ = n
		}
		for i := range vecs {
			b.norm(i, &scratch)
		}
		var d []time.Duration
		var all [][]VectorCandidate
		for _, q := range qs {
			t0 := time.Now()
			p := must2(NewVectorProbe(typ, metric, q))
			h := vecTop{k: k}
			for i := range b.keys {
				most := math.Inf(1)
				if len(h.c) == k {
					most = h.c[0].Distance
				}
				if x, ok := b.distance(p, i, most, &scratch); ok && x <= most {
					h.add(VectorCandidate{b.keys[i], x})
				}
			}
			slices.SortFunc(h.c, VectorCandidate.cmp)
			d = append(d, time.Since(t0))
			all = append(all, h.c)
		}
		out["found"] = digest(all)
		pct("warm1_ms", d)
		return
	}
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	id := must2(s.TypedCreate(schema, "")).ID
	df248HWM(true)
	out["source_mib"] = df248HWM(false) // the vectors themselves, in memory before the load
	t0, c0 := time.Now(), df248CPU()
	load := func(from int, l [][]byte) *TypedBatchResult {
		b := &TypedBatch{}
		for i, v := range l {
			b.Ops = append(b.Ops, TypedOp{Op: "put", Key: key(from + i), Set: []TypedCell{{2, TypedBytes(v)}}})
		}
		return must2(s.TypedCommit(id, b))
	}
	gen := uint64(1)
	most := min(50000, 128<<20/max(1, len(vecs[0])))
	for i := 0; i < len(vecs); i += most {
		gen = load(i, vecs[i:min(i+most, len(vecs))]).Root.Gen
	}
	out["load_s"], out["load_cpu_s"] = math.Round(time.Since(t0).Seconds()*100)/100, math.Round((df248CPU()-c0)/10)/100
	out["load_peak_mib"] = df248HWM(false)
	disk := df248Disk(dir)
	out["disk_mb"], out["bytes_per_row"] = disk/1e6, math.Round(float64(disk)/float64(len(vecs))*10)/10
	r := rand.New(rand.NewPCG(248, 1))
	var up, app []time.Duration
	grew := df248Disk(dir)
	written := int64(0)
	perm := r.Perm(len(vecs))
	for g := range 10 { // 20 rows of this field, taken from the rows held back
		b := &TypedBatch{}
		for j := range 20 {
			b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(perm[g*20+j]), Set: []TypedCell{{2, TypedBytes(extra[g*20+j])}}})
		}
		t0 := time.Now()
		x := must2(s.TypedCommit(id, b))
		up = append(up, time.Since(t0))
		written += x.NodeBytes + x.ChunkBytes
	}
	pct("update20_ms", up)
	out["update20_kb"] = written / 10 / 1000
	_ = grew
	written = 0
	for g := range 10 {
		t0 := time.Now()
		x := load(len(vecs)+100*g, extra[1000+100*g:1100+100*g])
		app = append(app, time.Since(t0))
		written += x.NodeBytes + x.ChunkBytes
	}
	pct("append100_ms", app)
	out["append100_kb"] = written / 10 / 1000
	s.Close()
	nearest := func(rd *TypedReader, q []byte) []VectorCandidate {
		if layout == "block" {
			l, _, err := rd.Nearest(t.Context(), &VectorSearch{Field: "v", Metric: metric, Queries: [][]byte{q}, K: k})
			mustOK(t, err)
			return l[0]
		}
		return brute(q, func(fn func(string, []byte)) {
			for after := ""; ; {
				st := must2(rd.Scan(TypedScan{Fields: []string{"v"}, After: after}, func(row *TypedRow) error { fn(row.Tuple(), row.Values[0].B); return nil }))
				if after = st.Next; after == "" {
					return
				}
			}
		})
	}
	// Generation with the first rows, as loaded: what flat has too.
	var cold []time.Duration
	for i := range 3 { // a fresh store, nothing of it in the page cache
		df248Drop(dir)
		s := must2(OpenStoreShared(dir))
		rd := must2(s.TypedOpen(id, gen))
		t0 := time.Now()
		nearest(rd, qs[i])
		cold = append(cold, time.Since(t0))
		rd.Close()
		s.Close()
	}
	pct("cold_ms", cold)
	s = must2(OpenStoreShared(dir))
	defer s.Close()
	rd := must2(s.TypedOpen(id, gen))
	defer rd.Close()
	runtime.GC()
	vecs0 := len(vecs)
	vecs, extra = nil, nil
	df248HWM(true)
	n := len(qs)
	if layout == "binary" {
		n = 5
	}
	out["open_mib"] = df248HWM(false)
	nearest(rd, qs[0])
	var warm []time.Duration
	var all [][]VectorCandidate
	c0 = df248CPU()
	for i := range n {
		t0 := time.Now()
		all = append(all, nearest(rd, qs[i]))
		warm = append(warm, time.Since(t0))
	}
	out["warm_cpu_ms"] = math.Round((df248CPU()-c0)/float64(n)*10) / 10
	pct("warm_ms", warm)
	out["query_peak_mib"] = df248HWM(false)
	if n == len(qs) {
		out["found"] = digest(all)
	} else {
		out["found5"] = digest(all)
	}
	if layout == "block" {
		out["found5"] = digest(all[:5])
		old := runtime.GOMAXPROCS(1)
		warm = warm[:0]
		for i := range 30 {
			t0 := time.Now()
			nearest(rd, qs[i])
			warm = append(warm, time.Since(t0))
		}
		runtime.GOMAXPROCS(old)
		pct("warm1_ms", warm)
		t0 := time.Now()
		l, st, err := rd.Nearest(t.Context(), &VectorSearch{Field: "v", Metric: metric, Queries: qs, K: k})
		mustOK(t, err)
		if digest(l) != out["found"] {
			t.Fatal("together the queries find others")
		}
		out["batch100_ms"], out["blocks"] = ms(time.Since(t0)), st.Blocks
		for _, share := range []int{1000, 20} { // one row of so many
			var only []string
			for i := 7; i < vecs0; i += share {
				only = append(only, string(must2(schema.Tuple(key(i)))))
			}
			slices.Sort(only)
			d := warm[:0]
			for i := range 30 {
				t0 := time.Now()
				_, _, err := rd.Nearest(t.Context(), &VectorSearch{Field: "v", Metric: metric, Queries: [][]byte{qs[i]}, K: k, Only: only})
				mustOK(t, err)
				d = append(d, time.Since(t0))
			}
			pct(fmt.Sprintf("one_of_%d_ms", share), d)
		}
	}
	if os.Getenv("DF248_DUMP") != "" { // for code/check.py
		var b bytes.Buffer
		for i, l := range all {
			for _, c := range l {
				k := must2(schema.readTuple([]byte(c.Tuple), nil))
				fmt.Fprintf(&b, "%d %d %x\n", i, k[0].Int(), math.Float64bits(c.Distance))
			}
		}
		mustOK(t, os.WriteFile(os.Getenv("DF248_DUMP"), b.Bytes(), 0o644))
	}
}

func le32(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}
