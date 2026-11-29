//go:build linux

package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
)

type df7Component struct {
	id    [32]byte
	bytes int64
}

type df7Anchor struct {
	data       []byte
	layout     *ncNumcoreLayout
	id         [32]byte
	components []df7Component
	eligible   []bool
}

type df7Choice struct {
	name       string
	program    []byte
	root       *repRoot
	repData    map[[32]byte][]byte
	base       int
	anchor     *df7Anchor
	components []df7Component
	metadata   int64
}

func df7ComponentPrice(data []byte) df7Component {
	return df7Component{
		id:    sha256.Sum256(data),
		bytes: packPriceLen(data) + packRecordHeaderSize + packIndexEntrySize,
	}
}

func df7PiecePrices(data []byte) []df7Component {
	var parts []df7Component
	start := 0
	for _, end := range authPieceEnds(data) {
		parts = append(parts, df7ComponentPrice(data[start:end]))
		start = end
	}
	return parts
}

// Mask only the stored basis. The original model weights are always
// reconstructed bit for bit by the existing native numeric decoder.
func df7MaskedAnchor(t *testing.T, raw []byte, lay *ncNumcoreLayout, retain int) *df7Anchor {
	t.Helper()
	masked, err := numericPrefixAnchor(t.Context(), raw, lay, retain, nil)
	mustOK(t, err)
	return &df7Anchor{data: masked, id: sha256.Sum256(masked), components: df7PiecePrices(masked), layout: lay}
}

func df7NumericProgram(t *testing.T, ctx context.Context, raw []byte, lay *ncNumcoreLayout, anchor *df7Anchor) ([]byte, bool) {
	t.Helper()
	var bases []ncNumcoreBaseIn
	var candidates func(i int) []ncNumcoreCand
	if anchor != nil {
		bases = []ncNumcoreBaseIn{{
			ID: ncNumcoreID(anchor.id), Len: int64(len(anchor.data)),
			Src: ncNumcoreRawSource{R: bytes.NewReader(anchor.data), L: anchor.layout},
		}}
		candidates = func(i int) []ncNumcoreCand {
			if i >= len(anchor.layout.T) || anchor.eligible != nil && !anchor.eligible[i] {
				return nil
			}
			a, b := lay.T[i], anchor.layout.T[i]
			if a.Name != b.Name || a.DT != b.DT || a.Len != b.Len || a.Cols != b.Cols {
				return nil
			}
			return []ncNumcoreCand{{Slot: 0, TIdx: i}}
		}
	}
	var buf bytes.Buffer
	s, err := ncNumcoreEncode(ctx, &buf, bytes.NewReader(raw), lay, bases, candidates, nil,
		ncNumcoreEncOpts{Workers: 2, Window: 16 << 10, Exhaustive: true})
	mustOK(t, err)
	if anchor == nil {
		return buf.Bytes(), true
	}
	// A table entry without any references still pins the base. Exclude
	// these dominated programs before accounting for the graph.
	return buf.Bytes(), s.GapDepth > 0 || s.ModeCount[ncNumcoreMPred]+s.ModeCount[ncNumcoreMCopy] > 0
}

func df7TensorPayloads(t *testing.T, program []byte) []int64 {
	t.Helper()
	obj, err := ncNumcoreOpenObject(bytes.NewReader(program), int64(len(program)))
	mustOK(t, err)
	costs := make([]int64, len(obj.T))
	for i, tensor := range obj.T {
		off := tensor.pOff
		for _, window := range tensor.W {
			costs[i] += packPriceLen(program[off : off+window.PLen])
			off += window.PLen
		}
	}
	return costs
}

