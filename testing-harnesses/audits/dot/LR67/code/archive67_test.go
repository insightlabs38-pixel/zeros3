package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

type cap67 struct {
	img        image67
	data, meta []byte
}
type at67 struct {
	sha    [32]byte
	off, n int
	whole  bool
}
type blob67 struct {
	key  [32]byte
	data []byte
}
type epoch67 struct {
	obj    cap67
	refs   []at67
	recipe []byte
}
type archive67 struct {
	bins   []blob67
	prev   map[[32]byte]at67
	epochs []epoch67
}
type member67 struct {
	part piece67
	key  [32]byte
	b    []byte
}

var sem67 = regexp.MustCompile(`^(.*)-(\d+)\.(\d+)\.(\d+)\.dll$`)

func capPath67(t *testing.T, root string) []cap67 {
	t.Helper()
	paths, e := filepath.Glob(filepath.Join(root, "*", "index.json"))
	if e != nil || len(paths) == 0 {
		t.Fatal(root, e)
	}
	var out []cap67
	for _, p := range paths {
		raw, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		var it image67
		if e = json.Unmarshal(raw, &it); e != nil {
			t.Fatal(e)
		}
		d, e := os.ReadFile(filepath.Join(filepath.Dir(p), "components"))
		if e != nil {
			t.Fatal(e)
		}
		m, e := os.ReadFile(filepath.Join(filepath.Dir(p), "meta"))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(m)) != it.MetaSHA {
			t.Fatal(it.Name, "meta receipt")
		}
		at := 0
		for _, z := range it.Parts {
			if z.Off != at || z.Len < 1 || z.Len > len(d)-at || fmt.Sprintf("%x", sha256.Sum256(d[at:at+z.Len])) != z.SHA {
				t.Fatal(it.Name, "component receipt", at)
			}
			at += z.Len
		}
		if at != len(d) {
			t.Fatal(it.Name, "component extent", at, len(d))
		}
		out = append(out, cap67{it, d, m})
	}
	return out
}
func cases67(xs []cap67) map[string][]cap67 {
	sets := map[string][]cap67{}
	for _, x := range xs {
		m := sem67.FindStringSubmatch(x.img.Name)
		if m == nil {
			continue
		}
		k := strings.ToLower(m[1])
		sets[k] = append(sets[k], x)
	}
	var strangers []cap67
	for k, v := range sets {
		sort.Slice(v, func(i, j int) bool {
			a, b := sem67.FindStringSubmatch(v[i].img.Name), sem67.FindStringSubmatch(v[j].img.Name)
			for h := 2; h <= 4; h++ {
				x, _ := strconv.Atoi(a[h])
				y, _ := strconv.Atoi(b[h])
				if x != y {
					return x < y
				}
			}
			return a[0] < b[0]
		})
		seen := map[string]bool{}
		q := v[:0]
		for _, x := range v {
			if !seen[x.img.SourceSHA] {
				q = append(q, x)
				seen[x.img.SourceSHA] = true
			}
		}
		if len(q) < 2 {
			delete(sets, k)
			continue
		}
		sets[k] = q
		strangers = append(strangers, q[len(q)-1])
	}
	sort.Slice(strangers, func(i, j int) bool { return strangers[i].img.Name < strangers[j].img.Name })
	if len(strangers) > 2 {
		sets["unrelated"] = strangers
	}
	return sets
}
func uv67(out []byte, n int) []byte { return binary.AppendUvarint(out, uint64(n)) }
func recipe67(meta []byte, refs []at67) []byte {
	b := []byte("LR67R1")
	b = uv67(b, len(meta))
	b = append(b, meta...)
	b = uv67(b, len(refs))
	solo := true
	for _, x := range refs {
		if !x.whole {
			solo = false
			break
		}
	}
	tmp := append(bytes.Clone(b), 0)
	kind := byte(0)
	if !solo {
		kind = 1
		tmp[len(tmp)-1] = kind
	}
	for _, x := range refs {
		tmp = append(tmp, x.sha[:]...)
		if kind == 1 {
			tmp = uv67(tmp, x.off)
		}
		tmp = uv67(tmp, x.n)
	}
	ord := map[[32]byte]int{}
	var hashes [][32]byte
	for _, x := range refs {
		if _, ok := ord[x.sha]; !ok {
			ord[x.sha] = len(hashes)
			hashes = append(hashes, x.sha)
		}
	}
	alt := append(bytes.Clone(b), 2)
	alt = uv67(alt, len(hashes))
	for _, x := range hashes {
		alt = append(alt, x[:]...)
	}
	for _, x := range refs {
		z := ord[x.sha] * 2
		if x.off > 0 {
			z++
		}
		alt = uv67(alt, z)
		if x.off > 0 {
			alt = uv67(alt, x.off)
		}
		alt = uv67(alt, x.n)
	}
	if len(alt) < len(tmp) {
		tmp = alt
	}
	h := sha256.Sum256(tmp)
	return append(tmp, h[:]...)
}
func parseRecipe67(t testing.TB, raw []byte) ([]byte, []at67) {
	t.Helper()
	if len(raw) < 6+1+1+32 || string(raw[:6]) != "LR67R1" {
		t.Fatal("archive recipe header")
	}
	p := raw[:len(raw)-32]
	h := sha256.Sum256(p)
	if !bytes.Equal(raw[len(p):], h[:]) {
		t.Fatal("archive recipe authentication receipt")
	}
	r := bytes.NewReader(p[6:])
	u := func() int {
		v, e := binary.ReadUvarint(r)
		if e != nil || v > 1<<29 {
			t.Fatal("archive recipe integer", e)
		}
		return int(v)
	}
	get := func(n int) []byte {
		if n > r.Len() {
			t.Fatal("archive recipe extent")
		}
		b := make([]byte, n)
		_, e := io.ReadFull(r, b)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	meta := get(u())
	count := u()
	mode, e := r.ReadByte()
	if e != nil || mode > 2 || count > r.Len() {
		t.Fatal("archive recipe mode", mode, e)
	}
	var ids [][32]byte
	if mode == 2 {
		n := u()
		if n > r.Len()/32 {
			t.Fatal("archive recipe directory count")
		}
		ids = make([][32]byte, n)
		for i := range ids {
			_, e := io.ReadFull(r, ids[i][:])
			if e != nil {
				t.Fatal(e)
			}
		}
	}
	entries := make([]at67, count)
	for i := range entries {
		x := &entries[i]
		if mode == 2 {
			v := u()
			if v/2 >= len(ids) {
				t.Fatal("archive recipe record ordinal")
			}
			x.sha = ids[v/2]
			if v&1 != 0 {
				x.off = u()
			}
		} else {
			if _, e := io.ReadFull(r, x.sha[:]); e != nil {
				t.Fatal(e)
			}
			if mode == 1 {
				x.off = u()
			}
		}
		x.n = u()
	}
	if r.Len() != 0 {
		t.Fatal("archive recipe trailing bytes")
	}
	return meta, entries
}

func arrange67(images []cap67, mode string, lim int) archive67 {
	a := archive67{prev: map[[32]byte]at67{}}
	phys := map[[32]byte]bool{}
	freq := map[[32]byte]int{}
	if strings.HasSuffix(mode, "-oracle") {
		for _, x := range images {
			seen := map[[32]byte]bool{}
			for _, p := range x.img.Parts {
				h := sha256.Sum256(x.data[p.Off : p.Off+p.Len])
				if !seen[h] {
					freq[h]++
					seen[h] = true
				}
			}
		}
	}
	pc := newPackCompressor()
	add := func(items []member67, guarded bool) {
		if len(items) == 0 {
			return
		}
		indiv := 0
		var bytes0 []byte
		for _, x := range items {
			if guarded {
				q, _ := pc.encodeIndependent(x.b)
				indiv += len(q) + packRecordBytes
			}
			bytes0 = append(bytes0, x.b...)
		}
		if guarded && len(items) > 1 {
			q, _ := pc.encodeIndependent(bytes0)
			// Conservative local gain before the exact recipe-size measurement.
			if len(q)+packRecordBytes+3*len(items) >= indiv {
				for _, x := range items {
					if !phys[x.key] {
						phys[x.key] = true
						a.bins = append(a.bins, blob67{x.key, x.b})
					}
					a.prev[x.key] = at67{sha: x.key, n: len(x.b), whole: true}
				}
				return
			}
		}
		h := sha256.Sum256(bytes0)
		if !phys[h] {
			phys[h] = true
			a.bins = append(a.bins, blob67{h, bytes0})
		}
		pos := 0
		for _, x := range items {
			a.prev[x.key] = at67{sha: h, off: pos, n: len(x.b), whole: len(items) == 1}
			pos += len(x.b)
		}
	}
	for _, x := range images {
		fresh := map[[32]byte]bool{}
		var members []member67
		order := make([][32]byte, 0, len(x.img.Parts))
		for _, q := range x.img.Parts {
			data := x.data[q.Off : q.Off+q.Len]
			h := sha256.Sum256(data)
			order = append(order, h)
			if _, exists := a.prev[h]; exists || fresh[h] {
				continue
			}
			fresh[h] = true
			members = append(members, member67{q, h, data})
		}
		group := func(x member67) string {
			switch mode {
			case "kind":
				return strconv.Itoa(x.part.Kind)
			case "owner", "owner-guard", "owner-oracle", "owner-cap4":
				if x.part.OwnerBP >= 5000 && x.part.Owner != "" {
					return "1" + x.part.Owner
				}
				return "0" + strconv.Itoa(x.part.Kind)
			case "owner25":
				if x.part.OwnerBP >= 2500 && x.part.Owner != "" {
					return "1" + x.part.Owner
				}
				return "0" + strconv.Itoa(x.part.Kind)
			}
			return ""
		}
		if groupMode := mode != "solo" && mode != "adjacent"; groupMode {
			sort.SliceStable(members, func(i, j int) bool { return group(members[i]) < group(members[j]) })
		}
		if mode == "solo" {
			for _, x := range members {
				add([]member67{x}, false)
			}
		} else {
			maxN := 8
			if mode == "owner-cap4" {
				maxN = 4
			}
			i := 0
			for i < len(members) {
				if freq[members[i].key] > 1 {
					add(members[i:i+1], false)
					i++
					continue
				}
				z, n := i+1, len(members[i].b)
				for z < len(members) && z-i < maxN && n+len(members[z].b) <= lim && group(members[z]) == group(members[i]) && freq[members[z].key] <= 1 {
					n += len(members[z].b)
					z++
				}
				add(members[i:z], strings.Contains(mode, "guard"))
				i = z
			}
		}
		refs := make([]at67, len(order))
		for j, h := range order {
			refs[j] = a.prev[h]
		}
		a.epochs = append(a.epochs, epoch67{x, refs, recipe67(x.meta, refs)})
	}
	return a
}

type file67 struct {
	f    *os.File
	ix   map[[32]byte]packEntry
	size int64
}

func openPack67(t testing.TB, bins []blob67) file67 {
	t.Helper()
	f, e := os.CreateTemp(t.TempDir(), "archive-*.pack")
	if e != nil {
		t.Fatal(e)
	}
	w := &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), comp: newPackCompressor(), entries: make([]packEntry, 0, len(bins)), off: packHeaderSize}
	var h [packHeaderSize]byte
	putPackHeader(h[:])
	w.w.Write(h[:])
	for _, bin := range bins {
		w.Add(bin.key, bin.data)
	}
	path, es, e := w.Finish()
	if e != nil {
		t.Fatal(e)
	}
	f, e = os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	got, _, e := readPackLayout(f, st.Size())
	if e != nil || !slices.Equal(es, got) {
		t.Fatal("archive pack validation", e)
	}
	ix := map[[32]byte]packEntry{}
	for _, x := range got {
		ix[x.sha] = x
	}
	return file67{f, ix, st.Size()}
}
func (p file67) close() {
	path := p.f.Name()
	p.f.Close()
	os.Remove(path)
}
func catalog67(xs []epoch67) []byte {
	d := uv67([]byte("LR67CAT1"), len(xs))
	for _, x := range xs {
		d = uv67(d, len(x.obj.img.Name))
		d = append(d, x.obj.img.Name...)
		d = uv67(d, len(x.recipe))
		d = append(d, x.recipe...)
	}
	return d
}
func parseCatalog67(t testing.TB, b []byte) map[string][]byte {
	t.Helper()
	if len(b) < 9 || string(b[:8]) != "LR67CAT1" {
		t.Fatal("catalog header")
	}
	r := bytes.NewReader(b[8:])
	u := func() int {
		n, e := binary.ReadUvarint(r)
		if e != nil || n > uint64(r.Len())+1 {
			t.Fatal("catalog length", e)
		}
		return int(n)
	}
	pull := func(n int) []byte {
		if n > r.Len() {
			t.Fatal("catalog bounds")
		}
		a := make([]byte, n)
		if _, e := io.ReadFull(r, a); e != nil {
			t.Fatal(e)
		}
		return a
	}
	n := u()
	out := map[string][]byte{}
	for range n {
		key := string(pull(u()))
		if _, ok := out[key]; ok {
			t.Fatal("duplicate catalog identity")
		}
		out[key] = pull(u())
	}
	if r.Len() != 0 {
		t.Fatal("catalog trailing bytes")
	}
	return out
}

