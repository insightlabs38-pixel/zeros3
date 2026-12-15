package protect

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"sort"
	"strings"
)

// Inventory is the engine-neutral picture of one store at one moment, as the
// lab adapter exports it: chunk digests, pack files and their records,
// loose chunk files, and live roots with the chunks each depends on.
type Inventory struct {
	Name    string           `json:"name"`
	Step    int              `json:"step"`
	Chunks  []string         `json:"chunks"`
	Packs   []Pack           `json:"packs"`
	Loose   []int32          `json:"loose"`
	Roots   []Root           `json:"roots"`
	EngLive []int32          `json:"eng_live"`
	Files   map[string]int64 `json:"files"`
}

type Pack struct {
	ID    string     `json:"id"`
	Tier  string     `json:"tier"`
	Size  int64      `json:"size"`
	MTime int64      `json:"mtime"`
	Recs  [][4]int64 `json:"recs"` // chunk, payload offset, stored, logical
}

type Root struct {
	S string  `json:"s"`
	N int64   `json:"n"`
	C []int32 `json:"c"`
}

func (r Root) Current() bool { return strings.HasPrefix(r.S, "cur:") }

// RecordHeader is the per-record header in front of each payload (pack
// format 2); losing it loses the record.
const RecordHeader = 16

// PackHeader is the fixed pack header; index and footer follow the last
// record.
const PackHeader = 16

func LoadInventory(path string) (*Inventory, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	var inv Inventory
	if err := json.NewDecoder(zr).Decode(&inv); err != nil {
		return nil, err
	}
	return &inv, nil
}

// Model is an Inventory indexed for failure analysis.
type Model struct {
	Inv    *Inventory
	Units  []Unit
	Copies [][][2]int32 // chunk -> (pack, record index) copies
	Live   []bool       // chunk is in some root closure
	// RootsOf lists, per chunk, the roots that depend on it.
	RootsOf [][]int32
	// Excl[p] lists roots that lose content if pack p alone is lost.
	Excl [][]int32
}

// NewModel builds units (one per pack, in the domain domainOf chooses) and
// the copy, liveness and dependency indices.
func NewModel(inv *Inventory, domainOf func(p Pack, i int) int) *Model {
	m := &Model{Inv: inv}
	nc := len(inv.Chunks)
	m.Copies = make([][][2]int32, nc)
	m.Live = make([]bool, nc)
	m.RootsOf = make([][]int32, nc)
	for pi, p := range inv.Packs {
		m.Units = append(m.Units, Unit{ID: p.ID, Size: p.Size, Domain: domainOf(p, pi)})
		for ri, r := range p.Recs {
			m.Copies[r[0]] = append(m.Copies[r[0]], [2]int32{int32(pi), int32(ri)})
		}
	}
	for ri, r := range inv.Roots {
		for _, c := range r.C {
			m.Live[c] = true
			m.RootsOf[c] = append(m.RootsOf[c], int32(ri))
		}
	}
	m.Excl = make([][]int32, len(inv.Packs))
	for pi := range inv.Packs {
		seen := map[int32]bool{}
		for _, r := range inv.Packs[pi].Recs {
			c := r[0]
			only := true
			for _, cp := range m.Copies[c] {
				if cp[0] != int32(pi) {
					only = false
				}
			}
			if only {
				for _, root := range m.RootsOf[c] {
					if !seen[root] {
						seen[root] = true
						m.Excl[pi] = append(m.Excl[pi], root)
					}
				}
			}
		}
	}
	return m
}

// Impact is what a set of unrecovered pack ranges costs the namespace.
type Impact struct {
	LostChunks, LostLiveChunks int
	LostRoots, LostCurrent     int
	LostLogical, LostCurLog    int64 // logical bytes of the lost roots
	LostPacksWhole             int   // packs whose header/index/footer is gone
}

