package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type interval67 struct {
	a, b int
	id   string
}
type piece67 struct {
	Off, Len, Payload, Kind, OwnerBP int
	Owner, SHA                       string
}
type image67 struct {
	Name, SourceSHA, MetaSHA string
	Original                 int
	Parts                    []piece67
}

func sources67(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, form := range strings.Split(os.Getenv("LR67_INPUTS"), ":") {
		if form == "" {
			continue
		}
		q, e := filepath.Glob(form)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, q...)
	}
	if len(out) == 0 {
		t.Skip("set LR67_INPUTS")
	}
	sort.Strings(out)
	return out
}
func owner67(t *testing.T, f *repCLFile, raw []byte) []interval67 {
	t.Helper()
	s := &repCLclrSource{r: bytes.NewReader(raw), size: int64(len(raw)), lo: -1}
	c, e := repCLnewCtxAt(f, s, 3)
	if e != nil {
		t.Fatal(e)
	}
	c.Marks = repCLderiveMarksAt(c)
	if e = c.BuildOwners(); e != nil {
		t.Fatal(e)
	}
	if e = repCLcomputeIdentities(c); e != nil {
		t.Fatal(e)
	}
	bs, e := repCLcompactFindBodiesAt(f, s, true)
	if e != nil {
		t.Fatal(e)
	}
	repCLvalidateBodiesAt(f, s, c.HV, bs)
	ids := c.IDs[repCLTTypeDef]
	count := map[repIXIdentity]int{}
	for _, a := range ids {
		count[a]++
	}
	sid := make([]string, len(ids)+1)
	for i, a := range ids {
		if a != ([32]byte{}) && count[a] == 1 {
			sid[i+1] = fmt.Sprintf("%x", a)
		}
	}
	typeOf := func(a []uint32, i uint32) uint32 {
		if i == 0 || int(i) > len(a) {
			return 0
		}
		return a[i-1]
	}
	m := repCLposMap{f.Excised}
	var q []interval67
	add := func(off, end int64, owner uint32) {
		if owner == 0 || int(owner) >= len(sid) || sid[owner] == "" {
			return
		}
		a, b := m.payload(off), m.payload(end)
		if a < b {
			q = append(q, interval67{a, b, sid[owner]})
		}
	}
	for _, tab := range []int{repCLTTypeDef, repCLTField, repCLTMethodDef, repCLTParam} {
		for i := uint32(1); i <= f.Rows(tab); i++ {
			owner := i
			switch tab {
			case repCLTField:
				owner = typeOf(c.fieldOwner, i)
			case repCLTMethodDef:
				owner = typeOf(c.methodOwner, i)
			case repCLTParam:
				owner = typeOf(c.methodOwner, typeOf(c.paramOwner, i))
			}
			o := f.RowOff(tab, i)
			add(o, o+int64(f.Tables[tab].RowSize), owner)
		}
	}
	// Exact overlapping aliases with different semantic owners are deliberately
	// unlabelled. Do not count the same physical method body twice.
	seen := map[[2]int64]uint32{}
	for _, b := range bs {
		if b.Opaque || b.Body.End <= b.Body.Off {
			continue
		}
		k := [2]int64{b.Body.Off, b.Body.End}
		v := typeOf(c.methodOwner, b.Row)
		if old, ok := seen[k]; ok && old != v {
			v = 0
		}
		seen[k] = v
	}
	for k, v := range seen {
		add(k[0], k[1], v)
	}
	sort.Slice(q, func(i, j int) bool { return q[i].a < q[j].a || q[i].a == q[j].a && q[i].b < q[j].b })
	// Ownership attribution is optional; overlapping tagged intervals have no
	// unique semantic owner, so exclude both rather than double-charge them.
	skip := make([]bool, len(q))
	maxEnd, maxIdx := -1, -1
	for i, v := range q {
		if v.a < maxEnd {
			skip[i] = true
			skip[maxIdx] = true
		}
		if v.b > maxEnd {
			maxEnd, maxIdx = v.b, i
		}
	}
	var out []interval67
	for i, v := range q {
		if !skip[i] {
			out = append(out, v)
		}
	}
	return out
}
func TestLR67Capture(t *testing.T) {
	dir := os.Getenv("LR67_OUTPUT")
	if dir == "" {
		t.Skip("set LR67_OUTPUT")
	}
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal("expected fresh result directory", e)
	}
	seen := map[string]bool{}
	for _, file := range sources67(t) {
		name := filepath.Base(file)
		if name == "raw" {
			name = filepath.Base(filepath.Dir(file))
		}
		if seen[name] {
			t.Fatal("duplicate asset basename", name)
		}
		seen[name] = true
		d, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		r := bytes.NewReader(d)
		f, e := repCLParse(r, int64(len(d)), repCLLimits{})
		if e != nil {
			t.Fatal(e)
		}
		var parts [][]byte
		rep, e := repCLEncodeAt(f, r, repCLStreamConfig{Auto: 12, TempDir: t.TempDir(),
			Cut:  func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) },
			Emit: func(c []byte) error { parts = append(parts, bytes.Clone(c)); return nil },
		})
		if e != nil {
			t.Fatal(name, e)
		}
		x, e := repCLDecode(rep.Meta, parts)
		if e != nil || !bytes.Equal(x, d) {
			t.Fatal(name, "independent native inverse differs", e)
		}
		ivs := owner67(t, f, d)
		meta := image67{Name: name, SourceSHA: fmt.Sprintf("%x", sha256.Sum256(d)), MetaSHA: fmt.Sprintf("%x", sha256.Sum256(rep.Meta)), Original: len(d)}
		var bundle []byte
		start, locus, sec := 0, 0, 0
		n50, n80 := 0, 0
		for j, end := range rep.Cuts {
			payload, _, e := repIXSplitComp(parts[j], repCLNumStreams)
			if e != nil || len(payload) != end-start {
				t.Fatal(name, j, start, end, e)
			}
			weights := map[string]int{}
			for locus < len(ivs) && ivs[locus].b <= start {
				locus++
			}
			for s := locus; s < len(ivs) && ivs[s].a < end; s++ {
				v := ivs[s]
				weights[v.id] += max(0, min(end, v.b)-max(start, v.a))
			}
			label, mass := "", 0
			for k, v := range weights {
				if v > mass || v == mass && k < label {
					label, mass = k, v
				}
			}
			for sec < len(rep.Secs) && rep.Secs[sec].End <= start {
				sec++
			}
			typ, typed := 0, 0
			for i := sec; i < len(rep.Secs) && rep.Secs[i].Off < end; i++ {
				v := rep.Secs[i]
				n := max(0, min(end, v.End)-max(start, v.Off))
				if n > typed {
					typ, typed = int(v.Type), n
				}
			}
			bp := 0
			if end > start {
				bp = mass * 10000 / (end - start)
			}
			if bp >= 5000 {
				n50++
			}
			if bp >= 8000 {
				n80++
			}
			meta.Parts = append(meta.Parts, piece67{len(bundle), len(parts[j]), end - start, typ, bp, label, fmt.Sprintf("%x", sha256.Sum256(parts[j]))})
			bundle = append(bundle, parts[j]...)
			start = end
		}
		if len(meta.Parts) != len(parts) {
			t.Fatal(name, "cut count")
		}
		path := filepath.Join(dir, name)
		if e = os.Mkdir(path, 0700); e != nil {
			t.Fatal(e)
		}
		b, e := json.MarshalIndent(meta, "", " ")
		if e != nil {
			t.Fatal(e)
		}
		for k, v := range map[string][]byte{"index.json": b, "components": bundle, "meta": rep.Meta} {
			if e = os.WriteFile(filepath.Join(path, k), v, 0600); e != nil {
				t.Fatal(e)
			}
		}
		t.Logf("capture67\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%s", name, len(d), len(parts), len(rep.Meta), len(bundle), n50, n80, meta.SourceSHA)
	}
}

