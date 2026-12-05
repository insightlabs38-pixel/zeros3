//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

// A landmark is the rightmost minimum in its own centered window. A
// monotonically increasing deque gives exact windows even for equal ranks.
// Maximum gaps are enforced afterward, so that the forced boundaries do
// not influence the calculation of a genuine landmark.
func df12Landmarks(n, radius, maxGap int, rank func(int) uint64) []int {
	type item struct {
		pos   int
		value uint64
	}
	width := 2*radius + 1
	queue := make([]item, width)
	head, size := 0, 0
	ends := []int{0}
	appendEnd := func(end int) {
		last := ends[len(ends)-1]
		for next := end - ((end-last-1)/maxGap)*maxGap; next < end; next += maxGap {
			ends = append(ends, next)
		}
		ends = append(ends, end)
	}
	for i := range n {
		value := rank(i)
		if size > 0 && queue[head].pos <= i-width {
			head = (head + 1) % width
			size--
		}
		for size > 0 && queue[(head+size-1)%width].value >= value {
			size--
		}
		queue[(head+size)%width] = item{i, value}
		size++
		if i >= width-1 && queue[head].pos == i-radius {
			appendEnd(i - radius)
		}
	}
	appendEnd(n)
	return ends
}

func df12Mix(v uint64) uint64 {
	v = (v ^ (v >> 30)) * 0xbf58476d1ce4e5b9
	v = (v ^ (v >> 27)) * 0x94d049bb133111eb
	return v ^ (v >> 31)
}

func df12ByteEnds(raw []byte, radius int) []int {
	const q, factor = 32, uint64(0x100000001b3)
	if len(raw) <= q {
		return []int{0, len(raw)}
	}
	var hash uint64
	power := uint64(1)
	for j, c := range raw[:q] {
		hash = hash*factor + uint64(c)
		if j != 0 {
			power *= factor
		}
	}
	// Each rank labels the gap before its q-gram. Include the suffix in
	// the final chunk without ever making another forced cut from it.
	ends := df12Landmarks(len(raw)-q+1, radius, 8*radius, func(i int) uint64 {
		if i != 0 {
			hash = (hash-uint64(raw[i-1])*power)*factor + uint64(raw[i+q-1])
		}
		return df12Mix(hash)
	})
	ends[len(ends)-1] = len(raw)
	return ends
}

type df12Piece struct {
	body     []byte
	digest   [32]byte
	record   [32]byte
	wire     []byte // nil for a raw leaf
	children []*df12Piece
}

func df12Leaf(raw []byte) *df12Piece {
	id := sha256.Sum256(raw)
	return &df12Piece{body: raw, digest: id, record: id}
}

func df12Join(raw []byte, children []*df12Piece) (*df12Piece, error) {
	obj := &repObject{Kind: repKindConcat, Size: int64(len(raw))}
	for _, child := range children {
		m := repMember{Role: repStored, SHA: child.digest, Size: int64(len(child.body))}
		if child.wire != nil {
			m.Role, m.Child = repDerived, child.record
		}
		obj.Members = append(obj.Members, m)
	}
	wire, err := obj.marshal()
	if err != nil {
		return nil, err
	}
	p := df12Leaf(raw)
	p.record, p.wire, p.children = sha256.Sum256(wire), wire, children
	return p, nil
}

func df12Build(ctx context.Context, raw []byte, radius int, layers int, fixed bool) ([][]*df12Piece, error) {
	if len(raw) == 0 || len(raw) > 32<<20 {
		return nil, errRepLimit
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ends := df12ByteEnds(raw, radius)
	leaves := make([]*df12Piece, 0, len(ends)-1)
	for i := 1; i < len(ends); i++ {
		leaves = append(leaves, df12Leaf(raw[ends[i-1]:ends[i]]))
	}
	levels := [][]*df12Piece{leaves}
	for range layers {
		children := levels[len(levels)-1]
		if len(children) <= 1 {
			break
		}
		var cuts []int
		if fixed {
			for i := 0; i < len(children); i += 9 {
				cuts = append(cuts, i)
			}
			cuts = append(cuts, len(children))
		} else {
			cuts = df12Landmarks(len(children), 4, 24, func(i int) uint64 {
				return binary.LittleEndian.Uint64(children[i].digest[:8])
			})
		}
		pos := 0
		nodes := make([]*df12Piece, 0, len(cuts)-1)
		for i := 1; i < len(cuts); i++ {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			part := children[cuts[i-1]:cuts[i]]
			end := pos
			for _, p := range part {
				end += len(p.body)
			}
			node, err := df12Join(raw[pos:end], part)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)
			pos = end
		}
		levels = append(levels, nodes)
	}
	return levels, nil
}

