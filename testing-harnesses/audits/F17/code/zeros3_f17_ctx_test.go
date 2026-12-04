//go:build f17ctx && f15bench

package main

// F17 track A: joint context assignment for cold records (dictionary facility location). Not a regression test.
//
// Today a cold pack (64 MiB of chunk data, loose chunks in SHA-256 order) gets one 32 KiB LZRC dictionary sampled
// from its own records, and every record names that one dictionary. The block header of a record already names
// its dictionary by digest and the reader resolves any dictionary record of the same pack (dictFor), so the
// choice "which records share which context" is a free variable of the layout. This harness treats it as an
// uncapacitated facility-location problem:
//
//	clients     the pack's records (distinct CDC chunks, as f15Records cuts them)
//	facilities  candidate dictionaries (none, the engine's sampled one, one COVER dictionary over the pack, COVER
//	            dictionaries of extension groups, of sketch clusters and of codec-space (Lloyd) clusters)
//	open cost   both stored copies of the dictionary's LZRC stream plus their record framing (the engine stores
//	            stream and "ZSND"+stream, each a pack record)
//	assign cost exact stored bytes of the record coded by the engine's LZRC coder in 64 KiB restartable blocks
//	            primed by that dictionary (block table included; raw fallback as the engine's rule)
//
// Modes (F17_MODE):
//
//	matrix  F17_FAMILY=<name>[=a+b+...] writes F17_DIR/<family>/{instance.json,costs.bin,dicts/*} (every
//	        record x every candidate; no decode, the realized evaluation decodes)
//	eval    reads F17_DIR/<family>/assign-<tag>.json ({"assign":[facility index per record]}) and recodes every
//	        record with its assigned dictionary, decodes every block with the engine decoder and checks the bytes,
//	        then recomputes the objective independently of the solver (F17_OUT receives one JSON row)
//
// F17_CORPUS=<fetch_f17 output> F17_MANIFEST=manifest-dev.tsv
//   go test -tags 'f17ctx f15bench' -run TestF17Ctx -count=1 -timeout 0 .

import (
	"bufio"
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const f17RecFraming = 96 // pack record framing per record (F15 headroom: 96 B/record in real stores)

type f17Rec struct {
	data []byte
	sum  [32]byte
	fam  string
	ext  string
}

func f17Ext(name string) string {
	base := filepath.Base(name)
	if at := strings.LastIndex(base, "@"); at > 0 {
		base = base[:at]
	}
	switch {
	case strings.HasSuffix(base, ".d.ts"):
		return ".d.ts"
	case strings.HasSuffix(base, ".min.js"):
		return ".min.js"
	case strings.HasSuffix(base, ".js.map"), strings.HasSuffix(base, ".mjs.map"), strings.HasSuffix(base, ".cjs.map"):
		return ".map"
	}
	if i := strings.LastIndex(base, "."); i >= 0 && len(base)-i <= 8 {
		e := strings.ToLower(base[i:])
		if strings.HasPrefix(e, ".so") {
			return ".so"
		}
		return e
	}
	return "(none)"
}

// f17Load reads the families of spec ("name" or "name=a+b+c") from the manifest and returns the pack's records:
// the distinct CDC chunks of every object, first copy kept, in SHA-256 order (the order tier rebalance packs
// loose chunks in).
func f17Load(t *testing.T, corpus, manifest, spec string) (string, []f17Rec, int, int64) {
	name, list, ok := strings.Cut(spec, "=")
	fams := []string{name}
	if ok {
		fams = strings.Split(list, "+")
	}
	want := map[string]bool{}
	for _, f := range fams {
		want[f] = true
	}
	f, err := os.Open(filepath.Join(corpus, manifest))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Scan()
	var rows [][]string
	for sc.Scan() {
		if r := strings.Split(sc.Text(), "\t"); want[r[0]] {
			rows = append(rows, r)
		}
	}
	// size guard (HOLDOUT.md): F17_EVERY_K=k keeps every k-th file in (family, name) order
	if k, _ := strconv.Atoi(os.Getenv("F17_EVERY_K")); k > 1 {
		slices.SortFunc(rows, func(a, b []string) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[3], b[3])) })
		var kept [][]string
		for i, r := range rows {
			if i%k == 0 {
				kept = append(kept, r)
			}
		}
		rows = kept
	}
	seen := map[[32]byte]bool{}
	var recs []f17Rec
	objs := 0
	var logical int64
	for _, r := range rows {
		d, err := os.ReadFile(filepath.Join(corpus, r[0], r[3]))
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(d)) != r[5] {
			t.Fatalf("%s/%s: sha mismatch", r[0], r[3])
		}
		objs++
		logical += int64(len(d))
		ext := f17Ext(r[3])
		for len(d) > 0 {
			n := findCDCBoundary(d, true)
			if h := sha256.Sum256(d[:n]); !seen[h] {
				seen[h] = true
				recs = append(recs, f17Rec{data: d[:n], sum: h, fam: r[0], ext: ext})
			}
			d = d[n:]
		}
	}
	slices.SortFunc(recs, func(a, b f17Rec) int { return bytes.Compare(a.sum[:], b.sum[:]) })
	return name, recs, objs, logical
}