func TestLR67Restored(t *testing.T) {
	dir := os.Getenv("LR67_RESTORED")
	if dir == "" {
		t.Skip("set LR67_RESTORED")
	}
	for _, file := range sources67(t) {
		name := filepath.Base(file)
		if name == "raw" {
			name = filepath.Base(filepath.Dir(file))
		}
		raw, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		path := filepath.Join(dir, name)
		index, e := os.ReadFile(filepath.Join(path, "index.json"))
		if e != nil {
			t.Fatal(e)
		}
		var img image67
		if e = json.Unmarshal(index, &img); e != nil {
			t.Fatal(e)
		}
		meta, e := os.ReadFile(filepath.Join(path, "meta"))
		if e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(filepath.Join(path, "components"))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(meta)) != img.MetaSHA {
			t.Fatal(name, "metadata proof")
		}
		get := func(i int) ([]byte, error) {
			p := img.Parts[i]
			v := b[p.Off : p.Off+p.Len]
			if fmt.Sprintf("%x", sha256.Sum256(v)) != p.SHA {
				return nil, fmt.Errorf("component %d receipt mismatch", i)
			}
			return v, nil
		}
		out, e := repCLDecodeFrom(meta, len(img.Parts), get)
		if e != nil || !bytes.Equal(out, raw) {
			t.Fatal(name, "reconstructed package did not decode", e)
		}
		t.Logf("restored67\t%s\t%d\t%d\t%s", name, len(img.Parts), len(out), img.SourceSHA)
	}
}