type df12Edge struct {
	to, reverse int
	left        int64
}

type df12Flow [][]df12Edge

func (f df12Flow) add(from, to int, capacity int64) {
	f[from] = append(f[from], df12Edge{to, len(f[to]), capacity})
	f[to] = append(f[to], df12Edge{from, len(f[from]) - 1, 0})
}

func (f df12Flow) cut(source, sink int) []bool {
	depth, next := make([]int, len(f)), make([]int, len(f))
	queue := make([]int, 0, len(f))
	var send func(int, int64) int64
	send = func(from int, limit int64) int64 {
		if from == sink {
			return limit
		}
		for next[from] < len(f[from]) {
			c := &f[from][next[from]]
			if c.left > 0 && depth[c.to] == depth[from]+1 {
				if n := send(c.to, min(limit, c.left)); n != 0 {
					c.left -= n
					f[c.to][c.reverse].left += n
					return n
				}
			}
			next[from]++
		}
		return 0
	}
	for {
		for i := range depth {
			depth[i] = -1
		}
		depth[source] = 0
		queue = append(queue[:0], source)
		for i := 0; i < len(queue); i++ {
			from := queue[i]
			for _, edge := range f[from] {
				if edge.left > 0 && depth[edge.to] == -1 {
					depth[edge.to] = depth[from] + 1
					queue = append(queue, edge.to)
				}
			}
		}
		if depth[sink] < 0 {
			chosen := make([]bool, len(f))
			for _, i := range queue {
				chosen[i] = true
			}
			return chosen
		}
		clear(next)
		for send(source, 1<<60) > 0 {
		}
	}
}

// Solve the fixed-catalog weighted closure. Positive saving on a raw
// group funds its conversion; every required leaf is bought at most once.
func df12Select(savings, prices []int64, requirements [][]int) []bool {
	source, sink := len(savings)+len(prices), len(savings)+len(prices)+1
	flow := make(df12Flow, sink+1)
	infinity := int64(1)
	for _, saving := range savings {
		infinity += max(0, saving)
	}
	for g, saving := range savings {
		if saving > 0 {
			flow.add(source, g, saving)
		} else if saving < 0 {
			flow.add(g, sink, -saving)
		}
		for _, leaf := range requirements[g] {
			flow.add(g, len(savings)+leaf, infinity)
		}
	}
	for leaf, price := range prices {
		flow.add(len(savings)+leaf, sink, price)
	}
	return flow.cut(source, sink)[:len(savings)]
}

func df12Adaptive(groups [][]*df12Piece) ([][]*df12Piece, int) {
	canonical := make(map[[32]byte]*df12Piece)
	for _, history := range groups {
		for _, p := range history {
			if old := canonical[p.digest]; old == nil || bytes.Compare(p.record[:], old.record[:]) < 0 {
				canonical[p.digest] = p
			}
		}
	}
	nodes := make(map[[32]byte]int, len(canonical))
	leaves := make(map[[32]byte]int)
	var savings, prices []int64
	var requirements [][]int
	price := func(data []byte) int64 { return packPriceLen(data) + packRecordBytes }
	for _, history := range groups {
		for _, p := range history {
			p = canonical[p.digest]
			i, found := nodes[p.digest]
			if !found {
				i = len(savings)
				nodes[p.digest] = i
				savings = append(savings, price(p.body)-price(p.wire))
				deps := make([]int, 0, len(p.children))
				for _, child := range p.children {
					j, ok := leaves[child.record]
					if !ok {
						j = len(prices)
						leaves[child.record] = j
						prices = append(prices, price(child.body))
					}
					deps = append(deps, j)
				}
				requirements = append(requirements, deps)
			}
			// An unframed derived member carries an extra child SHA and
			// two zero framing varints in the uncompressed root.
			savings[i] -= 34
		}
	}
	// A raw coarse node that also appears as a fine leaf is kept raw:
	// its storage cost is then sunk for all splits requiring that leaf.
	for id, i := range nodes {
		if j, shared := leaves[id]; shared {
			savings[i] = 0
			prices[j] = 0
		}
	}
	selected := df12Select(savings, prices, requirements)
	used := 0
	out := make([][]*df12Piece, len(groups))
	for i, g := range groups {
		for _, p := range g {
			if selected[nodes[p.digest]] {
				out[i] = append(out[i], canonical[p.digest])
				used++
			} else {
				out[i] = append(out[i], df12Leaf(p.body))
			}
		}
	}
	return out, used
}