func f17Datas(recs []f17Rec, idx []int) [][]byte {
	out := make([][]byte, len(idx))
	for i, j := range idx {
		out[i] = recs[j].data
	}
	return out
}

// f17Cover is F15's candidate dictionary (patch v3 training sample, COVER k=1024 d=8) over the given records.
func f17Cover(recs [][]byte, B int) []byte {
	if len(recs) == 0 {
		return nil
	}
	return coverDict(f15CoverPick(recs, 256, 64<<10, 4<<20), B, 1024, 8)
}

// f17Sketch is a 512-bin L2-normalised count vector of hashed 4-grams over at most 16 KiB from the record's middle.
func f17Sketch(d []byte) []float32 {
	const bins = 512
	if len(d) > 16<<10 {
		o := (len(d) - 16<<10) / 2
		d = d[o : o+16<<10]
	}
	v := make([]float32, bins)
	for i := 0; i+4 <= len(d); i++ {
		h := binary.LittleEndian.Uint32(d[i:]) * 0x9E3779B1
		v[h>>23]++
	}
	var n float64
	for _, x := range v {
		n += float64(x) * float64(x)
	}
	if n > 0 {
		s := float32(1 / math.Sqrt(n))
		for i := range v {
			v[i] *= s
		}
	}
	return v
}

// f17KMeans is spherical k-means (k-means++ seeding, fixed seed) over sketches; returns a label per record.
func f17KMeans(sk [][]float32, k int, seed int64) []int {
	n := len(sk)
	lab := make([]int, n)
	if n == 0 || k <= 1 {
		return lab
	}
	rng := rand.New(rand.NewSource(seed))
	dim := len(sk[0])
	dot := func(a, b []float32) float32 {
		var s float32
		for i := range a {
			s += a[i] * b[i]
		}
		return s
	}
	cent := [][]float32{slices.Clone(sk[rng.Intn(n)])}
	dist := make([]float64, n)
	for len(cent) < k {
		var tot float64
		for i := range sk {
			best := math.Inf(1)
			for _, c := range cent {
				best = min(best, float64(1-dot(sk[i], c)))
			}
			dist[i] = best * best
			tot += dist[i]
		}
		if tot == 0 {
			break
		}
		x := rng.Float64() * tot
		pick := n - 1
		for i := range dist {
			if x -= dist[i]; x <= 0 {
				pick = i
				break
			}
		}
		cent = append(cent, slices.Clone(sk[pick]))
	}
	for it := 0; it < 20; it++ {
		changed := 0
		for i := range sk {
			best, bj := float32(-2), 0
			for j, c := range cent {
				if d := dot(sk[i], c); d > best {
					best, bj = d, j
				}
			}
			if lab[i] != bj || it == 0 {
				changed++
			}
			lab[i] = bj
		}
		for j := range cent {
			nv := make([]float32, dim)
			cnt := 0
			for i := range sk {
				if lab[i] == j {
					cnt++
					for d := range nv {
						nv[d] += sk[i][d]
					}
				}
			}
			if cnt == 0 {
				continue
			}
			var nn float64
			for _, x := range nv {
				nn += float64(x) * float64(x)
			}
			s := float32(1 / math.Sqrt(nn))
			for d := range nv {
				nv[d] *= s
			}
			cent[j] = nv
		}
		if changed == 0 {
			break
		}
	}
	return lab
}

