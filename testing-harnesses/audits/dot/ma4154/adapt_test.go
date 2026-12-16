package exponentprobe

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

type ma4154Edge struct {
	at, end int
	payload []byte
	sum     [32]byte
}
type ma4154Query struct{ at, end int }
type ma4154Part [][]ma4154Edge

func ma4154Cost(e ma4154Edge, queries []ma4154Query) (int64, int64) {
	var bytes, calls int64
	for _, q := range queries {
		if q.end <= e.at || q.at >= e.end {
			continue
		}
		bytes += int64(len(e.payload))
		calls++
	}
	return bytes, calls
}
func ma4154Solve(part ma4154Part, q []ma4154Query, denom, seekCost int64, fixedWidth int) []ma4154Edge {
	const minWidth = 16 << 10
	n := len(part) - 1
	cost := make([]int64, n+1)
	next := make([]ma4154Edge, n)
	for i := n - 1; i >= 0; i-- {
		best := int64(1 << 62)
		for j, e := range part[i] {
			width := []int{16 << 10, 64 << 10, 256 << 10}[j]
			if fixedWidth != 0 && fixedWidth != width {
				continue
			}
			start := i * minWidth
			b, c := ma4154Cost(e, q)
			total := (int64(len(e.payload))+48)*denom + b + c*seekCost + cost[(e.end+minWidth-1)/minWidth]
			if e.at != start || e.end <= start {
				panic("invalid test edge")
			}
			if total < best {
				best = total
				next[i] = e
			}
		}
		if best == 1<<62 {
			panic("no allowed test edge")
		}
		cost[i] = best
	}
	var out []ma4154Edge
	for i := 0; i < n; {
		e := next[i]
		out = append(out, e)
		i = (e.end + minWidth - 1) / minWidth
	}
	return out
}
func ma4154Write(t *testing.T, path string, edges []ma4154Edge, width int, want []byte, sets map[string][]ma4154Query) (int64, map[string][2]int64) {
	t.Helper()
	index := 8 + 48*len(edges)
	buf := make([]byte, index)
	copy(buf, "PX01")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(len(edges)))
	for i, e := range edges {
		slot := 8 + i*48
		binary.LittleEndian.PutUint64(buf[slot:slot+8], uint64(len(buf)))
		binary.LittleEndian.PutUint32(buf[slot+8:slot+12], uint32(len(e.payload)))
		binary.LittleEndian.PutUint32(buf[slot+12:slot+16], uint32(e.end-e.at))
		copy(buf[slot+16:slot+48], e.sum[:])
		buf = append(buf, e.payload...)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write(buf); err != nil {
		t.Fatal(err)
	}
	if err = f.Sync(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	f, err = os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() != int64(len(buf)) {
		t.Fatal("archive bytes changed")
	}
	layout, reopenedIndex := ma4132Open(t, f, len(want))
	if reopenedIndex != index {
		t.Fatal("wrong disk index")
	}
	whole, _ := ma4132Read(t, f, layout, width, 0, len(want))
	if !bytes.Equal(whole, want) {
		t.Fatal("full bytes differ")
	}
	scores := make(map[string][2]int64, len(sets))
	for k, qs := range sets {
		var b, c int64
		for _, q := range qs {
			exact, n := ma4132Read(t, f, layout, width, q.at, q.end-q.at)
			if !bytes.Equal(exact, want[q.at:q.end]) {
				t.Fatal("held read differs")
			}
			b += int64(n)
			for _, r := range layout {
				if q.at < r.rawOff+r.rawN && q.end > r.rawOff {
					c++
				}
			}
		}
		scores[k] = [2]int64{b, c}
	}
	return st.Sys().(*syscall.Stat_t).Blocks * 512, scores
}

func TestMA4154AdaptiveModelFrameWidth(t *testing.T) {
	root := os.Getenv("MA4132_ROOT")
	data, e := os.ReadFile(filepath.Join(root, "ma4106", "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var inputs []ma4132Slice
	if e = json.Unmarshal(data, &inputs); e != nil {
		t.Fatal(e)
	}
	for _, family := range []string{"olmo", "pythia", "smol"} {
		t.Run(family, func(t *testing.T) {
			last := 0
			for _, r := range inputs {
				if r.Family == family {
					last = max(last, r.Step)
				}
			}
			var pieces [][]byte
			var raw []byte
			word := 0
			for _, r := range inputs {
				if r.Family != family || r.Step != last {
					continue
				}
				b, e := os.ReadFile(filepath.Join(root, "ma4106", "data", r.File))
				id := sha256.Sum256(b)
				if e != nil || len(b) != r.Count || hex.EncodeToString(id[:]) != r.Sha256 {
					t.Fatal("input differs", r.File)
				}
				w := 2
				if r.Dtype == "F32" {
					w = 4
				}
				if word != 0 && word != w {
					t.Fatal("mixed word widths in sample")
				}
				word = w
				pieces = append(pieces, b)
				raw = append(raw, b...)
			}
			if len(pieces) != 3 {
				t.Fatal("not three actual roles")
			}
			var parts []ma4154Part
			for _, part := range pieces {
				const minWidth = 16 << 10
				n := (len(part) + minWidth - 1) / minWidth
				edges := make(ma4154Part, n+1)
				for i := range n {
					at := i * minWidth
					for _, w := range []int{minWidth, 64 << 10, 256 << 10} {
						end := min(at+w, len(part))
						b := part[at:end]
						out := ma4132Encode(t, b, word, "split-huffman-only")
						edges[i] = append(edges[i], ma4154Edge{at: at, end: end, payload: out, sum: sha256.Sum256(b)})
					}
				}
				parts = append(parts, edges)
			}
			training := []ma4154Query{}
			g := rand.New(rand.NewPCG(4154, 123))
			for i := 0; i < 24; i++ {
				w := 4096
				if i%3 == 2 {
					w = 128 << 10
				}
				start := g.IntN(len(raw) - w + 1)
				training = append(training, ma4154Query{start, start + w})
			}
			held := map[string][]ma4154Query{}
			h := rand.New(rand.NewPCG(4132, 333))
			for k := range 24 {
				for _, row := range []struct {
					name string
					n    int
				}{{"scattered", 4096}, {"wide", 512 << 10}, {"clustered", 4096}} {
					o := h.IntN(len(raw) - row.n + 1)
					if row.name == "clustered" {
						o = (128 << 10) + (k*37_321)%((96<<10)-row.n)
					}
					held[row.name] = append(held[row.name], ma4154Query{o, o + row.n})
				}
			}
			for _, arm := range []struct {
				name        string
				fixed       int
				cost, denom int64
			}{
				{"fixed16", 16 << 10, 0, 512}, {"fixed64", 64 << 10, 0, 512}, {"fixed256", 256 << 10, 0, 512},
				{"adaptive-space", 0, 0, 1 << 30}, {"adaptive-mixed", 0, 0, 512}, {"adaptive-open", 0, 4096, 512},
			} {
				offset := 0
				var selected []ma4154Edge
				counts := map[int]int{}
				for i, p := range parts {
					var queries []ma4154Query
					for _, q := range training {
						if q.at < offset+len(pieces[i]) && q.end > offset {
							queries = append(queries, ma4154Query{q.at - offset, q.end - offset})
						}
					}
					for _, a := range ma4154Solve(p, queries, arm.denom, arm.cost, arm.fixed) {
						counts[a.end-a.at]++
						a.at += offset
						a.end += offset
						selected = append(selected, a)
					}
					offset += len(pieces[i])
				}
				b, s := ma4154Write(t, filepath.Join(t.TempDir(), "mixed.bin"), selected, word, raw, held)
				t.Logf("MA4154 frontier family=%s arm=%s allocated=%d shares=%v scatter=%v wide=%v cluster=%v", family, arm.name, b, counts, s["scattered"], s["wide"], s["clustered"])
			}
			t.Log("MA4154 exact: native standalone weighted frame plan and held read bytes")
		})
	}
}