func df12Candidate(man manifestV1, raw []byte, pieces []*df12Piece) (*compiledAuthCandidate, error) {
	root, err := df12Join(raw, pieces)
	if err != nil {
		return nil, err
	}
	if man.ObjectSHA256 != fmt.Sprintf("%x", root.digest) || man.TotalLength != int64(len(raw)) {
		return nil, errRepMismatch
	}
	c := &compiledAuthCandidate{
		root:    &repRoot{ManifestUUID: man.ManifestUUID, ObjSHA: root.digest, ObjSize: man.TotalLength, Rep: root.record},
		records: make(map[[32]byte][]byte), kind: repKindConcat,
	}
	var visit func(*df12Piece)
	visit = func(p *df12Piece) {
		if _, ok := c.records[p.record]; ok {
			return
		}
		if p.wire == nil {
			c.records[p.record] = p.body
			return
		}
		c.records[p.record] = p.wire
		for _, child := range p.children {
			visit(child)
		}
	}
	visit(root)
	return c, nil
}

func TestDF12ClosureOracle(t *testing.T) {
	r := rand.New(rand.NewPCG(88161, 15))
	for trial := range 500 {
		savings := make([]int64, 1+r.IntN(8))
		prices := make([]int64, 1+r.IntN(8))
		deps := make([][]int, len(savings))
		for g := range savings {
			savings[g] = int64(r.IntN(80) - 20)
			for l := range prices {
				if r.IntN(3) == 0 {
					deps[g] = append(deps[g], l)
				}
			}
		}
		for l := range prices {
			prices[l] = int64(r.IntN(35))
		}
		value := func(bits int) int64 {
			var v int64
			counted := make([]bool, len(prices))
			for g, save := range savings {
				if bits&(1<<g) != 0 {
					v += save
					for _, l := range deps[g] {
						if !counted[l] {
							v -= prices[l]
							counted[l] = true
						}
					}
				}
			}
			return v
		}
		var selection int
		for g, chosen := range df12Select(savings, prices, deps) {
			if chosen {
				selection |= 1 << g
			}
		}
		var best int64
		for mask := range 1 << len(savings) {
			best = max(best, value(mask))
		}
		if got := value(selection); got != best {
			t.Fatalf("trial %d closure value %d, exhaustive value %d", trial, got, best)
		}
	}
}

func TestDF12LandmarkNeighborhood(t *testing.T) {
	r := rand.New(rand.NewPCG(81, 156))
	for trial := range 120 {
		size, radius := 32+r.IntN(500), 1+r.IntN(27)
		ranks := make([]uint64, size)
		for i := range ranks {
			ranks[i] = uint64(r.IntN(29))
		}
		cuts := []int{0}
		for mid := radius; mid < size-radius; mid++ {
			minimum := mid - radius
			for i := minimum + 1; i <= mid+radius; i++ {
				if ranks[i] <= ranks[minimum] {
					minimum = i
				}
			}
			if minimum == mid {
				cuts = append(cuts, mid)
			}
		}
		cuts = append(cuts, size)
		if got := df12Landmarks(size, radius, size, func(i int) uint64 { return ranks[i] }); !slices.Equal(got, cuts) {
			t.Fatalf("trial %d got %v, want %v", trial, got, cuts)
		}
	}
	for n := 1; n < 120; n++ {
		cuts := df12Landmarks(n, 7, 19, func(i int) uint64 { return uint64(i) })
		for i := 1; i < len(cuts); i++ {
			if gap := cuts[i] - cuts[i-1]; gap < 1 || gap > 19 {
				t.Fatalf("monotone forced cut gap %d, size %d", gap, n)
			}
		}
	}
}