type replay67 struct {
	p                     file67
	have                  bool
	key                   [32]byte
	last                  []byte
	reads, bytes, logical int64
}

func (r *replay67) get(x at67) ([]byte, error) {
	if r.have && r.key == x.sha {
		if x.off < 0 || x.n < 0 || x.off > len(r.last)-x.n {
			return nil, fmt.Errorf("cached locator bounds")
		}
		return r.last[x.off : x.off+x.n : x.off+x.n], nil
	}
	e, ok := r.p.ix[x.sha]
	if !ok {
		return nil, fmt.Errorf("missing bundle")
	}
	if x.off < 0 || x.n < 0 || x.off > int(e.logical)-x.n {
		return nil, fmt.Errorf("locator bounds")
	}
	raw := make([]byte, int(e.stored)+packRecordHeaderSize)
	if n, err := r.p.f.ReadAt(raw, int64(e.off)-packRecordHeaderSize); err != nil || n != len(raw) {
		return nil, fmt.Errorf("record read %d/%d %v", n, len(raw), err)
	}
	var h [packRecordHeaderSize]byte
	putPackRecordHeader(h[:], e)
	if !bytes.Equal(h[:], raw[:packRecordHeaderSize]) {
		return nil, fmt.Errorf("bundle header mismatch")
	}
	b, err := decodePackPayload(e.codec, raw[packRecordHeaderSize:], e.logical, e.sha, nil)
	if err != nil {
		return nil, err
	}
	r.reads++
	r.bytes += int64(len(raw))
	r.logical += int64(len(b))
	r.key, r.last, r.have = x.sha, b, true
	return b[x.off : x.off+x.n : x.off+x.n], nil
}
func needed67(q []epoch67) map[[32]byte]bool {
	n := map[[32]byte]bool{}
	for _, e := range q {
		for _, x := range e.refs {
			n[x.sha] = true
		}
	}
	return n
}
func price67(x map[[32]byte]packEntry, n map[[32]byte]bool) int64 {
	sum := int64(packHeaderSize + packFooterSize)
	for h := range n {
		e := x[h]
		sum += int64(e.stored) + packRecordBytes
	}
	return sum
}
func pct67(v []int64, p int) int64 {
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	return v[(len(v)-1)*p/100]
}
func trial67(t testing.TB, name, mode string, lim int, xs []cap67) {
	t.Helper()
	now := time.Now()
	a := arrange67(xs, mode, lim)
	p := openPack67(t, a.bins)
	defer p.close()
	cat := catalog67(a.epochs)
	cf, e := os.CreateTemp(t.TempDir(), "archive-*.catalog")
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(cf.Name())
	if _, e = cf.Write(cat); e != nil {
		t.Fatal(e)
	}
	if e = cf.Close(); e != nil {
		t.Fatal(e)
	}
	actual, e := os.ReadFile(cf.Name())
	if e != nil {
		t.Fatal(e)
	}
	got := parseCatalog67(t, actual)
	writeNS := time.Since(now).Nanoseconds()
	var decodeNS, reads, packed, logical int64
	var worst int64
	for _, e := range a.epochs {
		md, r := parseRecipe67(t, got[e.obj.img.Name])
		if !bytes.Equal(md, e.obj.meta) || len(r) != len(e.obj.img.Parts) {
			t.Fatal("wrong recipe")
		}
		cf := replay67{p: p}
		get := func(j int) ([]byte, error) {
			b, e2 := cf.get(r[j])
			if e2 != nil {
				return nil, e2
			}
			q := e.obj.img.Parts[j]
			if q.Len != len(b) || fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
				return nil, fmt.Errorf("native component %d did not match receipt", j)
			}
			return b, nil
		}
		start := time.Now()
		b, err := repCLDecodeFrom(md, len(r), get)
		elapsed := time.Since(start).Nanoseconds()
		decodeNS += elapsed
		worst = max(worst, elapsed)
		if err != nil || len(b) != e.obj.img.Original || fmt.Sprintf("%x", sha256.Sum256(b)) != e.obj.img.SourceSHA {
			t.Fatal(name, mode, e.obj.img.Name, err)
		}
		reads += cf.reads
		packed += cf.bytes
		logical += cf.logical
	}
	last := a.epochs[len(a.epochs)-1]
	keep := needed67([]epoch67{last})
	// Independently rebuild the live pack after virtual pruning and measure
	// physical encoded bytes rather than counting removed logical components.
	var survivor []blob67
	for _, b := range a.bins {
		if keep[b.key] {
			survivor = append(survivor, b)
		}
	}
	live := openPack67(t, survivor)
	survivorCharge := live.size + int64(len(catalog67([]epoch67{last})))
	live.close()
	before := a.epochs[:len(a.epochs)-1]
	beforeLen := price67(p.ix, needed67(before)) + int64(len(catalog67(before)))
	actualLen := p.size + int64(len(cat))
	if p.size != price67(p.ix, needed67(a.epochs)) {
		t.Fatal("whole pack charged bytes disagree")
	}
	var cs, cl, cn []int64
	for j := 0; j < min(72, len(last.refs)); j++ {
		i := j * len(last.refs) / min(72, len(last.refs))
		cf := replay67{p: p}
		when := time.Now()
		b, e := cf.get(last.refs[i])
		cn = append(cn, time.Since(when).Nanoseconds())
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != last.obj.img.Parts[i].SHA {
			t.Fatal("cold component", i, e)
		}
		cs = append(cs, cf.bytes)
		cl = append(cl, cf.logical)
	}
	t.Logf("price67\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d",
		name, mode, lim, len(xs), len(a.bins), p.size, len(cat), actualLen, actualLen-beforeLen, survivorCharge, reads, packed, logical, pct67(cs, 95), pct67(cl, 95), pct67(cn, 95), writeNS, decodeNS, worst)
}
func TestLR67Archive(t *testing.T) {
	ds := os.Getenv("LR67_CORPUS")
	if ds == "" {
		t.Skip("set LR67_CORPUS")
	}
	var xs []cap67
	for _, d := range strings.Split(ds, ":") {
		xs = append(xs, capPath67(t, d)...)
	}
	cases := cases67(xs)
	names := make([]string, 0, len(cases))
	for k := range cases {
		names = append(names, k)
	}
	slices.Sort(names)
	modes := []string{"solo", "adjacent", "kind", "owner", "owner25", "owner-guard", "owner-oracle", "owner-cap4"}
	if v := os.Getenv("LR67_MODES"); v != "" {
		modes = strings.Split(v, ",")
	}
	var q []int
	if v := os.Getenv("LR67_CAPS"); v != "" {
		for _, s := range strings.Split(v, ",") {
			n, e := strconv.Atoi(s)
			if e != nil || n < 4096 || n > 131072 {
				t.Fatal(s, e)
			}
			q = append(q, n)
		}
	} else {
		q = []int{32768}
	}
	for _, k := range names {
		if v := os.Getenv("LR67_CASE"); v != "" && !strings.Contains(":"+v+":", ":"+k+":") {
			continue
		}
		for _, lim := range q {
			for _, z := range modes {
				trial67(t, k, z, lim, cases[k])
			}
		}
	}
}
