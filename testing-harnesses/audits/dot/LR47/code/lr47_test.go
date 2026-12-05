package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type lr47Pin struct {
	Repo, Stage, File, SHA, Family string
}
type lr47Spec struct {
	Models      map[string]lr47Pin
	Comparisons []struct {
		A, B, Cohort string
		Fit          bool
	}
}
type lr47Slice struct {
	Role, Name, Dtype, Cohort, SHA256, File string
	N, Rows, Cols                           int
}
type lr47Dual struct {
	role, name, family, cohort string
	d                          ncNumcoreDType
	m, n                       int
	l, r                       []byte
}

func lr47Read(t testing.TB, dir string, spec lr47Spec, a, b, cohort, part string) []lr47Dual {
	t.Helper()
	var db [2]map[string]lr47Slice
	for i, id := range []string{a, b} {
		suffix := ".json"
		if part == "validation" {
			suffix = ".validation.json"
		} else if part == "large" {
			suffix = ".large.json"
		}
		path := filepath.Join(dir, id+suffix)
		data, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		var x struct {
			lr47Pin
			Slices []lr47Slice
		}
		if e = json.Unmarshal(data, &x); e != nil || x.lr47Pin != spec.Models[id] {
			t.Fatal("pin differs", path, e)
		}
		db[i] = map[string]lr47Slice{}
		for _, m := range x.Slices {
			if m.Cohort == part {
				db[i][m.Role] = m
			}
		}
	}
	roles := make([]string, 0, len(db[0]))
	for k := range db[0] {
		roles = append(roles, k)
	}
	slices.Sort(roles)
	var all []lr47Dual
	for _, k := range roles {
		l, r := db[0][k], db[1][k]
		if l.Name != r.Name || l.Dtype != r.Dtype || l.Rows != r.Rows || l.Cols != r.Cols {
			t.Fatal("different pair metadata", a, b, k, l, r)
		}
		d := map[string]ncNumcoreDType{"F16": ncNumcoreDF16, "BF16": ncNumcoreDBF16, "F32": ncNumcoreDF32}[l.Dtype]
		if !d.IsFloat() || l.Rows*l.Cols*d.Width() != l.N || l.N != r.N {
			t.Fatal("wrong matrix extent", a, b, k)
		}
		buf := func(x lr47Slice) []byte {
			q, e := os.ReadFile(filepath.Join(dir, x.File))
			s := sha256.Sum256(q)
			if e != nil || len(q) != x.N || hex.EncodeToString(s[:]) != x.SHA256 {
				t.Fatal("bad pinned tensor slice", x.File, e)
			}
			return q
		}
		all = append(all, lr47Dual{k, l.Name, spec.Models[a].Family, cohort, d, l.Rows, l.Cols, buf(l), buf(r)})
	}
	return all
}
func lr47Layout(p lr47Dual) *ncNumcoreLayout {
	return &ncNumcoreLayout{Size: int64(len(p.r)), T: []ncNumcoreTensor{{DT: p.d, Name: p.name, Len: int64(len(p.r)), Cols: int64(p.n)}}}
}

type lr47Resolver map[ncNumcoreID]ncNumcoreStored

func (r lr47Resolver) Open(_ context.Context, id ncNumcoreID) (ncNumcoreStored, error) {
	if s, ok := r[id]; ok {
		return s, nil
	}
	return ncNumcoreStored{}, errors.New("unknown test base")
}
func (r lr47Resolver) Aux(context.Context, ncNumcoreID) ([]byte, error) {
	return nil, errors.New("no fixture aux")
}

type lr47Record struct {
	bytes, dir, factor, refs, body, randRead, randRaw int64
	records                                           int
	sha                                               [32]byte
}