func df12Install(t *testing.T, ctx context.Context, l *authLab, family, lane string, objects []df0Object) {
	t.Helper()
	radius, layers := 2048, 2
	if lane == "fine-small" {
		radius = 512
	}
	start, ioStart := fb13CPU(), satCounterFile("/proc/self/io")
	var profiles [][]*df12Piece
	leafCount, nodeCount := 0, 0
	islands := lane == "islands" || lane == "islands-tree"
	if islands {
		var err error
		profiles, err = df12Islands(ctx, objects, lane == "islands-tree")
		mustOK(t, err)
		for _, p := range profiles {
			nodeCount += len(p)
		}
	}
	for _, o := range objects {
		if islands {
			break
		}
		levels, err := df12Build(ctx, o.raw, radius, layers, lane == "fixed-tree")
		mustOK(t, err)
		leafCount += len(levels[0])
		at := 0
		switch lane {
		case "fine", "fine-small":
		case "coarse", "adaptive":
			at = min(1, len(levels)-1)
		case "fixed-tree", "local-tree":
			at = len(levels) - 1
		default:
			t.Fatal("unexpected tree lane")
		}
		pieces := levels[at]
		if lane == "coarse" {
			pieces = make([]*df12Piece, len(levels[at]))
			for i, p := range levels[at] {
				pieces[i] = df12Leaf(p.body)
			}
		}
		nodeCount += len(pieces)
		profiles = append(profiles, pieces)
	}
	var selected int
	if lane == "adaptive" {
		profiles, selected = df12Adaptive(profiles)
	}
	var candidates []*compiledAuthCandidate
	unique := make(map[[32]byte][]byte)
	for i, o := range objects {
		var man manifestV1
		if l == nil {
			man = manifestV1{ManifestUUID: "inventory", ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(o.raw)), TotalLength: int64(len(o.raw))}
		} else {
			man = l.man(o.key)
		}
		c, err := df12Candidate(man, o.raw, profiles[i])
		mustOK(t, err)
		candidates = append(candidates, c)
		for id, data := range c.records {
			unique[id] = data
		}
	}
	var logical int
	for _, data := range unique {
		logical += len(data)
	}
	df0Log(t, "DF12_COMPILE", map[string]any{"family": family, "lane": lane, "cpu_ns": (fb13CPU() - start).Nanoseconds(), "leaves": leafCount,
		"root_members": nodeCount, "selected_occurrences": selected, "unique_records": len(unique), "logical_record_bytes": logical})
	if l == nil {
		df12Inventory(t, family, lane, profiles, candidates)
		return
	}
	recs, stage, err := df9StageProve(ctx, l, candidates)
	mustOK(t, err)
	for _, rec := range recs {
		mustOK(t, l.s.authPublish(rec))
	}
	df0Log(t, "DF12_STAGE", map[string]any{"family": family, "lane": lane, "stage_ns": stage.StageCPU.Nanoseconds(),
		"proof_ns": stage.ProofCPU.Nanoseconds(), "stage_io": stage.StageIO, "proof_io": stage.ProofIO,
		"through_publication_io": satDiff(ioStart, satCounterFile("/proc/self/io"))})
}

func df12Inventory(t *testing.T, family, lane string, profiles [][]*df12Piece, candidates []*compiledAuthCandidate) {
	known := make(map[[32]byte]bool)
	leaves, recipe, prices := 0, 0, int64(0)
	add := func(id [32]byte, wire []byte, structure bool) bool {
		if known[id] {
			return false
		}
		known[id] = true
		if structure {
			recipe += len(wire)
		} else {
			leaves += len(wire)
		}
		prices += packPriceLen(wire) + packRecordBytes
		return true
	}
	var walk func(*df12Piece)
	walk = func(p *df12Piece) {
		if p.wire == nil {
			add(p.record, p.body, false)
		} else if add(p.record, p.wire, true) {
			for _, child := range p.children {
				walk(child)
			}
		}
	}
	for i, history := range profiles {
		root := candidates[i].root.Rep
		add(root, candidates[i].records[root], true)
		for _, p := range history {
			walk(p)
		}
		df0Log(t, "DF12_INVENTORY", map[string]any{"family": family, "lane": lane, "prefix": i + 1, "unique_payload": leaves,
			"unique_recipe": recipe, "unique_records": len(known), "independent_record_price": prices})
	}
}

func df12Inputs(t *testing.T, root string, names []string) []df0Object {
	t.Helper()
	inputs := make([]df0Object, 0, len(names))
	for i, name := range names {
		raw, err := os.ReadFile(filepath.Join(root, name))
		mustOK(t, err)
		df0Log(t, "DF12_INPUT", map[string]any{"name": name, "bytes": len(raw), "sha256": fmt.Sprintf("%x", sha256.Sum256(raw))})
		inputs = append(inputs, df0Object{key: fmt.Sprintf("version/%02d", i), raw: raw})
	}
	return inputs
}