// Nominate regions whose actual native payload reduction over the
// supplied retention set pays for the region's own packed basis. The
// complete candidate still goes through deduplicated closure pricing.
func df7SelectAnchorRegions(t *testing.T, anchor *df7Anchor, gains []int64) *df7Anchor {
	t.Helper()
	regionMask := make([]bool, len(gains))
	useful := 0
	for i, tensor := range anchor.layout.T {
		region := anchor.data[tensor.Off : tensor.Off+tensor.Len]
		if gains[i] > packPriceLen(region) {
			regionMask[i] = true
			useful++
		}
	}
	if useful == 0 || useful == len(gains) {
		return nil
	}
	masked, err := numericPrefixAnchor(t.Context(), anchor.data, anchor.layout, 4, regionMask)
	mustOK(t, err)
	return &df7Anchor{data: masked, id: sha256.Sum256(masked), components: df7PiecePrices(masked), layout: anchor.layout, eligible: regionMask}
}

func df7Catalog(t *testing.T, ctx context.Context, l *authLab, inputs []df0Object) [][]df7Choice {
	t.Helper()
	type version struct {
		full       *df7Anchor
		masked     []*df7Anchor
		directCost []int64
	}
	history := make([]version, len(inputs))
	catalog := make([][]df7Choice, len(inputs))
	for i, input := range inputs {
		lay, err := authZN7Layout(bytes.NewReader(input.raw), int64(len(input.raw)))
		mustOK(t, err)
		v := &history[i]
		v.full = &df7Anchor{data: input.raw, id: sha256.Sum256(input.raw), layout: lay}
		direct, _ := df7NumericProgram(t, ctx, input.raw, lay, nil)
		v.directCost = df7TensorPayloads(t, direct)
		for keep := range 3 {
			v.masked = append(v.masked, df7MaskedAnchor(t, input.raw, lay, keep))
		}
		raw := df7Choice{name: "cdc", base: -1}
		var off int
		for _, chunk := range l.man(input.key).Chunks {
			end := off + int(chunk.Length)
			raw.components = append(raw.components, df7ComponentPrice(input.raw[off:end]))
			off = end
		}
		if off != len(input.raw) {
			t.Fatal("CDC layout does not cover input")
		}
		catalog[i] = append(catalog[i], raw)
		add := func(name string, base int, anchor *df7Anchor, retainAsAux bool) {
			program, useful := df7NumericProgram(t, ctx, input.raw, lay, anchor)
			if !useful {
				return
			}
			pick := df7Choice{name: name, program: program, base: base, components: df7PiecePrices(program)}
			pick.metadata = 128 + 36*int64(len(pick.components))
			if anchor != nil {
				pick.metadata += 40
			}
			if retainAsAux {
				pick.anchor = anchor
			}
			catalog[i] = append(catalog[i], pick)
		}
		mem := make(map[[32]byte][]byte)
		root, _, err := l.s.repConstructMem(l.man(input.key), bytes.NewReader(input.raw), nil, 0, true, mem)
		mustOK(t, err)
		cl, err := l.s.repClosureMem(root, mem)
		mustOK(t, err)
		repr := df7Choice{name: "archive-direct", base: -1, root: root, repData: mem}
		for _, ref := range cl.chunks {
			id, err := decodeHexSHA256(ref.SHA256)
			mustOK(t, err)
			data, ok := mem[id]
			if !ok {
				data, err = l.s.casRead(id)
				mustOK(t, err)
			}
			repr.components = append(repr.components, df7ComponentPrice(data))
		}
		rec := &authRecord{SHA: root.ObjSHA, Size: root.ObjSize, Gen: 1, Form: authFormRep, Root: root}
		wire, err := rec.marshal()
		mustOK(t, err)
		repr.metadata = int64(len(wire)) + 64
		catalog[i] = append(catalog[i], repr)
		for j := range i {
			add(fmt.Sprintf("full-%d", j), j, history[j].full, false)
			for keep, basis := range history[j].masked {
				add(fmt.Sprintf("partial-%d-q%d", j, keep), -1, basis, true)
			}
		}
	}
	for j, version := range history[:len(history)-1] {
		basis := version.masked[0]
		benefits := make([][]int64, len(inputs))
		cohort := make([]int64, len(version.full.layout.T))
		for i := j + 1; i < len(inputs); i++ {
			target := inputs[i]
			lay := history[i].full.layout
			program, _ := df7NumericProgram(t, ctx, target.raw, lay, basis)
			parts := df7TensorPayloads(t, program)
			benefits[i] = make([]int64, len(parts))
			for k, price := range parts {
				gain := max(0, history[i].directCost[k]-price)
				cohort[k] += gain
				benefits[i][k] = gain
			}
		}
		for i := j + 1; i < len(inputs); i++ {
			for _, scope := range []struct {
				name  string
				gains []int64
			}{{"cohort", cohort}, {"alone", benefits[i]}} {
				thin := df7SelectAnchorRegions(t, basis, scope.gains)
				if thin == nil {
					continue
				}
				part, useful := df7NumericProgram(t, ctx, inputs[i].raw, history[i].full.layout, thin)
				if !useful {
					continue
				}
				cost := df7PiecePrices(part)
				candidate := df7Choice{name: fmt.Sprintf("partial-%d-%s", j, scope.name),
					program: part, base: -1, anchor: thin, components: cost, metadata: 168 + 36*int64(len(cost))}
				catalog[i] = append(catalog[i], candidate)
			}
		}
	}
	return catalog
}

