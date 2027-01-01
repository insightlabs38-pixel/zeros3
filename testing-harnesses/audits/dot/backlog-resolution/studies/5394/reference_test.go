package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"os"
	"slices"
	"sort"
	"testing"
)

type row5394 struct {
	Project  string `json:"project"`
	Key      string `json:"key"`
	Filename string `json:"filename"`
	SHA      string `json:"sha256"`
	ID       string `json:"id"`
	T        int64  `json:"t"`
	V        int64  `json:"v"`
}
type wrapped5394 struct {
	Value string `json:"value"`
}
type run5394 struct {
	keys        [][]byte
	starts      []int
	full, short [][]byte
	min, max    []byte
}
type access5394 struct {
	reads int
	pages map[[2]int]bool
}

func (a *access5394) touch(r *run5394, i, j int) {
	p := sort.Search(len(r.starts), func(v int) bool { return r.starts[v] > i }) - 1
	if p < 0 {
		panic("page coordinate")
	}
	a.reads++
	a.pages[[2]int{j, p}] = true
}
func sep5394(a, b []byte) []byte {
	if bytes.Compare(a, b) >= 0 {
		panic("nonunique comparator")
	}
	i := 0
	for i < min(len(a), len(b)) && a[i] == b[i] {
		i++
	}
	return bytes.Clone(b[:i+1])
}
func find5394(r *run5394, j int, key []byte, l, h int, upper, compact bool, a *access5394) int {
	if l == h {
		return l
	}
	if c := bytes.Compare(key, r.min); c < 0 || c == 0 && !upper {
		return l
	}
	if c := bytes.Compare(key, r.max); c > 0 || c == 0 && upper {
		return h
	}
	f := r.full
	if compact {
		f = r.short
	}
	p := sort.Search(len(f), func(i int) bool { return bytes.Compare(f[i], key) > 0 }) - 1
	if p < 0 {
		return l
	}
	x := r.starts[p]
	y := len(r.keys)
	if p+1 < len(f) {
		y = r.starts[p+1]
	}
	if !upper && bytes.Equal(f[p], key) {
		return max(l, min(h, x))
	}
	if h <= x {
		return h
	}
	if l >= y {
		return l
	}
	l = max(l, x)
	h = min(h, y)
	for l < h {
		mid := (l + h) / 2
		a.touch(r, mid, j)
		c := bytes.Compare(r.keys[mid], key)
		if c < 0 || upper && c == 0 {
			l = mid + 1
		} else {
			h = mid
		}
	}
	return l
}
func select5394(runs []run5394, rank int, compact bool, a *access5394) []int {
	lo, hi := make([]int, len(runs)), make([]int, len(runs))
	for i := range runs {
		hi[i] = len(runs[i].keys)
	}
	for {
		j := 0
		for i := range runs {
			if hi[i]-lo[i] > hi[j]-lo[j] {
				j = i
			}
		}
		if hi[j] <= lo[j] {
			panic("rank lost")
		}
		k := (lo[j] + hi[j]) / 2
		key := runs[j].keys[k]
		a.touch(&runs[j], k, j)
		lb := make([]int, len(runs))
		n := 0
		for i := range runs {
			if i == j {
				lb[i] = k
			} else {
				lb[i] = find5394(&runs[i], i, key, lo[i], hi[i], false, compact, a)
			}
			n += lb[i]
		}
		if n == rank {
			return lb
		}
		if n > rank {
			hi = lb
		} else {
			for i := range runs {
				if i == j {
					lo[i] = k + 1
				} else {
					lo[i] = find5394(&runs[i], i, key, lb[i], hi[i], true, compact, a)
				}
			}
		}
	}
}
func TestNativeMergeFenceGeometry5394(t *testing.T) {
	fs := []tqField{{Name: "project", Type: TypedType{Kind: TypedText}}, {Name: "key", Type: TypedType{Kind: TypedText}}, {Name: "filename", Type: TypedType{Kind: TypedText}}, {Name: "sha256", Type: TypedType{Kind: TypedText}}, {Name: "t", Type: TypedType{Kind: TypedInt64}}, {Name: "v", Type: TypedType{Kind: TypedInt64}}, {Name: "id", Type: TypedType{Kind: TypedText}}}
	for i := range fs {
		fs[i].seal()
	}
	for _, source := range []string{"ZS_PYPI5394", "ZS_SQLITE5394"} {
		f, e := os.Open(os.Getenv(source))
		if e != nil {
			t.Fatal(e)
		}
		g, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		var rows []row5394
		sc := bufio.NewScanner(g)
		sc.Buffer(make([]byte, 65536), 1<<20)
		for sc.Scan() {
			var z row5394
			var e error
			if source == "ZS_SQLITE5394" {
				var w wrapped5394
				if e = json.Unmarshal(sc.Bytes(), &w); e != nil {
					t.Fatal(e)
				}
				e = json.Unmarshal([]byte(w.Value), &z)
			} else {
				e = json.Unmarshal(sc.Bytes(), &z)
			}
			if e != nil {
				t.Fatal(e)
			}
			rows = append(rows, z)
		}
		if e = sc.Err(); e != nil {
			t.Fatal(e)
		}
		g.Close()
		f.Close()
		want := 21559
		if source == "ZS_SQLITE5394" {
			want = 16000
		}
		if len(rows) != want {
			t.Fatal("source rows", len(rows), want)
		}
		cs := make([]tqCol, len(fs))
		for i := range fs {
			cs[i].reset(fs[i].class, len(rows))
			for j := range rows {
				cs[i].state[j] = TypedPresent
			}
		}
		for i, z := range rows {
			for j, v := range []string{z.Project, z.Key, z.Filename, z.SHA} {
				cs[j].b[i] = []byte(v)
			}
			cs[4].n[i] = typedOfInt(z.T)
			cs[5].n[i] = typedOfInt(z.V)
			cs[6].b[i] = []byte(z.ID)
		}
		for _, key := range []int{0, 4, 5} {
			x := bagSort{fs: fs, by: []bagOrder{{field: key}}}
			for j := range fs {
				if j != key {
					x.by = append(x.by, bagOrder{field: j})
				}
			}
			original := make([][]byte, len(rows))
			for i := range rows {
				b := x.encode(cs, i)
				original[i] = bytes.Clone(b[bagHead:bagLen(b)])
			}
			all := slices.Clone(original)
			slices.SortFunc(all, bytes.Compare)
			for i := 1; i < len(all); i++ {
				if bytes.Equal(all[i-1], all[i]) {
					t.Fatal("native full key duplicate; unsupported this fixture")
				}
			}
			for _, layout := range []int{0, 1} {
				inp := original
				if layout == 1 {
					inp = all
				}
				for _, nr := range []int{4, 16, 64} {
					for _, sz := range []int{4096, 16384, 65536} {
						runs := make([]run5394, nr)
						var fb, sb, pages int
						for j := range runs {
							r := &runs[j]
							r.keys = slices.Clone(inp[j*len(inp)/nr : (j+1)*len(inp)/nr])
							slices.SortFunc(r.keys, bytes.Compare)
							r.min, r.max = r.keys[0], r.keys[len(r.keys)-1]
							r.starts = []int{0}
							r.full = [][]byte{r.min}
							r.short = [][]byte{r.min}
							n := 0
							for i, k := range r.keys {
								nrow := len(k) + bagHead
								if n > 0 && n+nrow > sz {
									r.starts = append(r.starts, i)
									r.full = append(r.full, k)
									r.short = append(r.short, sep5394(r.keys[i-1], k))
									n = 0
								}
								n += nrow
							}
							for i := range r.full {
								fb += len(r.full[i]) + 16
								sb += len(r.short[i]) + 16
							}
							fb += len(r.max) + 16
							sb += len(r.max) + 16
							pages += len(r.full)
						}
						for _, stripes := range []int{2, 8, 32} {
							a, b := access5394{pages: make(map[[2]int]bool)}, access5394{pages: make(map[[2]int]bool)}
							for i := 1; i < stripes; i++ {
								rank := i * len(all) / stripes
								want := make([]int, nr)
								for j := range runs {
									want[j] = sort.Search(len(runs[j].keys), func(k int) bool { return bytes.Compare(runs[j].keys[k], all[rank]) >= 0 })
								}
								if u, v := select5394(runs, rank, false, &a), select5394(runs, rank, true, &b); !slices.Equal(u, want) || !slices.Equal(v, want) {
									t.Fatal("native rank mismatch", source, key, layout, sz, nr, stripes, i, u, v, want)
								}
							}
							t.Logf("%s key=%d layout=%d runs=%d page=%d stripes=%d pages=%d full/compact directory=%d/%d reads=%d/%d distinct=%d/%d", source, key, layout, nr, sz, stripes, pages, fb, sb, a.reads, b.reads, len(a.pages), len(b.pages))
						}
					}
				}
			}
		}
	}
}