func df12Native(t *testing.T, family string, objects []df0Object, lanes []string) {
	t.Helper()
	for _, lane := range lanes {
		t.Run(lane, func(t *testing.T) {
			mode := lane
			var install func(context.Context, *authLab)
			switch lane {
			case "archive":
				t.Setenv("ZEROS3_ARCHIVE_BUCKET_REPLAY", "1")
				t.Setenv("ZEROS3_ARCHIVE_EXPLICIT_HEADERS", "1")
				t.Setenv("ZEROS3_GZIP_SEQUENTIAL", "1")
			case "cdc":
			case "mixed":
				mode = "custom-detached"
				install = func(_ context.Context, l *authLab) {
					df3OptimizeWithin(t, l, family, lane, "visible", df3Policy("joint-read"), 3*time.Minute)
				}
			case "delta":
				mode = "custom-detached"
				install = func(_ context.Context, l *authLab) {
					p := df3Policy("archive-joint-read")
					p.AuthPolicy.AllowRep, p.AuthPolicy.CodecReplay = false, false
					p.Canonical, p.Splice, p.Executables, p.SparseFiles = false, false, false, false
					df3OptimizeWithin(t, l, family, lane, "visible", p, 3*time.Minute)
				}
			default:
				mode = "custom-detached"
				t.Setenv("ZEROS3_CONCAT_TREE_RANGES", "1")
				install = func(ctx context.Context, l *authLab) { df12Install(t, ctx, l, family, lane, objects) }
			}
			t.Setenv("ZEROS3_DF8_HEAP", "1")
			if os.Getenv("ZEROS3_DF12_CONFIRM") != "" {
				t.Setenv("ZEROS3_DF9_READ_TRACE", "1")
				if slices.Contains([]string{"cdc", "delta", "mixed", "archive", "local-tree", "adaptive", "islands"}, lane) {
					t.Setenv("ZEROS3_DF8_ISOLATE_COLD", "1")
				}
			}
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			memStart := m.HeapAlloc
			stop, peak := make(chan struct{}), make(chan uint64, 1)
			go df4HeapPeak(stop, peak)
			defer func() {
				close(stop)
				df0Log(t, "DF12_PEAK", map[string]any{"family": family, "lane": lane, "heap_start": memStart, "heap_peak": <-peak})
			}()
			start := time.Now()
			df8NativeHistoryWithMode(t, family, lane, mode, objects, install)
			df0Log(t, "DF12_LANE", map[string]any{"family": family, "lane": lane, "elapsed_ns": time.Since(start).Nanoseconds()})
		})
	}
}

func df12Generated() map[string][]df0Object {
	r := rand.New(rand.NewPCG(281, 29))
	base := make([]byte, 512<<10)
	for i := range base {
		base[i] = byte(r.Uint32())
	}
	moved := slices.Concat(base[180111:348657], base[:180111], base[348657:])
	edited := slices.Concat(base[:50777], []byte("an insertion with a non-page phase"), base[50890:318007], []byte("replacement"), base[318019:])
	unrelated := make([]byte, len(base))
	for i := range unrelated {
		unrelated[i] = byte(r.Uint32())
	}
	repeatA := make([]byte, len(base))
	for i := range repeatA {
		repeatA[i] = byte(i % 17)
	}
	repeatB := slices.Concat(repeatA[:241111], []byte{12, 13, 121, 11}, repeatA[241111:])
	asHistory := func(values ...[]byte) []df0Object {
		history := make([]df0Object, 0, len(values))
		for i, raw := range values {
			history = append(history, df0Object{key: fmt.Sprintf("version/%02d", i), raw: raw})
		}
		return history
	}
	return map[string][]df0Object{
		"synthetic-edit-move": asHistory(base, edited, moved),
		"synthetic-unrelated": asHistory(base, unrelated),
		"synthetic-periodic":  asHistory(repeatA, repeatB),
	}
}

func TestDF12Development(t *testing.T) {
	root := os.Getenv("ZEROS3_DF12_DEVELOPMENT")
	if root == "" {
		t.Skip("set ZEROS3_DF12_DEVELOPMENT to the extracted Lua source tar pins")
	}
	lanes := []string{"cdc", "delta", "mixed", "fine", "fine-small", "coarse", "fixed-tree", "local-tree", "adaptive", "islands", "islands-tree"}
	t.Run("lua-tar", func(t *testing.T) {
		objects := df12Inputs(t, root, []string{"lua-5.4.6.tar", "lua-5.4.7.tar", "lua-5.4.8.tar"})
		df12Native(t, "lua-tar", objects, lanes)
	})
	controls := df12Generated()
	for _, name := range []string{"synthetic-edit-move", "synthetic-unrelated", "synthetic-periodic"} {
		t.Run(name, func(t *testing.T) { df12Native(t, name, controls[name], lanes) })
	}
}

// df12Island identifies equal bytes in the pivot and target. Seed hashes
// only propose matches. Extension and selection use exact bytes.
type df12Island struct {
	pivot, target, size int
}

const (
	df12IslandSeed = 32
	df12IslandMin  = 1024
	df12IslandMax  = 128 << 10
)

func df12SeedPositions(raw []byte) []int {
	positions := df12ByteEnds(raw, 128)
	return positions[:len(positions)-1]
}

func df12Extend(a, b []byte) int {
	n := min(len(a), len(b))
	i := 0
	for ; i+4096 <= n && bytes.Equal(a[i:i+4096], b[i:i+4096]); i += 4096 {
	}
	for i < n && a[i] == b[i] {
		i++
	}
	return i
}