type df7Solution struct {
	selected []int
	cost     int64
	reach    []bool
	maxDepth int
}

func df7Price(catalog [][]df7Choice, picks, roots []int, maxDepth int) df7Solution {
	seen := make(map[[32]byte]bool)
	anchors := make(map[[32]byte]bool)
	reach := make([]bool, len(picks))
	pinCharged := make([]bool, len(picks))
	depth := make([]int, len(picks))
	var store, meta int64
	add := func(parts []df7Component) {
		for _, p := range parts {
			if !seen[p.id] {
				seen[p.id] = true
				store += p.bytes
			}
		}
	}
	var visit func(int) int
	visit = func(i int) int {
		if reach[i] {
			return depth[i]
		}
		reach[i] = true
		c := catalog[i][picks[i]]
		add(c.components)
		meta += c.metadata
		if c.anchor != nil {
			depth[i] = 1
			if !anchors[c.anchor.id] {
				anchors[c.anchor.id] = true
				add(c.anchor.components)
				meta += 128 + 36*int64(len(c.anchor.components))
			}
		}
		if c.base >= 0 {
			depth[i] = 1 + visit(c.base)
			if picks[c.base] == 0 && !pinCharged[c.base] {
				pinCharged[c.base] = true
				meta += 128 + 36*int64(len(catalog[c.base][0].components))
			}
		}
		return depth[i]
	}
	deepest := 0
	for _, i := range roots {
		deepest = max(deepest, visit(i))
	}
	if deepest > maxDepth {
		return df7Solution{cost: math.MaxInt64}
	}
	// One explicit compact-file layout. The rounded payload and metadata
	// files are modeled separately. Real placement is measured afterward.
	align := func(n int64) int64 { return (n + 4095) &^ 4095 }
	return df7Solution{selected: slices.Clone(picks), reach: reach, cost: align(store+4096) + align(meta), maxDepth: deepest}
}

func df7Solve(catalog [][]df7Choice, roots []int, filter func(int, df7Choice) bool) df7Solution {
	best := df7Solution{cost: math.MaxInt64}
	picks := make([]int, len(catalog))
	var visit func(int)
	visit = func(i int) {
		if i == len(picks) {
			s := df7Price(catalog, picks, roots, 2)
			if s.cost < best.cost || s.cost == best.cost && s.maxDepth < best.maxDepth {
				best = s
			}
			return
		}
		for j, candidate := range catalog[i] {
			if filter(i, candidate) {
				picks[i] = j
				visit(i + 1)
			}
		}
	}
	visit(0)
	return best
}