// f17RecCost codes one record in 64 KiB restartable blocks primed by p (the engine's cold geometry) and
// returns its stored bytes (table + payload, or raw when coding saves less than 1/16, as f15Code charges),
// optionally decoding and checking every block.
func f17RecCost(e *lzrcEncoder, win []byte, r []byte, p *f15Prime, verify bool) (int64, error) {
	const bs = 1 << 16
	n := (len(r) + bs - 1) / bs
	tbl := int64(packBlockHeader + n*packBlockEntry)
	var pay int64
	for b := range n {
		blk := r[b*bs : min(len(r), (b+1)*bs)]
		var out []byte
		ok := false
		if lzrcWorthTrying(blk) {
			out, ok = e.encodeBlock(nil, blk, len(blk)-1)
		}
		if !ok {
			pay += int64(len(blk))
			continue
		}
		pay += int64(len(out))
		if verify {
			m := new(lzrcModel)
			if p.model != nil {
				*m = *p.model
			} else {
				m.reset()
			}
			w := win[:len(p.data)+len(blk)]
			copy(w, p.data)
			if err := lzrcDecode(w, len(p.data), out, m); err != nil || !bytes.Equal(w[len(p.data):], blk) {
				return 0, fmt.Errorf("block %d does not decode exactly", b)
			}
		}
	}
	if rec := tbl + pay; rec <= int64(len(r)-max(1, len(r)/16)) {
		return rec, nil
	}
	return int64(len(r)), nil
}

// f17Costs codes every record listed in idx under prime p in parallel.
func f17Costs(recs []f17Rec, idx []int, p *f15Prime, verify bool) ([]int64, error) {
	out := make([]int64, len(idx))
	var next atomic.Int64
	var wg sync.WaitGroup
	var firstErr atomic.Value
	for w := 0; w < runtime.GOMAXPROCS(0); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e := newLZRCEncoder()
			if p.model != nil {
				e.setDict(p.data, p.model)
			} else {
				e.setDict(nil, nil)
			}
			win := make([]byte, len(p.data)+1<<16)
			for {
				i := int(next.Add(1) - 1)
				if i >= len(idx) {
					return
				}
				c, err := f17RecCost(e, win, recs[idx[i]].data, p, verify)
				if err != nil {
					firstErr.Store(fmt.Errorf("record %d: %w", idx[i], err))
					return
				}
				out[i] = c
			}
		}()
	}
	wg.Wait()
	if e, ok := firstErr.Load().(error); ok {
		return nil, e
	}
	return out, nil
}

func f17DictOpen(p *f15Prime) int64 {
	if len(p.stream) == 0 {
		return 0
	}
	return 2*int64(len(p.stream)) + int64(len(nativeDictCopyMagic)) + 2*f17RecFraming
}

type f17Fac struct {
	Name  string `json:"name"`
	Bytes int    `json:"dict_bytes"`
	Open  int64  `json:"open"`
	SHA   string `json:"dict_sha256"`
	prime *f15Prime
}

type f17Inst struct {
	Family     string    `json:"family"`
	Objects    int       `json:"objects"`
	Logical    int64     `json:"logical"`
	Records    int       `json:"records"`
	RecLogical int64     `json:"record_logical"`
	RecFraming int       `json:"record_framing"`
	Exts       []string  `json:"exts"`
	Fams       []string  `json:"fams"`
	RecExt     []int     `json:"rec_ext"`
	RecFam     []int     `json:"rec_fam"`
	RecSize    []int     `json:"rec_size"`
	Facs       []f17Fac  `json:"facilities"`
	CostFile   string    `json:"cost_file"`
	BuildSec   float64   `json:"build_seconds"`
	Notes      []string  `json:"notes"`
	Stats      [][]int64 `json:"lloyd_trace,omitempty"`
	Train      []int     `json:"train,omitempty"`
	TrainSec   float64   `json:"train_seconds,omitempty"`
}

func f17Emit(t *testing.T, row map[string]any) {
	b, _ := json.Marshal(row)
	t.Logf("%s", b)
	if out := os.Getenv("F17_OUT"); out != "" {
		f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			f.Write(append(b, '\n'))
			f.Close()
		}
	}
}