func df12MatchIslands(ctx context.Context, pivot, target []byte, bySeed map[[32]byte][]int) ([]df12Island, error) {
	var result []df12Island
	cursor := 0
	for i, at := range df12SeedPositions(target) {
		if i%1024 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if at < cursor || at+df12IslandSeed > len(target) {
			continue
		}
		key := sha256.Sum256(target[at : at+df12IslandSeed])
		best := df12Island{}
		for _, p := range bySeed[key] {
			right := df12Extend(pivot[p:], target[at:])
			if right < df12IslandSeed {
				continue
			}
			left := 0
			for limit := min(p, at-cursor); left < limit && pivot[p-left-1] == target[at-left-1]; left++ {
			}
			size := right + left
			if size > best.size {
				best = df12Island{p - left, at - left, size}
			}
		}
		if best.size >= df12IslandMin {
			result = append(result, best)
			cursor = best.target + best.size
		}
	}
	return result, nil
}

func df12Islands(ctx context.Context, objects []df0Object, tree bool) ([][]*df12Piece, error) {
	if len(objects) < 2 || len(objects) > 8 {
		return nil, errRepLimit
	}
	for _, o := range objects {
		if len(o.raw) == 0 || len(o.raw) > 32<<20 {
			return nil, errRepLimit
		}
	}
	pivot := objects[0].raw
	bySeed := make(map[[32]byte][]int)
	for _, at := range df12SeedPositions(pivot) {
		if at+df12IslandSeed <= len(pivot) {
			key := sha256.Sum256(pivot[at : at+df12IslandSeed])
			if len(bySeed[key]) < 4 {
				bySeed[key] = append(bySeed[key], at)
			}
		}
	}
	histories := make([][]df12Island, len(objects))
	cuts := []int{0, len(pivot)}
	for i, o := range objects[1:] {
		matches, err := df12MatchIslands(ctx, pivot, o.raw, bySeed)
		if err != nil {
			return nil, err
		}
		histories[i+1] = matches
		for _, match := range matches {
			cuts = append(cuts, match.pivot, match.pivot+match.size)
		}
	}
	slices.Sort(cuts)
	cuts = slices.Compact(cuts)
	var pivotLeaves []*df12Piece
	positions := make(map[int]int, len(cuts))
	for i := 1; i < len(cuts); i++ {
		pos, end := cuts[i-1], cuts[i]
		positions[pos] = len(pivotLeaves)
		for pos < end {
			next := min(end, pos+df12IslandMax)
			pivotLeaves = append(pivotLeaves, df12Leaf(pivot[pos:next]))
			pos = next
		}
	}
	positions[len(pivot)] = len(pivotLeaves)
	out := make([][]*df12Piece, len(objects))
	out[0] = pivotLeaves
	nodeAt := make(map[int]*df12Piece)
	addGap := func(pieces []*df12Piece, gap []byte) []*df12Piece {
		if len(gap) == 0 {
			return pieces
		}
		ends := df12ByteEnds(gap, 2048)
		for i := 1; i < len(ends); i++ {
			pieces = append(pieces, df12Leaf(gap[ends[i-1]:ends[i]]))
		}
		return pieces
	}
	for i, matches := range histories[1:] {
		raw := objects[i+1].raw
		var pieces []*df12Piece
		cursor := 0
		for _, match := range matches {
			pieces = addGap(pieces, raw[cursor:match.target])
			a, b := positions[match.pivot], positions[match.pivot+match.size]
			if a >= b || !bytes.Equal(raw[match.target:match.target+match.size], pivot[match.pivot:match.pivot+match.size]) {
				return nil, errRepMismatch
			}
			group := pivotLeaves[a:b]
			if tree && len(group) >= 2 && len(group) <= 24 {
				node, err := df12Join(pivot[match.pivot:match.pivot+match.size], group)
				if err != nil {
					return nil, err
				}
				pieces = append(pieces, node)
				if old := nodeAt[a]; old == nil || len(old.children) < len(node.children) {
					nodeAt[a] = node
				}
			} else {
				pieces = append(pieces, group...)
			}
			cursor = match.target + match.size
		}
		out[i+1] = addGap(pieces, raw[cursor:])
	}
	if tree {
		out[0] = nil
		for i := 0; i < len(pivotLeaves); {
			if node := nodeAt[i]; node != nil {
				out[0] = append(out[0], node)
				i += len(node.children)
			} else {
				out[0] = append(out[0], pivotLeaves[i])
				i++
			}
		}
	}
	return out, nil
}