func df7Materialize(t *testing.T, ctx context.Context, l *authLab, inputs []df0Object, catalog [][]df7Choice, sol df7Solution) {
	t.Helper()
	s := l.s
	publish := func(id [32]byte, size int64, form byte, pieces []authPiece, refs []xdBaseRef, depth int, root *repRoot) {
		old, err := s.authLoad(id)
		mustOK(t, err)
		gen := uint64(1)
		if old != nil {
			gen = old.Gen + 1
		}
		rec := &authRecord{SHA: id, Size: size, Gen: gen, Form: form, Pieces: pieces, Bases: refs, Depth: byte(depth), Root: root}
		_, _, err = s.authProveContext(ctx, rec, nil, 0)
		mustOK(t, err)
		mustOK(t, s.authPublish(rec))
	}
	for i, choice := range sol.selected {
		if !sol.reach[i] {
			continue
		}
		c := catalog[i][choice]
		if choice == 0 {
			needed := false
			for j := i + 1; j < len(inputs); j++ {
				needed = needed || sol.reach[j] && catalog[j][sol.selected[j]].base == i
			}
			if needed {
				ps, err := chunkPieces(l.man(inputs[i].key))
				mustOK(t, err)
				publish(sha256.Sum256(inputs[i].raw), int64(len(inputs[i].raw)), authFormPin, ps, nil, 0, nil)
			}
			continue
		}
		if c.root != nil {
			mustOK(t, s.repStageMem(c.root, c.repData))
			publish(c.root.ObjSHA, c.root.ObjSize, authFormRep, nil, nil, 0, c.root)
			continue
		}
		if c.anchor != nil {
			mustOK(t, s.publishDetachedZN7(ctx, l.man(inputs[i].key), c.program, c.anchor.data, 0))
			continue
		}
		obj, err := ncNumcoreOpenObject(bytes.NewReader(c.program), int64(len(c.program)))
		mustOK(t, err)
		depth := 0
		var refs []xdBaseRef
		for _, b := range obj.Bases {
			old, err := s.authLoad([32]byte(b.ID))
			mustOK(t, err)
			if old == nil || old.Size != b.Len {
				t.Fatal("numeric plan contains an unavailable base")
			}
			refs = append(refs, xdBaseRef{[32]byte(b.ID), b.Len})
			depth = max(depth, int(old.Depth)+1)
		}
		ps, err := s.authWritePieces(ctx, c.program)
		mustOK(t, err)
		publish(sha256.Sum256(inputs[i].raw), int64(len(inputs[i].raw)), authFormDelta, ps, refs, depth, nil)
	}
}

func df7Select(t *testing.T, catalog [][]df7Choice, lineage, lane string) df7Solution {
	t.Helper()
	roots := make([]int, len(catalog))
	for i := range roots {
		roots[i] = i
	}
	options := func(name string) func(int, df7Choice) bool {
		switch name {
		case "oracle":
			return func(_ int, _ df7Choice) bool { return true }
		case "full-oracle":
			return func(_ int, c df7Choice) bool { return c.anchor == nil }
		case "partial-oracle":
			return func(_ int, c df7Choice) bool { return c.base < 0 }
		case "oldest":
			return func(_ int, c df7Choice) bool { return c.anchor == nil && c.base <= 0 }
		case "nearest":
			return func(i int, c df7Choice) bool { return c.anchor == nil && (c.base < 0 || c.base == i-1) }
		default:
			panic("unknown DF7 oracle policy")
		}
	}
	var selected df7Solution
	for _, name := range []string{"oracle", "full-oracle", "partial-oracle", "oldest", "nearest"} {
		sol := df7Solve(catalog, roots, options(name))
		last := len(catalog) - 1
		pruneFrozen := df7Price(catalog, sol.selected, []int{last}, 2)
		pruneReplan := df7Solve(catalog, []int{last}, options(name))
		names := make([]string, len(sol.selected))
		for i, pick := range sol.selected {
			names[i] = catalog[i][pick].name
		}
		df0Log(t, "DF7ORACLE", map[string]any{"lineage": lineage, "count": len(catalog), "policy": name,
			"visible_charged": sol.cost, "pruned_charged": pruneFrozen.cost, "pruned_replanned": pruneReplan.cost,
			"depth": sol.maxDepth, "choices": names})
		if name == lane {
			selected = sol
		}
	}
	if selected.selected == nil {
		t.Fatalf("unknown DF7 oracle lane %s", lane)
	}
	return selected
}