func TestF17Ctx(t *testing.T) {
	corpus := os.Getenv("F17_CORPUS")
	if corpus == "" {
		t.Skip("set F17_CORPUS")
	}
	manifest := cmp.Or(os.Getenv("F17_MANIFEST"), "manifest-dev.tsv")
	dir := os.Getenv("F17_DIR")
	fam, recs, objs, logical := f17Load(t, corpus, manifest, os.Getenv("F17_FAMILY"))
	fdir := filepath.Join(dir, fam)
	if err := os.MkdirAll(filepath.Join(fdir, "dicts"), 0o755); err != nil {
		t.Fatal(err)
	}
	all := make([]int, len(recs))
	for i := range all {
		all[i] = i
	}
	switch os.Getenv("F17_MODE") {
	case "count":
		var b int64
		for _, r := range recs {
			b += int64(len(r.data))
		}
		t.Logf("F17COUNT %s objects=%d logical=%d records=%d record_bytes=%d", fam, objs, logical, len(recs), b)
		return
	case "matrix":
		f17Matrix(t, fam, fdir, recs, all, objs, logical)
	case "eval":
		f17Eval(t, fam, fdir, recs, all)
	case "sketch":
		// I002: assignment with no trial encodes: each record to its sketch cluster's round-0 COVER dictionary
		// (the clusters and dictionaries mode matrix built, recomputed deterministically: same sketch, same seed)
		var inst f17Inst
		b, err := os.ReadFile(filepath.Join(fdir, "instance.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, &inst); err != nil {
			t.Fatal(err)
		}
		idx := map[string]int{}
		for j, f := range inst.Facs {
			idx[f.Name] = j
		}
		sk := make([][]float32, len(recs))
		for i, r := range recs {
			sk[i] = f17Sketch(r.data)
		}
		bySHA := map[string]int{}
		for j, f := range inst.Facs {
			if _, dup := bySHA[f.SHA]; !dup {
				bySHA[f.SHA] = j
			}
		}
		B := 32 << 10
		if v, err := strconv.Atoi(os.Getenv("F17_DICT_BYTES")); err == nil && v > 0 {
			B = v
		}
		for _, k := range []int{2, 4, 8, 16} {
			lab := f17KMeans(sk, k, int64(17*k))
			fac := map[int]int{}
			for c := 0; c < k; c++ {
				if j, ok := idx[fmt.Sprintf("km%d.r0.c%d", k, c)]; ok {
					fac[c] = j
					continue
				}
				// matrix dropped it: the same dictionary as an earlier facility, or one that does not shrink
				var members []int
				for i := range lab {
					if lab[i] == c {
						members = append(members, i)
					}
				}
				if len(members) == 0 {
					continue
				}
				h := fmt.Sprintf("%x", sha256.Sum256(f17Cover(f17Datas(recs, members), B)))
				if j, ok := bySHA[h]; ok {
					fac[c] = j
				} else {
					fac[c] = idx["none"]
				}
			}
			a := make([]int, len(recs))
			for i := range recs {
				a[i] = fac[lab[i]]
			}
			out, _ := json.Marshal(map[string]any{"assign": a})
			if err := os.WriteFile(filepath.Join(fdir, fmt.Sprintf("assign-sk%d.json", k)), out, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	case "plan":
		// the engine research writer's input (ZEROS3_F17_COLDPLAN): record SHA-256 -> assigned dictionary SHA-256
		var inst f17Inst
		b, err := os.ReadFile(filepath.Join(fdir, "instance.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, &inst); err != nil {
			t.Fatal(err)
		}
		for _, tag := range strings.Split(os.Getenv("F17_TAGS"), ",") {
			var a struct {
				Assign []int `json:"assign"`
			}
			b, err := os.ReadFile(filepath.Join(fdir, "assign-"+tag+".json"))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(b, &a); err != nil || len(a.Assign) != len(recs) {
				t.Fatalf("%s: bad assignment", tag)
			}
			var out strings.Builder
			for i, r := range recs {
				f := inst.Facs[a.Assign[i]]
				d := "-"
				if f.Name != "none" {
					d = f.SHA
				}
				fmt.Fprintf(&out, "%x\t%s\n", r.sum, d)
			}
			if err := os.WriteFile(filepath.Join(fdir, "plan-"+tag+".tsv"), []byte(out.String()), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	default:
		t.Fatal("F17_MODE matrix|eval|plan|count")
	}
}

func f17Matrix(t *testing.T, fam, fdir string, recs []f17Rec, all []int, objs int, logical int64) {
	t0 := time.Now()
	inst := f17Inst{Family: fam, Objects: objs, Logical: logical, Records: len(recs), RecFraming: f17RecFraming}
	extIdx, famIdx := map[string]int{}, map[string]int{}
	for _, r := range recs {
		if _, ok := extIdx[r.ext]; !ok {
			extIdx[r.ext] = len(inst.Exts)
			inst.Exts = append(inst.Exts, r.ext)
		}
		if _, ok := famIdx[r.fam]; !ok {
			famIdx[r.fam] = len(inst.Fams)
			inst.Fams = append(inst.Fams, r.fam)
		}
		inst.RecExt = append(inst.RecExt, extIdx[r.ext])
		inst.RecFam = append(inst.RecFam, famIdx[r.fam])
		inst.RecSize = append(inst.RecSize, len(r.data))
		inst.RecLogical += int64(len(r.data))
	}
	var facs []f17Fac
	seenDict := map[[32]byte]bool{}
	add := func(name string, data []byte) {
		h := sha256.Sum256(data)
		if len(data) > 0 && seenDict[h] {
			return
		}
		seenDict[h] = true
		p := f15MakePrime(t, data)
		if len(data) > 0 && p.model == nil {
			return // does not shrink: the engine would not store it
		}
		facs = append(facs, f17Fac{Name: name, Bytes: len(p.data), Open: f17DictOpen(p), SHA: fmt.Sprintf("%x", h), prime: p})
	}
	// F17_TRAIN_FRAC (post-holdout exploratory, F17-I002): train every candidate from a seeded record sample only
	// (engine sampler, COVER, extension groups, sketch clusters and the codec-space rounds); the matrix still prices
	// every record so the sample-only rule can be scored exactly. The sample is written to instance.json.
	train := all
	if v, err := strconv.ParseFloat(os.Getenv("F17_TRAIN_FRAC"), 64); err == nil && v > 0 && v < 1 {
		rng := rand.New(rand.NewSource(1717 + int64(len(recs))))
		perm := rng.Perm(len(recs))
		train = append([]int(nil), perm[:max(8, int(math.Round(v*float64(len(recs)))))]...)
		slices.Sort(train)
		inst.Train = train
		inst.Notes = append(inst.Notes, fmt.Sprintf("candidates trained on %d of %d records (F17_TRAIN_FRAC=%g)", len(train), len(recs), v))
	}
	add("none", nil)
	add("engine", f15PackDict(f17Datas(recs, train)))
	B := 32 << 10
	if v, err := strconv.Atoi(os.Getenv("F17_DICT_BYTES")); err == nil && v > 0 {
		B = v
	}
	add("cover", f17Cover(f17Datas(recs, train), B))
	// Extension groups (records of extensions holding >= 1% of the pack's bytes; the rest form one group).
	var byExt [][]int
	var extName []string
	{
		groups := map[int][]int{}
		bytesOf := map[int]int64{}
		for _, i := range train {
			e := inst.RecExt[i]
			groups[e] = append(groups[e], i)
			bytesOf[e] += int64(len(recs[i].data))
		}
		var trainBytes int64
		for _, b := range bytesOf {
			trainBytes += b
		}
		var rest []int
		for e := range inst.Exts {
			if len(groups[e]) > 0 && float64(bytesOf[e]) >= 0.01*float64(trainBytes) {
				byExt = append(byExt, groups[e])
				extName = append(extName, inst.Exts[e])
			} else {
				rest = append(rest, groups[e]...)
			}
		}
		slices.Sort(rest)
		if len(rest) > 0 {
			byExt = append(byExt, rest)
			extName = append(extName, "(rest)")
		}
	}
	for g, idx := range byExt {
		add("ext:"+extName[g], f17Cover(f17Datas(recs, idx), B))
	}
	// Sketch clusters, then codec-space (Lloyd) refinement: train a COVER dictionary per cluster, reassign each
	// record to the dictionary that codes its first 64 KiB smallest, retrain; two rounds.
	sk := make([][]float32, len(train))
	for ti, i := range train {
		sk[ti] = f17Sketch(recs[i].data)
	}
	ks := []int{2, 4, 8, 16}
	if v := os.Getenv("F17_KS"); v != "" {
		ks = nil
		for _, s := range strings.Split(v, ",") {
			k, _ := strconv.Atoi(s)
			ks = append(ks, k)
		}
	}
	heads := make([]f17Rec, len(recs))
	for i, r := range recs {
		heads[i] = r
		heads[i].data = r.data[:min(len(r.data), 1<<16)]
	}
	for _, k := range ks {
		lab := f17KMeans(sk, k, int64(17*k))
		for round := 0; round <= 2; round++ {
			var primes []*f15Prime
			var members [][]int
			for j := 0; j < k; j++ {
				var idx []int
				for ti := range lab {
					if lab[ti] == j {
						idx = append(idx, train[ti])
					}
				}
				if len(idx) == 0 {
					continue
				}
				d := f17Cover(f17Datas(recs, idx), B)
				add(fmt.Sprintf("km%d.r%d.c%d", k, round, j), d)
				primes = append(primes, f15MakePrime(t, d))
				members = append(members, idx)
			}
			if round == 2 {
				break
			}
			// reassign by exact coded size of each record's first 64 KiB
			best := make([]int64, len(train))
			for i := range best {
				best[i] = math.MaxInt64
			}
			for j, p := range primes {
				c, err := f17Costs(heads, train, p, false)
				if err != nil {
					t.Fatal(err)
				}
				for i := range c {
					if c[i] < best[i] {
						best[i], lab[i] = c[i], j
					}
				}
			}
			var tot int64
			for _, b := range best {
				tot += b
			}
			inst.Stats = append(inst.Stats, []int64{int64(k), int64(round), tot})
			_ = members
		}
	}
	inst.TrainSec = time.Since(t0).Seconds()
	// Cost matrix: every record x every facility, exact stored bytes (no decode here; eval decodes).
	cf, err := os.Create(filepath.Join(fdir, "costs.bin"))
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriter(cf)
	for j := range facs {
		c, err := f17Costs(recs, all, facs[j].prime, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range c {
			binary.Write(w, binary.LittleEndian, int32(x))
		}
		if err := os.WriteFile(filepath.Join(fdir, "dicts", facs[j].SHA), facs[j].prime.data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w.Flush()
	cf.Close()
	inst.Facs = facs
	inst.CostFile = "costs.bin (int32 little endian, facility-major: cost[j*records+i])"
	inst.BuildSec = time.Since(t0).Seconds()
	inst.Notes = append(inst.Notes, fmt.Sprintf("dictionary bytes %d, COVER k=1024 d=8, patch-v3 sample (256 records, 64 KiB each, 4 MiB)", B))
	js, _ := json.MarshalIndent(inst, "", " ")
	if err := os.WriteFile(filepath.Join(fdir, "instance.json"), js, 0o644); err != nil {
		t.Fatal(err)
	}
	f17Emit(t, map[string]any{"family": fam, "mode": "matrix", "records": len(recs), "facilities": len(facs), "build_s": inst.BuildSec, "gomaxprocs": runtime.GOMAXPROCS(0)})
}

func f17Eval(t *testing.T, fam, fdir string, recs []f17Rec, all []int) {
	var inst f17Inst
	js, err := os.ReadFile(filepath.Join(fdir, "instance.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(js, &inst); err != nil {
		t.Fatal(err)
	}
	if inst.Records != len(recs) {
		t.Fatalf("instance has %d records, corpus %d", inst.Records, len(recs))
	}
	for _, tag := range strings.Split(os.Getenv("F17_TAGS"), ",") {
		var as struct {
			Assign []int `json:"assign"`
		}
		b, err := os.ReadFile(filepath.Join(fdir, "assign-"+tag+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, &as); err != nil || len(as.Assign) != len(recs) {
			t.Fatalf("%s: bad assignment (%v)", tag, err)
		}
		t0 := time.Now()
		groups := map[int][]int{}
		for i, j := range as.Assign {
			if j < 0 || j >= len(inst.Facs) {
				t.Fatalf("%s: record %d names facility %d", tag, i, j)
			}
			groups[j] = append(groups[j], i)
		}
		var recBytes, openBytes, dictLogical int64
		opened := 0
		for _, j := range slices.Sorted(func(yield func(int) bool) {
			for j := range groups {
				if !yield(j) {
					return
				}
			}
		}) {
			data, err := os.ReadFile(filepath.Join(fdir, "dicts", inst.Facs[j].SHA))
			if err != nil {
				t.Fatal(err)
			}
			if fmt.Sprintf("%x", sha256.Sum256(data)) != inst.Facs[j].SHA {
				t.Fatalf("dictionary %s digest", inst.Facs[j].Name)
			}
			p := f15MakePrime(t, data)
			c, err := f17Costs(recs, groups[j], p, true)
			if err != nil {
				t.Fatalf("%s: %v", tag, err)
			}
			for _, x := range c {
				recBytes += x
			}
			if o := f17DictOpen(p); o > 0 {
				opened++
				openBytes += o
				dictLogical += int64(len(p.data))
			}
		}
		total := recBytes + openBytes + int64(len(recs))*f17RecFraming
		f17Emit(t, map[string]any{"family": fam, "mode": "eval", "tag": tag, "records": len(recs), "record_logical": inst.RecLogical,
			"dicts": opened, "dict_logical": dictLogical, "dict_stored": openBytes, "record_stored": recBytes,
			"framing": int64(len(recs)) * f17RecFraming, "total": total, "verified": "every block decoded and compared",
			"eval_s": time.Since(t0).Seconds()})
	}
}