func TestDF12Confirmation(t *testing.T) {
	root := os.Getenv("ZEROS3_DF12_CONFIRM")
	if root == "" {
		t.Skip("set ZEROS3_DF12_CONFIRM to a verified public fixture checkout")
	}
	t.Setenv("ZEROS3_WINDOW_CACHE_MIB", "0")
	t.Setenv("ZEROS3_ARCHIVE_WORK_PRICE", "")
	wide := []string{"cdc", "delta", "mixed", "fine", "fine-small", "coarse", "fixed-tree", "local-tree", "adaptive", "islands", "islands-tree"}
	compact := []string{"cdc", "delta", "archive", "mixed", "fine", "local-tree", "adaptive", "islands"}
	series := []struct {
		family string
		names  []string
		lanes  []string
	}{
		{"m4-tar", []string{"m4-1.4.18.tar", "m4-1.4.19.tar", "m4-1.4.20.tar"}, wide},
		{"busybox-elf", []string{"busybox-1.30.1.elf", "busybox-1.35.0.elf", "busybox-1.37.0.elf"}, wide},
		{"mdn-json", []string{"mdn-5.5.0.json", "mdn-5.6.0.json", "mdn-5.7.0.json"}, wide},
		{"m4-gzip", []string{"m4-1.4.18.tar.gz", "m4-1.4.19.tar.gz", "m4-1.4.20.tar.gz"}, compact},
	}
	reverse := os.Getenv("ZEROS3_DF12_REVERSE") == "1"
	if reverse {
		slices.Reverse(series)
	}
	for _, panel := range series {
		t.Run(panel.family, func(t *testing.T) {
			objects := df12Inputs(t, root, panel.names)
			df12SignedIngress(t, panel.family, objects)
			lanes := slices.Clone(panel.lanes)
			if reverse {
				slices.Reverse(lanes)
			}
			df12Native(t, panel.family, objects, lanes)
		})
	}
}

func TestDF12CatalogInventory(t *testing.T) {
	root := os.Getenv("ZEROS3_DF12_CONFIRM")
	if root == "" {
		t.Skip("set ZEROS3_DF12_CONFIRM to a verified public fixture checkout")
	}
	for _, panel := range []struct {
		family string
		names  []string
	}{
		{"m4-tar", []string{"m4-1.4.18.tar", "m4-1.4.19.tar", "m4-1.4.20.tar"}},
		{"busybox-elf", []string{"busybox-1.30.1.elf", "busybox-1.35.0.elf", "busybox-1.37.0.elf"}},
		{"mdn-json", []string{"mdn-5.5.0.json", "mdn-5.6.0.json", "mdn-5.7.0.json"}},
	} {
		t.Run(panel.family, func(t *testing.T) {
			objects := df12Inputs(t, root, panel.names)
			for _, lane := range []string{"fine", "coarse", "local-tree", "adaptive", "islands", "islands-tree"} {
				df12Install(t, t.Context(), nil, panel.family, lane, objects)
			}
		})
	}
}

func df12SignedIngress(t *testing.T, family string, objects []df0Object) *authLab {
	t.Helper()
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	mustOK(t, l.s.ensureFeature(agFeature))
	srv, signer := newTestServerAndSignerFor(t, l.s)
	server := httptest.NewServer(srv)
	defer server.Close()
	for _, o := range objects {
		start, cpu, ioStart := time.Now(), fb13CPU(), satCounterFile("/proc/self/io")
		resp := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodPut, "/b/"+o.key, o.raw, nil)
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		mustOK(t, err)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("signed PUT %s returned %d: %s", o.key, resp.StatusCode, body)
		}
		l.want[o.key] = o.raw
		df0Log(t, "DF12_SIGNED_PUT", map[string]any{"family": family, "key": o.key, "bytes": len(o.raw),
			"wall_ns": time.Since(start).Nanoseconds(), "cpu_ns": (fb13CPU() - cpu).Nanoseconds(),
			"io": satDiff(ioStart, satCounterFile("/proc/self/io"))})
	}
	return l
}

func TestDF12TreeRangeDisjointDamage(t *testing.T) {
	source := newRepMem()
	left, right := []byte("left as it was stored"), []byte("right subtree must be skipped")
	child := func(data []byte) (tree, leaf [32]byte) {
		tree, _ = source.concatOf(data)
		return tree, sha256.Sum256(data)
	}
	lt, ll := child(left)
	rt, rl := child(right)
	root := source.putRep(&repObject{Kind: repKindConcat, Size: int64(len(left) + len(right)), Members: []repMember{
		{Role: repDerived, Child: lt, SHA: ll, Size: int64(len(left))},
		{Role: repDerived, Child: rt, SHA: rl, Size: int64(len(right))},
	}})
	env := &repEnv{Src: source}
	call, err := env.open(root)
	mustOK(t, err)
	delete(source.objs, rt)
	read, err := concatTreeRangeReader(call, 1, 4)
	mustOK(t, err)
	var dest bytes.Buffer
	mustOK(t, read(&dest))
	if !bytes.Equal(dest.Bytes(), left[1:5]) || source.seen[rt] || source.seen[rl] {
		t.Fatalf("the disjoint range read the wrong subtree or data: %q", dest.Bytes())
	}
	if _, err := concatTreeRangeReader(call, int64(len(left)-1), 2); !errors.Is(err, errRepMissing) {
		t.Fatalf("crossing the missing branch got %v", err)
	}
	source.objs[ll][0] ^= 1
	read, err = concatTreeRangeReader(call, 1, 4)
	mustOK(t, err)
	dest.Reset()
	if err := read(&dest); !errors.Is(err, errRepMismatch) || dest.Len() != 0 {
		t.Fatalf("damaged leaf produced %d unverified bytes, error %v", dest.Len(), err)
	}
}