// Impact maps unrecovered unit ranges to lost chunks and roots. A record is
// lost when its header or payload overlaps a lost range; a pack is lost
// whole when its header, index or footer does. A chunk is lost when every
// copy is.
func (m *Model) Impact(unrec map[int][]Interval) Impact {
	var im Impact
	recLost := map[[2]int32]bool{}
	for u, iv := range unrec {
		if u >= len(m.Inv.Packs) {
			continue
		}
		p := m.Inv.Packs[u]
		var end int64 = PackHeader
		for _, r := range p.Recs {
			end = max(end, r[1]+r[2])
		}
		whole := overlaps(iv, 0, PackHeader) || overlaps(iv, end, p.Size)
		if whole {
			im.LostPacksWhole++
		}
		for ri, r := range p.Recs {
			if whole || overlaps(iv, r[1]-RecordHeader, r[1]+r[2]) {
				recLost[[2]int32{int32(u), int32(ri)}] = true
			}
		}
	}
	rootLost := map[int32]bool{}
	checked := map[int32]bool{}
	for k := range recLost {
		c := int32(m.Inv.Packs[k[0]].Recs[k[1]][0])
		if checked[c] {
			continue
		}
		checked[c] = true
		all := true
		for _, cp := range m.Copies[c] {
			if !recLost[cp] {
				all = false
				break
			}
		}
		if !all || m.isLoose(c) {
			continue
		}
		im.LostChunks++
		if m.Live[c] {
			im.LostLiveChunks++
		}
		for _, r := range m.RootsOf[c] {
			rootLost[r] = true
		}
	}
	for r := range rootLost {
		root := m.Inv.Roots[r]
		im.LostRoots++
		im.LostLogical += root.N
		if root.Current() {
			im.LostCurrent++
			im.LostCurLog += root.N
		}
	}
	return im
}

func (m *Model) isLoose(c int32) bool {
	for _, l := range m.Inv.Loose {
		if l == c {
			return true
		}
	}
	return false
}

// LiveExtents returns, per pack, the byte ranges of live records (header
// plus payload) merged where adjacent, plus the pack's header and its
// index/footer tail; dead records are left out.
func (m *Model) LiveExtents(sel []int) []Extent {
	var out []Extent
	for _, u := range sel {
		p := m.Inv.Packs[u]
		var iv []Interval
		var end int64 = PackHeader
		iv = append(iv, Interval{0, PackHeader})
		for _, r := range p.Recs {
			end = max(end, r[1]+r[2])
			if m.Live[r[0]] {
				iv = append(iv, Interval{r[1] - RecordHeader, r[1] + r[2]})
			}
		}
		iv = append(iv, Interval{end, p.Size})
		for _, x := range normalize(iv) {
			out = append(out, Extent{U: u, Off: x.A, Len: x.B - x.A})
		}
	}
	return out
}

// LiveBytes is the live record bytes (header + payload) of pack u.
func (m *Model) LiveBytes(u int) int64 {
	var n int64
	for _, r := range m.Inv.Packs[u].Recs {
		if m.Live[r[0]] {
			n += r[2] + RecordHeader
		}
	}
	return n
}

// BlastScore is the protection value of pack u per byte: the logical bytes
// of roots that pack alone can break, current roots weighted 1 and retained
// history weighted histW.
func (m *Model) BlastScore(u int, histW float64) float64 {
	var v float64
	for _, r := range m.Excl[u] {
		root := m.Inv.Roots[r]
		w := histW
		if root.Current() {
			w = 1
		}
		v += w * float64(root.N)
	}
	return v / float64(max(m.Inv.Packs[u].Size, 1))
}

// GreedySelect picks packs by descending score until budget bytes of unit
// size are chosen (a pack that does not fit is skipped).
func GreedySelect(m *Model, score func(u int) float64, budget int64, cost func(u int) int64) []int {
	idx := make([]int, len(m.Units))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return score(idx[a]) > score(idx[b]) })
	var out []int
	var used int64
	for _, u := range idx {
		c := cost(u)
		if used+c > budget {
			continue
		}
		used += c
		out = append(out, u)
	}
	return out
}

// TotalBytes is the sum of unit sizes.
func (m *Model) TotalBytes() int64 {
	var n int64
	for _, u := range m.Units {
		n += u.Size
	}
	return n
}