func TestDF7DevelopmentClosure(t *testing.T) {
	root := os.Getenv("ZEROS3_DF7_DEVELOPMENT")
	if root == "" {
		t.Skip("requires the pinned DF7 development samples")
	}
	for lineage, inputs := range df7Histories(t, root, "development") {
		for _, lane := range strings.Fields(cmp.Or(os.Getenv("ZEROS3_DF7_ORACLE_MODE"), "oracle partial-oracle full-oracle")) {
			t.Run(lineage+"/"+lane, func(t *testing.T) { df7NativeHistory(t, lineage, lane, inputs) })
		}
	}
}

func TestDF7DetachedNumericPublication(t *testing.T) {
	weights, unrelated := make([]byte, 64<<10), make([]byte, 64<<10)
	target := make([]byte, len(weights))
	for i := range len(weights) / 4 {
		word := uint32(125+i%7)<<23 | uint32(i%65536)
		ncNumcorePutLE(weights, 4, i, word)
		ncNumcorePutLE(target, 4, i, word^3)
		ncNumcorePutLE(unrelated, 4, i, uint32(i))
	}
	order := []string{"weights", "unrelated"}
	original := gf5ControlFile(t, "F32", order, map[string][]byte{"weights": weights, "unrelated": unrelated})
	want := gf5ControlFile(t, "F32", order, map[string][]byte{"weights": target, "unrelated": unrelated})
	lay, err := authZN7Layout(bytes.NewReader(original), int64(len(original)))
	mustOK(t, err)
	ctx := t.Context()
	projected, err := numericPrefixAnchor(ctx, original, lay, 0, []bool{true, false})
	mustOK(t, err)
	if !bytes.Equal(projected[:lay.T[0].Off], original[:lay.T[0].Off]) {
		t.Fatal("numeric source projection changed the exact header")
	}
	for i, tensor := range lay.T {
		part := projected[tensor.Off : tensor.Off+tensor.Len]
		if i == 1 && !allZero(part) {
			t.Fatal("unused tensor bytes remain in the coarse basis")
		}
		if i == 0 && ncNumcoreLE(part, 4, 0) != 125<<23 {
			t.Fatal("coarse basis changed the first retained prefix")
		}
	}
	anchor := &df7Anchor{data: projected, layout: lay, id: sha256.Sum256(projected), eligible: []bool{true, false}}
	blob, used := df7NumericProgram(t, ctx, want, lay, anchor)
	if !used {
		t.Fatal("projection fixture did not produce a useful reference")
	}

	l := newAuthLab(t)
	l.put("model", want)
	mustOK(t, l.s.ensureFeature(agFeature))
	man := l.man("model")
	badAnchor := bytes.Clone(anchor.data)
	badAnchor[len(badAnchor)-1] ^= 1
	if err := l.s.publishDetachedZN7(ctx, man, blob, badAnchor, 0); !errors.Is(err, errAuthMismatch) {
		t.Fatalf("wrong anchor identity: %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := numericPrefixAnchor(canceled, original, lay, 0, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled basis projection: %v", err)
	}
	if err := l.s.publishDetachedZN7(canceled, man, blob, projected, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled numeric publication: %v", err)
	}
	unexpected, err := l.s.authLoad(anchor.id)
	mustOK(t, err)
	if unexpected != nil {
		t.Fatal("a refused publication changed authority")
	}
	mustOK(t, l.s.publishDetachedZN7(ctx, man, blob, projected, 0))
	_, err = l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	l.offline(func() {})
	l.verifyOK("detached coarse basis after GC")
	l.exact("detached coarse basis exact signed bytes")
	if binary := os.Getenv("ZEROS3_DF7_OLD_READER"); binary != "" {
		l.close()
		out, stderr, code := runZeros3CLI(t, binary, "verify", "-deep", "-store", l.dir)
		if code != 0 {
			t.Fatalf("previous engine could not verify detached numeric basis: %d %s %s", code, out, stderr)
		}
		df0Log(t, "DF7DETACHED_OLD_READER", map[string]any{"code": code, "deep_verification": true})
	}
}