func TestDF12NativeTreeClosure(t *testing.T) {
	g1CDCSpecific(t, "hook") // DF39: the fixture publishes or enumerates its own body records; the hook's record of the same content (or its private base pin) conflicts
	t.Setenv("ZEROS3_CONCAT_TREE_RANGES", "1")
	objects := df12Generated()["synthetic-edit-move"]
	l := df12SignedIngress(t, "qualification", objects)
	last := objects[len(objects)-1]
	df12Install(t, t.Context(), l, "qualification", "local-tree", objects)
	_, err := l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
	mustOK(t, err)
	l.offline(func() {})
	rec, err := l.s.authLoad(sha256.Sum256(last.raw))
	mustOK(t, err)
	if rec == nil || len(rec.Bases) != 0 || rec.Form != authFormRep {
		t.Fatal("expected a detached native concat authority")
	}
	cl, err := l.s.repClosureOf(rec.Root)
	mustOK(t, err)
	var victim [32]byte
	for _, item := range cl.logic {
		if item.rep && item.id != rec.Root.Rep {
			victim = item.id
			break
		}
	}
	if victim == ([32]byte{}) {
		t.Fatal("fixture lacks a derived node")
	}
	var exported bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosure(rec.SHA, &exported))
	d := df12SignedIngress(t, "transfer", objects[len(objects)-1:])
	mustOK(t, d.s.ImportAuthorityClosure(bytes.NewReader(exported.Bytes())))
	_, err = d.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
	mustOK(t, err)
	d.offline(func() {})
	d.verifyOK("native transferred tree")
	df10Signed(t, d, []df0Object{last}, df10ClassTrace([]df0Object{last}, "range4", 5, false), 1, true)
	_, peer := fb16TestServer(t, l, "df12-tree-repair", true, false)
	peer.Key = last.key
	corruptChunkAnyLayout(t, d.s, victim)
	d.offline(func() {})
	status, err := d.s.Verify(true)
	mustOK(t, err)
	if status.OK() {
		t.Fatal("verification missed the damaged grammar record")
	}
	stats, err := d.s.repairFromPeer(repairConfig{Peer: peer, Out: io.Discard, Workers: 1, ExactAuthority: true})
	mustOK(t, err)
	d.offline(func() {})
	d.verifyOK("repaired native tree after reopen")
	d.exact("transferred and repaired document identity")
	df0Log(t, "DF12_CLOSURE", map[string]any{"export_bytes": exported.Len(), "records": len(cl.logic),
		"repaired": stats.Repaired, "object_repairs": stats.ObjectsRepaired, "post_verify_ok": stats.PostRepairOK})
}

// TestDF12RangePathCost compares the existing authority fallback and the
// exact indexed-by-length descent on the same committed trees.
func TestDF12RangePathCost(t *testing.T) {
	root := os.Getenv("ZEROS3_DF12_DEVELOPMENT")
	if root == "" {
		t.Skip("set ZEROS3_DF12_DEVELOPMENT to the extracted Lua source tar pins")
	}
	t.Setenv("ZEROS3_WINDOW_CACHE_MIB", "0")
	objects := df12Inputs(t, root, []string{"lua-5.4.6.tar", "lua-5.4.7.tar", "lua-5.4.8.tar"})
	l := df12SignedIngress(t, "lua-tar-range-path", objects)
	df12Install(t, t.Context(), l, "lua-tar-range-path", "local-tree", objects)
	_, err := l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
	mustOK(t, err)
	for _, kind := range []string{"range4", "range64"} {
		for round, enable := range []string{"0", "1", "1", "0"} {
			t.Setenv("ZEROS3_CONCAT_TREE_RANGES", enable)
			l.offline(func() {})
			df10WarmFiles(t, l.dir)
			runtime.GC()
			row := df10Signed(t, l, objects, df10ClassTrace(objects, kind, 32, false), 1, true)
			row["family"], row["class"], row["subtree_descent"], row["round"] = "lua-tar", kind, enable, round
			df0Log(t, "DF12_RANGE_PATH", row)
		}
	}
}