func lr47Encode(t testing.TB, p lr47Dual, win int64, mode string, param *ncNumcoreParams) lr47Record {
	t.Helper()
	lay := lr47Layout(p)
	id := ncNumcoreID(sha256.Sum256(p.l))
	src := ncNumcoreRawSource{R: bytes.NewReader(p.l), L: lay}
	bases := []ncNumcoreBaseIn{{ID: id, Len: int64(len(p.l)), Src: src}}
	opts := ncNumcoreEncOpts{Window: win, Workers: 1, CompactBases: true, Structured: mode == "native-structured"}
	if mode == "forced" || mode == "direct" {
		opts.lr47Override = func(e *ncNumcore_encoder, ti int, tt *ncNumcoreTensor, pl *ncNumcore_tplan) (*ncNumcore_tplan, error) {
			if mode == "direct" {
				return &ncNumcore_tplan{win: win}, nil
			}
			return &ncNumcore_tplan{ref: &ncNumcoreRef{Slot: 0, TIdx: 0}, src: src, p: param, win: win, depth: 1}, nil
		}
	}
	ctx := context.Background()
	var buf bytes.Buffer
	st, e := ncNumcoreEncode(ctx, &buf, bytes.NewReader(p.r), lay, bases, func(int) []ncNumcoreCand { return []ncNumcoreCand{{Slot: 0}} }, nil, opts)
	if e != nil {
		t.Fatal("native encode", mode, p.role, e)
	}
	o, e := ncNumcoreOpenObject(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if e != nil {
		t.Fatal("open encoded object", e)
	}
	rv := lr47Resolver{id: {Raw: bytes.NewReader(p.l), Lay: lay}}
	var out bytes.Buffer
	if _, e = o.DecodeTo(ctx, &out, rv, ncNumcoreDecOpts{}); e != nil || !bytes.Equal(out.Bytes(), p.r) {
		t.Fatalf("decode %s/%s %v", p.cohort, p.role, e)
	}
	z := lr47Record{bytes: int64(buf.Len()), dir: st.DirBytes, refs: int64(len(o.Bases)), sha: sha256.Sum256(buf.Bytes())}
	if o.T[0].P != nil {
		z.factor = int64(len(o.T[0].P.Marshal()))
	}
	for _, wd := range o.T[0].W {
		z.body += wd.PLen
	}
	for _, off := range []int64{0, int64(len(p.r)) / 3, max(0, int64(len(p.r))-4096)} {
		n := min(int64(len(p.r))-off, 4096)
		got, r, e := o.ReadRange(ctx, off, n, rv, ncNumcoreDecOpts{})
		if e != nil || !bytes.Equal(got, p.r[off:off+n]) {
			t.Fatal("range mismatch", off, n, e)
		}
		// These are actual numeric decoder bytes, not file-system blocks.
		z.randRead += r.PayloadBytes
		z.randRaw += r.RawBaseBytes
		z.records++
	}
	return z
}

func lr47Indices(m, k int, which string, rng *rand.Rand) []int {
	out := make([]int, k)
	switch which {
	case "jitter":
		for i := range k {
			a, b := i*m/k, (i+1)*m/k
			out[i] = a + rng.Intn(max(1, b-a))
		}
	case "bands":
		for i := range k {
			band := i / 12
			center := (2*band + 1) * m / 8
			out[i] = min(m-1, max(0, center-6+i%12))
		}
	default:
		for i := range k {
			out[i] = i * (m - 1) / max(1, k-1)
		}
	}
	return out
}

func lr47Sketch(p lr47Dual, kind string, unit int) (bool, int64, int64, int64) {
	if p.m < 48 || p.n < 48 {
		return false, 0, 0, 0
	}
	rng := rand.New(rand.NewSource(209411))
	rr, cc := lr47Indices(p.m, 48, kind, rng), lr47Indices(p.n, 48, kind, rng)
	w := p.d.Width()
	a, b := make([]byte, 48*48*w), make([]byte, 48*48*w)
	seen := map[int]bool{}
	rows := map[int]bool{}
	idx := 0
	for _, r := range rr {
		for _, c := range cc {
			i := (r*p.n + c) * w
			seen[i/unit] = true
			rows[r] = true
			copy(a[idx:idx+w], p.l[i:i+w])
			copy(b[idx:idx+w], p.r[i:i+w])
			idx += w
		}
	}
	var cost int64
	for page := range seen {
		cost += 2 * int64(min(unit, len(p.r)-page*unit))
	}
	lowOnly := cost
	if p.m*p.n >= 512 {
		for j := range 512 {
			i := j * (p.m*p.n - 1) / 511 * w
			page := i / unit
			if !seen[page] {
				cost += 2 * int64(min(unit, len(p.r)-page*unit))
				seen[page] = true
			}
		}
	}
	return ncNumcore_probeLowRank(p.d, ncNumcoreBase{DT: p.d, Data: a}, b, 48, 48), lowOnly, cost, int64(len(rows))
}

func lr47Generate(t testing.TB, p lr47Dual, mode string) lr47Dual {
	t.Helper()
	w := p.d.Width()
	r := append([]byte(nil), p.l...)
	rnd := rand.New(rand.NewSource(447457))
	for i := 0; i < p.m*p.n; i++ {
		ri, ci := i/p.n, i%p.n
		a := ncNumcoreToF64(p.d, ncNumcoreLE(p.l, w, i))
		if !ncNumcoreFinite(a) {
			continue
		}
		switch mode {
		case "rank1":
			a += float64(ri%19-9) * float64(ci%17-8) * 0.000052
		case "thin-block":
			if ri >= p.m/3 && ri < p.m/3+max(5, p.m/32) && ci < p.n/4 {
				a += float64(ri%7+1) * float64(ci%13-6) * 0.003
			}
		case "scale":
			a *= 1.0625
		case "noise":
			a += 0.008 * rnd.NormFloat64()
		case "identity":
		}
		ncNumcorePutLE(r, w, i, ncNumcoreFromF64(p.d, a))
	}
	p.r = r
	p.cohort = "control-" + mode
	return p
}

func TestLR47ExactPortfolio(t *testing.T) {
	dir := os.Getenv("LR47_CORPUS")
	cfg := os.Getenv("LR47_CONFIG")
	f, e := os.ReadFile(cfg)
	if e != nil || dir == "" {
		t.Fatal("set LR47_CORPUS and LR47_CONFIG", e)
	}
	var spec lr47Spec
	if e = json.Unmarshal(f, &spec); e != nil {
		t.Fatal(e)
	}
	part := os.Getenv("LR47_PART")
	if part == "" {
		part = "holdout"
	}
	var panels []lr47Dual
	for _, x := range spec.Comparisons {
		if (part == "fit" && !x.Fit) || (part == "large" && spec.Models[x.A].Family != "olmo2") {
			continue
		}
		p0 := lr47Read(t, dir, spec, x.A, x.B, x.Cohort, part)
		panels = append(panels, p0...)
		if part == "holdout" && (x.Cohort == "pre-adjacent" || x.Cohort == "rl-adjacent-1") {
			for _, label := range []string{"rank1", "thin-block", "scale", "noise", "identity"} {
				panels = append(panels, lr47Generate(t, p0[0], label))
			}
		}
	}
	for _, p := range panels {
		ctxLow := ncNumcore_probeLowRank(p.d, ncNumcoreBase{DT: p.d, Data: p.l}, p.r, p.m, p.n)
		base := ncNumcoreBase{DT: p.d, Data: p.l}
		ctxAff := ncNumcore_probeScale(p.d, base, p.r, p.m*p.n)
		fmt.Printf("lr47-gate cohort=%s family=%s role=%s rows=%d cols=%d nativeLow=%v nativeAffine=%v\n", p.cohort, p.family, p.role, p.m, p.n, ctxLow, ctxAff)
		for _, kind := range []string{"grid", "jitter", "bands"} {
			for _, unit := range []int{4096, 16384, 65536} {
				flag, lowOnly, cost, rows := lr47Sketch(p, kind, unit)
				if kind == "grid" && flag != ctxLow {
					t.Fatal("grid parity differs")
				}
				fmt.Printf("lr47-probe cohort=%s family=%s role=%s kind=%s unit=%d low=%v lowOnly=%d union=%d rows=%d total=%d\n", p.cohort, p.family, p.role, kind, unit, flag, lowOnly, cost, rows, 2*len(p.r))
			}
		}
		shape := []int64{int64(p.m), int64(p.n)}
		type c struct {
			name string
			p    *ncNumcoreParams
			mode string
		}
		opts := []c{{"stock-no-structure", nil, "native"}, {"stock-structure", nil, "native-structured"}, {"direct", nil, "direct"}, {"identity", nil, "forced"}}
		opts = append(opts, c{"affine", ncNumcoreFitAffineRobust(p.d, shape, ncNumcoreGTensor, 0, 4, base, p.r), "forced"})
		for _, r := range []int{1, 2, 4, 8, 16} {
			opts = append(opts, c{fmt.Sprintf("rank%d", r), ncNumcoreLowRankFit(p.d, shape, r, 4, base, p.r, 2, 1), "forced"})
		}
		if os.Getenv("LR47_COEF2") == "1" {
			opts = append(opts, c{"affine2", ncNumcoreFitAffineRobust(p.d, shape, ncNumcoreGTensor, 0, 2, base, p.r), "forced"})
			for _, r := range []int{1, 2, 4} {
				opts = append(opts, c{fmt.Sprintf("rank%d-p2", r), ncNumcoreLowRankFit(p.d, shape, r, 2, base, p.r, 2, 1), "forced"})
			}
		}
		for _, win := range []int64{8192, 32768} {
			for _, x := range opts {
				y := lr47Encode(t, p, win, x.mode, x.p)
				fmt.Printf("lr47-archive role=%s cohort=%s family=%s part=%s win=%d mode=%s bytes=%d dir=%d body=%d factor=%d refs=%d rangePayload=%d rangeBase=%d rangeCount=%d sha=%x\n", p.role, p.cohort, p.family, part, win, x.name, y.bytes, y.dir, y.body, y.factor, y.refs, y.randRead, y.randRaw, y.records, y.sha)
			}
		}
	}
}
