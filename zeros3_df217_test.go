package main

// DF217: Zarr arrays as generations of a file tree (section 16zz3).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/big"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// df217Samples are contents a chunk may hold: random, small integers, runs, a ramp, zeros.
func df217Samples(rng *rand.Rand) [][]byte {
	var out [][]byte
	r := make([]byte, 70000)
	for i := range r {
		r[i] = byte(rng.IntN(256))
	}
	out = append(out, r)
	small := make([]byte, 2*90000)
	for i := 0; i < len(small); i += 2 {
		binary.LittleEndian.PutUint16(small[i:], uint16(1000+rng.IntN(300)))
	}
	out = append(out, small)
	runs := make([]byte, 300000)
	for i := 0; i < len(runs); {
		n := 1 + rng.IntN(400)
		b := byte(rng.IntN(4))
		for k := 0; k < n && i < len(runs); k++ {
			runs[i] = b
			i++
		}
	}
	out = append(out, runs)
	ramp := make([]byte, 4*40000)
	for i := 0; i < len(ramp); i += 4 {
		binary.LittleEndian.PutUint32(ramp[i:], uint32(i/4))
	}
	out = append(out, ramp, make([]byte, 200000), []byte{}, []byte{7}, bytes.Repeat([]byte("ab"), 40))
	return out
}

// TestDF217Zstd: frames that the writer makes decode to what went in, with and without checksums.
func TestDF217Zstd(t *testing.T) {
	rng := rand.New(rand.NewPCG(217, 1))
	dir := os.Getenv("DF217_ZSTD_OUT") // lab: frames for libzstd to decode
	for i, p := range df217Samples(rng) {
		for _, sum := range []bool{false, true} {
			f := arrayZstd(p, sum)
			got, err := arrayUnzstd(f, int64(len(p)))
			if err != nil || !bytes.Equal(got, p) {
				t.Fatalf("sample %d, checksum %v: %v", i, sum, err)
			}
			if got, err := arrayUnzstd(f, -1); err != nil || !bytes.Equal(got, p) {
				t.Fatalf("sample %d without a size: %v", i, err)
			}
			if sum && len(p) > 0 {
				bad := bytes.Clone(f)
				bad[len(bad)-1] ^= 1
				if _, err := arrayUnzstd(bad, int64(len(p))); err == nil {
					t.Fatalf("sample %d: a wrong checksum passed", i)
				}
			}
			if dir != "" {
				os.WriteFile(dir+"/"+string(rune('a'+i))+map[bool]string{true: "s", false: ""}[sum]+".zst", f, 0o644)
				os.WriteFile(dir+"/"+string(rune('a'+i))+".raw", p, 0o644)
			}
			t.Logf("sample %d: %d -> %d", i, len(p), len(f))
		}
	}
}

// ---- an array as the test knows it -------------------------------------------------------------

// df217Arr is an array and its elements as the test keeps them: C order, little endian.
type df217Arr struct {
	path  string
	dt    arrayDType
	shape []int64
	fill  []byte
	elems []byte
}

var df217Types = []arrayDType{{"uint8", 1, 'u'}, {"int16", 2, 'i'}, {"float32", 4, 'f'}, {"float64", 8, 'f'}, {"complex64", 8, 'c'}, {"bool", 1, 'b'},
	{"int64", 8, 'i'}, {"float16", 2, 'f'}, {"uint32", 4, 'u'}, {"r24", 3, 'r'}}

func df217Fill(rng *rand.Rand, d arrayDType) (json.RawMessage, []byte) {
	switch d.kind {
	case 'b':
		v := rng.IntN(2) == 1
		return must2(json.Marshal(v)), []byte{map[bool]byte{true: 1}[v]}
	case 'i', 'u':
		v := rng.IntN(7) - map[byte]int{'i': 3, 'u': 0}[d.kind]
		b := make([]byte, 8)
		binary.LittleEndian.PutUint64(b, uint64(int64(v)))
		return must2(json.Marshal(v)), b[:d.size]
	case 'r':
		b := []byte{byte(rng.IntN(3)), 0, 9}
		return must2(json.Marshal([]int{int(b[0]), 0, 9})), b
	}
	one := func(size int) (string, []byte) {
		x := []string{`"NaN"`, `0`, `-0.0`, `1.5`, `"-Infinity"`, `"0x` + strings.Repeat("7f", size-1) + `01"`}[rng.IntN(6)]
		b := must2(arrayFloatBits(json.RawMessage(x), size))
		return x, b
	}
	if d.kind == 'c' {
		a, x := one(d.size / 2)
		b, y := one(d.size / 2)
		return json.RawMessage("[" + a + "," + b + "]"), append(x, y...)
	}
	x, b := one(d.size)
	return json.RawMessage(x), b
}

// df217Chain is a random chain of codecs for chunks of nd axes.
func df217Chain(rng *rand.Rand, nd int, d arrayDType) []any {
	var l []any
	if nd > 1 && rng.IntN(3) == 0 {
		l = append(l, map[string]any{"name": "transpose", "configuration": map[string]any{"order": rng.Perm(nd)}})
	}
	l = append(l, map[string]any{"name": "bytes", "configuration": map[string]any{"endian": []string{"little", "big"}[rng.IntN(2)]}})
	switch rng.IntN(4) {
	case 0:
		l = append(l, map[string]any{"name": "gzip", "configuration": map[string]any{"level": rng.IntN(10)}})
	case 1, 2:
		l = append(l, map[string]any{"name": "zstd", "configuration": map[string]any{"level": rng.IntN(5), "checksum": rng.IntN(2) == 1}})
	}
	if rng.IntN(3) == 0 {
		l = append(l, map[string]any{"name": "crc32c"})
	}
	return l
}

// df217Meta is the zarr.json of a random array; chunk is the grid's cell and inner, if not nil, that of its shards.
func df217Meta(rng *rand.Rand, d arrayDType, shape, chunk, inner []int64, fill json.RawMessage) []byte {
	codecs := df217Chain(rng, len(shape), d)
	if inner != nil {
		index := []any{map[string]any{"name": "bytes", "configuration": map[string]any{"endian": "little"}}}
		if rng.IntN(2) == 0 {
			index = append(index, map[string]any{"name": "crc32c"})
		}
		codecs = []any{map[string]any{"name": "sharding_indexed", "configuration": map[string]any{"chunk_shape": inner, "codecs": codecs,
			"index_codecs": index, "index_location": []string{"end", "start"}[rng.IntN(2)]}}}
	}
	sep := []string{"/", "."}[rng.IntN(2)]
	keys := map[string]any{"name": "default", "configuration": map[string]any{"separator": sep}}
	if rng.IntN(3) == 0 {
		keys = map[string]any{"name": "v2", "configuration": map[string]any{"separator": sep}}
	}
	return must2(json.Marshal(map[string]any{"zarr_format": 3, "node_type": "array", "shape": shape, "data_type": d.name,
		"chunk_grid": map[string]any{"name": "regular", "configuration": map[string]any{"chunk_shape": chunk}}, "chunk_key_encoding": keys,
		"fill_value": fill, "codecs": codecs, "attributes": map[string]any{"made": "test"}}))
}

func (x *df217Arr) random(rng *rand.Rand, n int64) []byte {
	b := make([]byte, n*int64(x.dt.size))
	for i := range b {
		b[i] = byte(rng.IntN(256))
	}
	if x.dt.kind == 'b' {
		for i := range b {
			b[i] &= 1
		}
	}
	if rng.IntN(4) == 0 { // some elements are the fill value
		for i := int64(0); i < n; i++ {
			if rng.IntN(3) != 0 {
				copy(b[i*int64(x.dt.size):], x.fill)
			}
		}
	}
	return b
}

// sel gives the model's elements of a selection.
func (x *df217Arr) sel(s arraySel) []byte {
	out := make([]byte, arrayProd(s.count)*int64(x.dt.size))
	ones := slices.Repeat([]int64{1}, len(x.shape))
	arrayCopy(out, s.count, make([]int64, len(x.shape)), ones, x.elems, x.shape, s.start, s.step, s.count, x.dt.size)
	return out
}

func (x *df217Arr) put(box arrayBox, data []byte) {
	s := box.sel()
	ones := slices.Repeat([]int64{1}, len(x.shape))
	if data == nil {
		data = arrayFillOf(x.fill, arrayProd(s.count))
	}
	arrayCopy(x.elems, x.shape, box.lo, ones, data, s.count, make([]int64, len(x.shape)), ones, s.count, x.dt.size)
}

func df217RandBox(rng *rand.Rand, shape []int64) arrayBox {
	b := arrayBox{make([]int64, len(shape)), make([]int64, len(shape))}
	for i, n := range shape {
		b.lo[i] = rng.Int64N(n)
		b.hi[i] = b.lo[i] + 1 + rng.Int64N(n-b.lo[i])
	}
	return b
}

func df217RandSel(rng *rand.Rand, shape []int64) string {
	var l []string
	for _, n := range shape {
		lo := rng.Int64N(n)
		hi := lo + 1 + rng.Int64N(n-lo)
		if rng.IntN(3) == 0 {
			l = append(l, fmt.Sprintf("%d:%d:%d", lo, hi, 1+rng.IntN(4)))
		} else {
			l = append(l, fmt.Sprintf("%d:%d", lo, hi))
		}
	}
	return strings.Join(l, ",")
}

func df217Do(t testing.TB, s *Store, x ArrayChange) ArrayCommit {
	t.Helper()
	r, err := s.ArrayChange(context.Background(), x)
	if err != nil {
		t.Fatalf("%s: %v", must2(json.Marshal(x)), err)
	}
	return r
}

// changedUnits lists the boxes of units of a layout (unit shape u) whose elements differ between two models.
func df217ChangedUnits(before, after []byte, shape, u []int64, size int) []string {
	g := make([]int64, len(shape))
	for i := range g {
		g[i] = (shape[i] + u[i] - 1) / u[i]
	}
	var out []string
	ones := slices.Repeat([]int64{1}, len(shape))
	arrayEach(g, func(_ int64, c []int64) error {
		box := arrayBox{arrayOrigin(c, u), make([]int64, len(c))}
		for i := range c {
			box.hi[i] = min(box.lo[i]+u[i], shape[i])
		}
		s := box.sel()
		a := make([]byte, arrayProd(s.count)*int64(size))
		b := slices.Clone(a)
		arrayCopy(a, s.count, make([]int64, len(c)), ones, before, shape, box.lo, ones, s.count, size)
		arrayCopy(b, s.count, make([]int64, len(c)), ones, after, shape, box.lo, ones, s.count, size)
		if !bytes.Equal(a, b) {
			out = append(out, s.String())
		}
		return nil
	})
	slices.Sort(out)
	return out
}

func df217Units(s *Store, tree, p string) ([]int64, error) {
	f, err := s.arrayOpen(tree, 0)
	if err != nil {
		return nil, err
	}
	defer f.close()
	a, err := f.array(p)
	if err != nil {
		return nil, err
	}
	return a.unitShape(), nil
}

// ---- tests ---------------------------------------------------------------------------------------

// TestDF217Model: random arrays of every core type, with random codecs, shards and key encodings, changed by random writes and
// changes of layout, and read by random selections; every generation is compared with the model, and with the one before.
func TestDF217Model(t *testing.T) {
	n, steps := 5, 40
	if x := os.Getenv("DF217_SEEDS"); x != "" { // lab: more and longer histories
		n, steps = must2(strconv.Atoi(x)), 80
	}
	for seed := range n {
		t.Run(fmt.Sprint(seed), func(t *testing.T) { df217History(t, uint64(seed), steps) })
	}
}

func df217History(t *testing.T, seed uint64, steps int) {
	rng := rand.New(rand.NewPCG(217, seed))
	dir := t.TempDir()
	s := df163Open(t, dir)
	tree := df217Do(t, s, ArrayChange{Create: true, Define: []byte(`{"zarr_format":3,"node_type":"group"}`)}).Tree
	var arrs []*df217Arr
	for k := range 3 {
		d := df217Types[rng.IntN(len(df217Types))]
		nd := 1 + rng.IntN(3)
		shape, chunk := make([]int64, nd), make([]int64, nd)
		var inner []int64
		if rng.IntN(2) == 0 {
			inner = make([]int64, nd)
		}
		for i := range shape {
			shape[i] = 1 + rng.Int64N([]int64{60, 25, 12}[nd-1])
			if inner != nil {
				inner[i] = 1 + rng.Int64N(6)
				chunk[i] = inner[i] * (1 + rng.Int64N(3))
			} else {
				chunk[i] = 1 + rng.Int64N(shape[i]+3)
			}
		}
		raw, fill := df217Fill(rng, d)
		x := &df217Arr{path: fmt.Sprintf("g%d/a", k), dt: d, shape: shape, fill: fill, elems: arrayFillOf(fill, arrayProd(shape))}
		df217Do(t, s, ArrayChange{Tree: tree, Path: fmt.Sprintf("g%d", k), Define: []byte(`{"zarr_format":3,"node_type":"group","attributes":{}}`)})
		df217Do(t, s, ArrayChange{Tree: tree, Path: x.path, Define: df217Meta(rng, d, shape, chunk, inner, raw)})
		arrs = append(arrs, x)
	}
	for step := range steps {
		x := arrs[rng.IntN(len(arrs))]
		before := slices.Clone(x.elems)
		units := must2(df217Units(s, tree, x.path))
		gen := must2(s.FileTreeGenerations(tree))
		head := gen[len(gen)-1]
		what := ""
		switch r := rng.IntN(10); {
		case r < 6:
			box := df217RandBox(rng, x.shape)
			data := x.random(rng, arrayProd(box.sel().count))
			x.put(box, data)
			what = "write " + box.sel().String()
			if rng.IntN(2) == 0 {
				data = append(arrayNpyHeader(x.dt, box.sel().count), data...)
				df217Do(t, s, ArrayChange{Tree: tree, Path: x.path, Write: &ArrayWrite{Region: box.sel().String(), Npy: true}, data: data})
			} else {
				df217Do(t, s, ArrayChange{Tree: tree, Path: x.path, Write: &ArrayWrite{Region: box.sel().String(), Data: data}})
			}
		case r < 8:
			box := df217RandBox(rng, x.shape)
			x.put(box, nil)
			what = "fill " + box.sel().String()
			df217Do(t, s, ArrayChange{Tree: tree, Path: x.path, Write: &ArrayWrite{Region: box.sel().String(), Fill: true}})
		default:
			nd := len(x.shape)
			l := &ArrayLayout{Chunks: make([]int64, nd)}
			if rng.IntN(2) == 0 {
				l.Inner = make([]int64, nd)
				for i := range nd {
					l.Inner[i] = 1 + rng.Int64N(6)
					l.Chunks[i] = l.Inner[i] * (1 + rng.Int64N(3))
				}
			} else {
				l.Unshard = true
				for i := range nd {
					l.Chunks[i] = 1 + rng.Int64N(x.shape[i]+2)
				}
			}
			if rng.IntN(2) == 0 {
				l.Codecs = must2(json.Marshal(df217Chain(rng, nd, x.dt)))
			}
			if rng.IntN(3) == 0 { // and another shape: what is new is the fill value
				l.Shape = make([]int64, nd)
				for i := range nd {
					l.Shape[i] = 1 + rng.Int64N(x.shape[i]+8)
				}
				next := &df217Arr{shape: l.Shape, dt: x.dt, fill: x.fill, elems: arrayFillOf(x.fill, arrayProd(l.Shape))}
				keep := arrayBox{make([]int64, nd), make([]int64, nd)}
				for i := range nd {
					keep.hi[i] = min(x.shape[i], l.Shape[i])
				}
				next.put(keep, x.sel(keep.sel()))
				x.shape, x.elems = l.Shape, next.elems
			}
			what = fmt.Sprintf("layout %v %v %v", l.Chunks, l.Inner, l.Shape)
			df217Do(t, s, ArrayChange{Tree: tree, Path: x.path, Layout: l})
		}
		// Every array, as a whole and by a selection.
		for _, y := range arrs {
			for range 2 {
				r := df217RandSel(rng, y.shape)
				got, _, err := s.ArrayRead(tree, 0, y.path, r, false)
				mustOK(t, err)
				sel := must2(parseArraySel(r, y.shape, true))
				if !bytes.Equal(got, y.sel(sel)) {
					t.Fatalf("seed %d step %d (%s): %s %s differs", seed, step, what, y.path, r)
				}
			}
		}
		// What the change did, as diff says, against the model, unit by unit of the layout before.
		d := must2(s.ArrayDiffs(tree, head, tree, 0, x.path))
		if len(d.Arrays) != 1 {
			t.Fatalf("diff %+v", d)
		}
		var got []string
		for _, c := range d.Arrays[0].Changed {
			if c.Kind == "elements" {
				got = append(got, c.Region)
			}
		}
		slices.Sort(got)
		if d.Arrays[0].Shape {
			if len(before) == len(x.elems) && !strings.HasPrefix(what, "layout") {
				t.Fatalf("seed %d step %d (%s): the shape changed", seed, step, what)
			}
		} else if want := df217ChangedUnits(before, x.elems, x.shape, units, x.dt.size); !slices.Equal(got, want) && !d.Arrays[0].Truncated {
			t.Fatalf("seed %d step %d (%s): diff says %v, the model %v", seed, step, what, got, want)
		}
		if step%13 == 12 { // the store again from its files
			mustOK(t, s.Close())
			s = df163Open(t, dir)
		}
	}
	chk := must2(s.ArrayCheck(tree, 0, "", true))
	for _, x := range arrs {
		want := sha256.Sum256(x.elems)
		i := slices.IndexFunc(chk.Arrays, func(c ArrayCheckItem) bool { return c.Path == x.path })
		if i < 0 || chk.Arrays[i].Digest != hex.EncodeToString(want[:]) || len(chk.Arrays[i].Problems) > 0 {
			t.Fatalf("check of %s: %+v", x.path, chk.Arrays)
		}
	}
	// No file holds only the fill value.
	h := must2(s.ArrayShow(tree, 0, ""))
	for _, n := range h.Nodes {
		if n.Node != "array" {
			continue
		}
		f := must2(s.arrayOpen(tree, 0))
		a := must2(f.array(n.Path))
		cells := must2(f.cells(a))
		for _, c := range cells {
			b, _, err := f.readSel(a, arrayBox{arrayOrigin(c, a.chunk), func() []int64 {
				hi := make([]int64, len(c))
				for i := range c {
					hi[i] = min((c[i]+1)*a.chunk[i], a.shape[i])
				}
				return hi
			}()}.sel())
			mustOK(t, err)
			if arrayIsFill(b, a.fill) {
				t.Fatalf("%s holds only the fill value", a.fileOf(c))
			}
		}
		f.close()
	}
	if rep := must2(s.Verify(true)); !rep.OK() {
		t.Fatalf("%+v", rep.Issues)
	}
}

// TestDF217Producers: the arrays that zarr-python wrote (testdata/df217) decode to what numpy says they hold.
func TestDF217Producers(t *testing.T) {
	want := map[string]string{
		"plain":   "3ba6b5ea7adadd97fbf92efd8697661cf13f4dfd58edf9e7f735026db0ab71ed",
		"gz":      "ab7bc93f097ca3a6de2fe1bff3decbc7aa6772e614e8b37375ec4d3a7b230a70",
		"sharded": "2ae5ff0f2894a36f849c5a93721bf823aab942ac738de7f005a52b014dd867ce",
		"half":    "3458eca5a6045e1a7e80aa4d22b6291687921940eb28410d2cebe11fa12dd5c2",
		"bools":   "d693cc0ab890e65a401e3de8be23ed0ea8666e93388bfeccdac19189646cf6f4",
		"cplx":    "57c45510753fb07bbf4bf219adfbf7de8e56affdb8fe698e111e76fd4571e8f4",
		"grp/t":   "fb3daec54984b5c492d5427e4df11c23395e567a952a40076991bfddc8f0ed82",
		"scalar":  "e8a4b2ee7ede79a3afb332b5b6cc3d952a65fd8cffb897f5d18016577c33d7cc",
		"empty":   "7bf39c8eb988c0571720e42ed76b81f3f786a2486fa4028e7a22accc900f5da9",
	}
	s := df163Open(t, t.TempDir())
	r := must2(s.ArrayImportDir(context.Background(), "testdata/df217/zarr", "", ""))
	chk := must2(s.ArrayCheck(r.Tree, 0, "", true))
	if len(chk.Arrays) != len(want) || chk.Damaged != 0 {
		t.Fatalf("%+v", chk)
	}
	for _, a := range chk.Arrays {
		if a.Digest != want[a.Path] {
			t.Fatalf("%s: %s", a.Path, a.Digest)
		}
	}
	// A slice read with a step, element by element against the whole.
	whole, _ := must3(s.ArrayRead(r.Tree, 0, "grp/t", "", false))
	part, st := must3(s.ArrayRead(r.Tree, 0, "grp/t", "1:9:3,::4,2:3", false))
	x := &df217Arr{dt: arrayDType{"float64", 8, 'f'}, shape: []int64{9, 11, 13}, elems: whole}
	if !bytes.Equal(part, x.sel(must2(parseArraySel("1:9:3,::4,2:3", x.shape, true)))) || !slices.Equal(st.Shape, []int64{3, 3, 1}) {
		t.Fatalf("selection %+v", st)
	}
}

func must3[A, B any](a A, b B, err error) (A, B) {
	if err != nil {
		panic(err)
	}
	return a, b
}

// df217Down is a level of a 2-axis array by the test's own reading of the method.
func df217Down(x []byte, shape []int64, d arrayDType, method string) ([]byte, []int64) {
	h, w := (shape[0]+1)/2, (shape[1]+1)/2
	out := make([]byte, h*w*int64(d.size))
	for i := int64(0); i < h; i++ {
		for j := int64(0); j < w; j++ {
			at := out[(i*w+j)*int64(d.size):][:d.size]
			if method == "stride" {
				copy(at, x[(2*i*shape[1]+2*j)*int64(d.size):][:d.size])
				continue
			}
			var fsum float64
			var nan []byte // the first NaN of the block
			isum := new(big.Int)
			n := int64(0)
			for a := 2 * i; a < min(2*i+2, shape[0]); a++ {
				for b := 2 * j; b < min(2*j+2, shape[1]); b++ {
					e := x[(a*shape[1]+b)*int64(d.size):][:d.size]
					n++
					switch d.name {
					case "float32":
						v := float64(math.Float32frombits(binary.LittleEndian.Uint32(e)))
						if math.IsNaN(v) && nan == nil {
							nan = e
						}
						fsum += v
					case "int16":
						isum.Add(isum, big.NewInt(int64(int16(binary.LittleEndian.Uint16(e)))))
					case "uint64":
						isum.Add(isum, new(big.Int).SetUint64(binary.LittleEndian.Uint64(e)))
					}
				}
			}
			switch d.name {
			case "float32":
				switch m := fsum / float64(n); {
				case nan != nil:
					copy(at, nan)
				case math.IsNaN(m): // infinities of both signs
					binary.LittleEndian.PutUint32(at, 0x7fc00000)
				default:
					binary.LittleEndian.PutUint32(at, math.Float32bits(float32(m)))
				}
			default: // nearest, ties to even, by rationals
				q := new(big.Rat).SetFrac(isum, big.NewInt(n))
				fl := new(big.Int).Div(q.Num(), q.Denom()) // floor for positive denominators
				rem := new(big.Rat).Sub(q, new(big.Rat).SetInt(fl))
				switch c := rem.Cmp(big.NewRat(1, 2)); {
				case c > 0 || c == 0 && fl.Bit(0) == 1:
					fl.Add(fl, big.NewInt(1))
				}
				var b [8]byte
				if fl.Sign() < 0 {
					binary.LittleEndian.PutUint64(b[:], uint64(fl.Int64()))
				} else {
					binary.LittleEndian.PutUint64(b[:], fl.Uint64())
				}
				copy(at, b[:d.size])
			}
		}
	}
	return out, []int64{h, w}
}

// TestDF217Pyramid: levels are what the test computes from the source, also after a refresh that computes only what changed;
// a refresh whose source generation is gone computes everything.
func TestDF217Pyramid(t *testing.T) {
	rng := rand.New(rand.NewPCG(217, 3))
	for _, c := range []struct {
		d      arrayDType
		method string
		fill   string
	}{{arrayDType{"float32", 4, 'f'}, "mean", `"NaN"`}, {arrayDType{"int16", 2, 'i'}, "mean", `-1`}, {arrayDType{"uint64", 8, 'u'}, "mean", `0`}, {arrayDType{"int16", 2, 'i'}, "stride", `0`}} {
		s := df163Open(t, t.TempDir())
		shape := []int64{90, 61}
		tree := df217Do(t, s, ArrayChange{Create: true, Define: []byte(`{"zarr_format":3,"node_type":"group","attributes":{"keep":"me"}}`)}).Tree
		meta := df217Meta(rng, c.d, shape, []int64{24, 16}, []int64{8, 8}, json.RawMessage(c.fill))
		df217Do(t, s, ArrayChange{Tree: tree, Path: "0", Define: meta})
		x := &df217Arr{path: "0", dt: c.d, shape: shape, fill: must2(parseArrayFill(json.RawMessage(c.fill), c.d))}
		x.elems = x.random(rng, arrayProd(shape))
		if c.d.kind == 'u' {
			for i := 0; i < len(x.elems); i += 8 {
				x.elems[i+7] |= 0xf0 // sums past 2^64
			}
		}
		df217Do(t, s, ArrayChange{Tree: tree, Path: "0", Write: &ArrayWrite{Data: x.elems}})
		levels := func(tree string, what string) {
			t.Helper()
			src, sh := x.elems, shape
			for l := 1; l <= 3; l++ {
				var want []byte
				want, sh = df217Down(src, sh, c.d, c.method)
				got, _ := must3(s.ArrayRead(tree, 0, strconv.Itoa(l), "", false))
				if !bytes.Equal(got, want) {
					for i := 0; i < len(got); i += c.d.size {
						if !bytes.Equal(got[i:i+c.d.size], want[i:i+c.d.size]) {
							t.Logf("element %d: %x, want %x", i/c.d.size, got[i:i+c.d.size], want[i:i+c.d.size])

							break
						}
					}
					t.Fatalf("%s %s %s: level %d differs", c.d.name, c.method, what, l)
				}
				src = want
			}
			h := must2(s.ArrayShow(tree, 0, ""))
			if !h.Nodes[0].Multiscale {
				t.Fatalf("%+v", h.Nodes[0])
			}
		}
		r := df217Do(t, s, ArrayChange{Tree: tree, Pyramid: &ArrayPyramid{Source: "0", Levels: 3, Method: c.method}})
		levels(tree, "first")
		if !r.Levels[0].Full {
			t.Fatalf("%+v", r.Levels)
		}
		for round := range 3 {
			box := arrayBox{[]int64{rng.Int64N(80), rng.Int64N(50)}, nil}
			box.hi = []int64{box.lo[0] + 1 + rng.Int64N(9), box.lo[1] + 1 + rng.Int64N(10)}
			data := x.random(rng, arrayProd(box.sel().count))
			x.put(box, data)
			df217Do(t, s, ArrayChange{Tree: tree, Path: "0", Write: &ArrayWrite{Region: box.sel().String(), Data: data}})
			r := df217Do(t, s, ArrayChange{Tree: tree, Pyramid: &ArrayPyramid{Source: "0", Levels: 3, Method: c.method}})
			levels(tree, fmt.Sprint("refresh ", round))
			for _, l := range r.Levels {
				if l.Full || l.Cells > 4 {
					t.Fatalf("refresh %d: %+v", round, r.Levels)
				}
			}
		}
		// The group keeps its other attributes, and says where the levels come from.
		g := must2(s.arrayOpen(tree, 0))
		n := must2(g.node(""))
		g.close()
		var attrs map[string]any
		mustOK(t, json.Unmarshal(n.doc["attributes"], &attrs))
		if attrs["keep"] != "me" || attrs["ome"].(map[string]any)["version"] != "0.5" {
			t.Fatalf("%s", n.doc["attributes"])
		}
		// Once the generation that the levels came from is gone, everything is computed again.
		mustOK2(s.FileTreeRetain(tree, 1))
		box := arrayBox{[]int64{0, 0}, []int64{3, 3}}
		x.put(box, nil)
		df217Do(t, s, ArrayChange{Tree: tree, Path: "0", Write: &ArrayWrite{Region: "0:3,0:3", Fill: true}})
		r = df217Do(t, s, ArrayChange{Tree: tree, Pyramid: &ArrayPyramid{Source: "0", Levels: 3, Method: c.method}})
		if !r.Levels[0].Full || !strings.Contains(r.Levels[0].Why, "gone") {
			t.Fatalf("%+v", r.Levels)
		}
		levels(tree, "after retention")
	}
}

// TestDF217Shards: a shard rewritten for one inner chunk stores that chunk and its index; a change of layout keeps every inner
// chunk's bytes; the index may lie at the start.
func TestDF217Shards(t *testing.T) {
	rng := rand.New(rand.NewPCG(217, 5))
	s := df163Open(t, t.TempDir())
	d := arrayDType{"float32", 4, 'f'}
	shape := []int64{256, 256}
	meta := must2(json.Marshal(map[string]any{"zarr_format": 3, "node_type": "array", "shape": shape, "data_type": "float32",
		"chunk_grid":         map[string]any{"name": "regular", "configuration": map[string]any{"chunk_shape": []int{128, 128}}},
		"chunk_key_encoding": map[string]any{"name": "default"}, "fill_value": 0,
		"codecs": []any{map[string]any{"name": "sharding_indexed", "configuration": map[string]any{"chunk_shape": []int{64, 64},
			"codecs":       []any{map[string]any{"name": "bytes", "configuration": map[string]any{"endian": "little"}}, map[string]any{"name": "gzip", "configuration": map[string]any{"level": 1}}},
			"index_codecs": []any{map[string]any{"name": "bytes", "configuration": map[string]any{"endian": "little"}}, map[string]any{"name": "crc32c"}}}}}}))
	tree := df217Do(t, s, ArrayChange{Create: true, Path: "a", Define: meta}).Tree
	x := &df217Arr{path: "a", dt: d, shape: shape, fill: make([]byte, 4)}
	x.elems = make([]byte, arrayProd(shape)*4)
	for i := range x.elems {
		x.elems[i] = byte(rng.IntN(256))
	}
	r := df217Do(t, s, ArrayChange{Tree: tree, Path: "a", Write: &ArrayWrite{Data: x.elems}})
	if r.Encoded != 16 || r.Files != 4 {
		t.Fatalf("%+v", r)
	}
	inner := int64(64 * 64 * 4)
	data := x.random(rng, 10*10)
	x.put(arrayBox{[]int64{70, 70}, []int64{80, 80}}, data)
	r = df217Do(t, s, ArrayChange{Tree: tree, Path: "a", Write: &ArrayWrite{Region: "70:80,70:80", Data: data}})
	if r.Encoded != 1 || r.Kept != 3 || r.StoredNew > inner+inner/8 || r.StoredNew < inner/2 {
		t.Fatalf("one inner chunk: %+v (inner chunk %d)", r, inner)
	}
	for _, l := range []ArrayLayout{{Chunks: []int64{256, 128}}, {Chunks: []int64{64, 256}, IndexAtStart: new(true)}, {Chunks: []int64{64, 64}, Unshard: true}, {Chunks: []int64{128, 128}, Inner: []int64{64, 64}}} {
		r := df217Do(t, s, ArrayChange{Tree: tree, Path: "a", Layout: &l})
		if r.Kept != 16 || r.Encoded != 0 || r.StoredNew > 4096 {
			t.Fatalf("layout %+v: %+v", l, r)
		}
		got, _ := must3(s.ArrayRead(tree, 0, "a", "", false))
		if !bytes.Equal(got, x.elems) {
			t.Fatalf("layout %+v: elements differ", l)
		}
		d := must2(s.ArrayDiffs(tree, r.Generation-1, tree, 0, "a"))
		if a := d.Arrays[0]; !a.Layout || a.Elements != 0 {
			t.Fatalf("layout %+v: %+v", l, a)
		}
	}
	// Other codecs: the same elements, every chunk encoded anew.
	r = df217Do(t, s, ArrayChange{Tree: tree, Path: "a", Layout: &ArrayLayout{Codecs: json.RawMessage(`[{"name":"bytes","configuration":{"endian":"big"}},{"name":"zstd","configuration":{"level":3,"checksum":true}}]`)}})
	if r.Encoded != 16 || r.Kept != 0 {
		t.Fatalf("%+v", r)
	}
	chk := must2(s.ArrayCheck(tree, 0, "a", true))
	want := sha256.Sum256(x.elems)
	if chk.Arrays[0].Digest != hex.EncodeToString(want[:]) {
		t.Fatalf("%+v", chk)
	}
}

// TestDF217Refused: what is not understood stays as it is and is listed; changes that cannot be made change nothing.
func TestDF217Refused(t *testing.T) {
	s := df163Open(t, t.TempDir())
	dir := t.TempDir()
	write := func(p, x string) {
		mustOK(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755))
		mustOK(t, os.WriteFile(filepath.Join(dir, p), []byte(x), 0o644))
	}
	good := `{"zarr_format":3,"node_type":"array","shape":[4],"data_type":"uint8","chunk_grid":{"name":"regular","configuration":{"chunk_shape":[2]}},"chunk_key_encoding":{"name":"default"},"fill_value":0,"codecs":[{"name":"bytes"}]}`
	write("zarr.json", `{"zarr_format":3,"node_type":"group"}`)
	write("ok/zarr.json", good)
	write("ok/c/0", "\x01\x02")
	opaque := map[string]string{
		"blosc":       strings.Replace(good, `[{"name":"bytes"}]`, `[{"name":"bytes"},{"name":"blosc","configuration":{"cname":"lz4"}}]`, 1),
		"string":      strings.Replace(good, `"uint8"`, `"string"`, 1),
		"rectilinear": strings.Replace(good, `"regular"`, `"rectilinear"`, 1),
		"transformer": strings.Replace(good, `"codecs"`, `"storage_transformers":[{"name":"x"}],"codecs"`, 1),
		"unknown":     strings.Replace(good, `"codecs"`, `"chunk_grid_extra":1,"codecs"`, 1),
		"v2":          `{"zarr_format":2}`,
		"noendian":    strings.Replace(strings.Replace(good, `"uint8"`, `"uint16"`, 1), `"fill_value":0`, `"fill_value":0`, 1),
		"shardsize":   strings.Replace(good, `[{"name":"bytes"}]`, `[{"name":"sharding_indexed","configuration":{"chunk_shape":[3],"codecs":[{"name":"bytes"}],"index_codecs":[{"name":"bytes","configuration":{"endian":"little"}}]}}]`, 1),
		"indexgzip":   strings.Replace(good, `[{"name":"bytes"}]`, `[{"name":"sharding_indexed","configuration":{"chunk_shape":[1],"codecs":[{"name":"bytes"}],"index_codecs":[{"name":"bytes","configuration":{"endian":"little"}},{"name":"gzip","configuration":{"level":1}}]}}]`, 1),
		"fill":        strings.Replace(good, `"fill_value":0`, `"fill_value":300`, 1),
	}
	for name, m := range opaque {
		write(name+"/zarr.json", m)
		write(name+"/c/0", "kept as it is")
	}
	r := must2(s.ArrayImportDir(context.Background(), dir, "", ""))
	h := must2(s.ArrayShow(r.Tree, 0, ""))
	for _, n := range h.Nodes {
		if _, ok := opaque[n.Path]; ok == n.Understood {
			t.Fatalf("%+v", n)
		}
	}
	for name := range opaque {
		f := must2(s.arrayOpen(r.Tree, 0))
		b := must2(f.read(name + "/c/0"))
		f.close()
		if string(b) != "kept as it is" {
			t.Fatalf("%s: %q", name, b)
		}
		if _, err := s.ArrayChange(context.Background(), ArrayChange{Tree: r.Tree, Path: name, Write: &ArrayWrite{Fill: true}}); !errors.Is(err, errArrayOpaque) {
			t.Fatalf("%s: %v", name, err)
		}
		if _, _, err := s.ArrayRead(r.Tree, 0, name, "", false); !errors.Is(err, errArrayOpaque) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	head := must2(s.FileTreeGenerations(r.Tree))
	for what, x := range map[string]ArrayChange{
		"box past the end":    {Path: "ok", Write: &ArrayWrite{Region: "3:5", Data: []byte{1, 2}}},
		"too few bytes":       {Path: "ok", Write: &ArrayWrite{Region: "0:3", Data: []byte{1, 2}}},
		"a step":              {Path: "ok", Write: &ArrayWrite{Region: "0:4:2", Data: []byte{1, 2}}},
		"npy of another type": {Path: "ok", Write: &ArrayWrite{Region: "0:1", Npy: true, Data: append(arrayNpyHeader(arrayDType{"int16", 2, 'i'}, []int64{1}), 0, 0)}},
		"no such array":       {Path: "nothing", Write: &ArrayWrite{Fill: true}},
		"a group":             {Path: "", Write: &ArrayWrite{Fill: true}},
		"node there":          {Path: "ok", Define: []byte(good)},
		"inside an array":     {Path: "ok/x", Define: []byte(good)},
		"bad metadata":        {Path: "new", Define: []byte(opaque["blosc"])},
		"two at once":         {Path: "ok", Write: &ArrayWrite{Fill: true}, Remove: true},
		"layout of shards":    {Path: "ok", Layout: &ArrayLayout{Inner: []int64{3}}},
		"pyramid of an array": {Path: "ok", Pyramid: &ArrayPyramid{Source: "x", Levels: 1}},
		"mean of booleans":    {Path: "", Pyramid: &ArrayPyramid{Source: "ok", Levels: 1, Method: "median"}},
	} {
		x.Tree = r.Tree
		if _, err := s.ArrayChange(context.Background(), x); err == nil {
			t.Fatalf("%s: no error", what)
		}
	}
	if g := must2(s.FileTreeGenerations(r.Tree)); !slices.Equal(g, head) {
		t.Fatalf("refused changes made generations: %v", g)
	}
	// A damaged chunk is found, and named; reading it fails.
	meta := strings.Replace(good, `[{"name":"bytes"}]`, `[{"name":"bytes"},{"name":"crc32c"}]`, 1)
	df217Do(t, s, ArrayChange{Tree: r.Tree, Path: "crc", Define: []byte(meta)})
	df217Do(t, s, ArrayChange{Tree: r.Tree, Path: "crc", Write: &ArrayWrite{Data: []byte{1, 2, 3, 4}}})
	tr := must2(s.FileTreeOpen(r.Tree, 0))
	mustOK(t, tr.Apply(&FileTreeOp{Op: "put", Path: "crc/c/1", Data: []byte{3, 5, 0, 0, 0, 0}}))
	mustOK2(tr.Commit())
	mustOK(t, tr.Close())
	chk := must2(s.ArrayCheck(r.Tree, 0, "crc", false))
	if chk.Damaged != 1 || !strings.Contains(chk.Arrays[0].Problems[0], "crc/c/1") {
		t.Fatalf("%+v", chk)
	}
	if _, _, err := s.ArrayRead(r.Tree, 0, "crc", "", false); !errors.Is(err, errArrayDamaged) {
		t.Fatalf("%v", err)
	}
	if got, _ := must3(s.ArrayRead(r.Tree, 0, "crc", "0:2", false)); !bytes.Equal(got, []byte{1, 2}) {
		t.Fatalf("%v", got)
	}
}

// TestDF217Crash: copies of the store at every hook of a change are the generation before or after; the change can be made again.
func TestDF217Crash(t *testing.T) {
	rng := rand.New(rand.NewPCG(217, 7))
	dir := t.TempDir()
	s := df163Open(t, dir)
	meta := df217Meta(rng, arrayDType{"int16", 2, 'i'}, []int64{60, 60}, []int64{30, 30}, []int64{10, 10}, json.RawMessage(`0`))
	tree := df217Do(t, s, ArrayChange{Create: true, Path: "a", Define: meta}).Tree
	x := &df217Arr{dt: arrayDType{"int16", 2, 'i'}, shape: []int64{60, 60}, fill: []byte{0, 0}}
	x.elems = x.random(rng, 3600)
	df217Do(t, s, ArrayChange{Tree: tree, Path: "a", Write: &ArrayWrite{Data: x.elems}})
	state := func(s *Store) string { // the elements and the layout
		b, _ := must3(s.ArrayRead(tree, 0, "a", "", false))
		h := must2(s.ArrayShow(tree, 0, "a"))
		return fmt.Sprintf("%x %v %v", sha256.Sum256(b), h.Nodes[0].Chunks, h.Nodes[0].Inner)
	}
	before := state(s)
	for _, c := range []ArrayChange{
		{Tree: tree, Path: "a", Write: &ArrayWrite{Region: "5:25,40:60", Data: x.random(rng, 400)}},
		{Tree: tree, Path: "a", Layout: &ArrayLayout{Chunks: []int64{20, 60}, Inner: []int64{10, 20}}},
	} {
		var copies []string
		withTestHook(t, func(string) { copies = append(copies, df191Copy(t, dir)) })
		df217Do(t, s, c)
		testHook = nil
		after := state(s)
		seen := map[bool]int{}
		for _, cp := range copies {
			s := OpenStoreT(t, cp)
			got := state(s)
			if got != before && got != after {
				t.Fatalf("neither before nor after")
			}
			seen[got == after]++
			if chk := must2(s.ArrayCheck(tree, 0, "", false)); chk.Damaged > 0 {
				t.Fatalf("%+v", chk)
			}
			df217Do(t, s, c)
			if state(s) != after {
				t.Fatalf("again: not after")
			}
			if rep := must2(s.Verify(true)); !rep.OK() {
				t.Fatalf("%+v", rep.Issues)
			}
		}
		if seen[false] == 0 || seen[true] == 0 {
			t.Fatalf("cuts %v", seen)
		}
		before = after
	}
}

// TestDF217Concurrent: writers of boxes of one array, and readers, at once: every write is in the head, each as one generation.
func TestDF217Concurrent(t *testing.T) {
	s := df163Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(217, 9))
	meta := df217Meta(rng, arrayDType{"uint8", 1, 'u'}, []int64{64, 64}, []int64{16, 16}, []int64{8, 8}, json.RawMessage(`0`))
	tree := df217Do(t, s, ArrayChange{Create: true, Path: "a", Define: meta}).Tree
	var wg sync.WaitGroup
	for w := range 8 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			data := bytes.Repeat([]byte{byte(w + 1)}, 8*64)
			if _, err := s.ArrayChange(context.Background(), ArrayChange{Tree: tree, Path: "a", Write: &ArrayWrite{Region: fmt.Sprintf("%d:%d,:", 8*w, 8*w+8), Data: data}}); err != nil {
				t.Error(err)
			}
		}()
		go func() {
			defer wg.Done()
			if _, _, err := s.ArrayRead(tree, 0, "a", "", false); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	got, _ := must3(s.ArrayRead(tree, 0, "a", "", false))
	for w := range 8 {
		if !bytes.Equal(got[w*512:(w+1)*512], bytes.Repeat([]byte{byte(w + 1)}, 512)) {
			t.Fatalf("writer %d is missing", w)
		}
	}
	if g := must2(s.FileTreeGenerations(tree)); len(g) != 9 {
		t.Fatalf("generations %v", g)
	}
}

// TestDF217Service: the same operations offline, on a server and below an owner's address; what an owner may not see it does
// not; generations are read over S3 by their names.
func TestDF217Service(t *testing.T) {
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	for _, b := range []string{"mine", "other"} {
		mustOK(t, s.CreateBucket(b))
		mustOK(t, arrayWalkHost("testdata/df217/zarr", func(rel string) error {
			_, err := s.PutObject(b, "z/"+rel, must2(readHostFile("testdata/df217/zarr", rel)), "", nil)
			return err
		}))
	}
	df184Do(t, s, OwnerRequest{Op: "create", Name: "team"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "team", Roots: []string{"bucket:mine"}})
	team := cfg
	team.Endpoint += zeros3OwnerPrefix + "team"
	online := func(cfg syncClientConfig) func(op string, q url.Values, body []byte) ([]byte, error) {
		return func(op string, q url.Values, body []byte) ([]byte, error) {
			method, name, _ := strings.Cut(op, " ")
			resp, data, err := cfg.signAndDo(context.Background(), method, zeros3ArrayPrefix+name+"?"+q.Encode(), body, nil)
			if err == nil {
				err = volReplyError(name, resp, data)
			}
			return data, err
		}
	}
	offline := func(op string, q url.Values, body []byte) ([]byte, error) {
		v, err := s.arrayOp(context.Background(), nil, op, q.Encode(), body)
		if e, ok := v.(*arrayElements); ok {
			return e.b, err
		}
		if err != nil {
			return nil, err
		}
		return json.Marshal(v)
	}
	var trees []string
	for i, call := range []func(string, url.Values, []byte) ([]byte, error){online(cfg), offline, online(team)} {
		var r ArrayCommit
		mustOK(t, json.Unmarshal(must2(call("POST import", url.Values{"bucket": {"mine"}, "prefix": {"z/"}}, nil)), &r))
		trees = append(trees, r.Tree)
		q := url.Values{"tree": {r.Tree}}
		var h ArrayHierarchy
		mustOK(t, json.Unmarshal(must2(call("GET show", q, nil)), &h))
		if len(h.Nodes) != 11 {
			t.Fatalf("%d: %+v", i, h)
		}
		var chk ArrayCheckResult
		mustOK(t, json.Unmarshal(must2(call("GET check", url.Values{"tree": {r.Tree}, "digest": {"1"}, "path": {"plain"}}, nil)), &chk))
		if chk.Arrays[0].Digest != "3ba6b5ea7adadd97fbf92efd8697661cf13f4dfd58edf9e7f735026db0ab71ed" {
			t.Fatalf("%d: %+v", i, chk)
		}
		got := must2(call("GET read", url.Values{"tree": {r.Tree}, "path": {"sharded"}, "region": {"10:12,30:34"}}, nil))
		old, _ := must3(s.ArrayRead(r.Tree, 0, "sharded", "10:12,30:34", false))
		if !bytes.Equal(got, old) || len(got) != 16 {
			t.Fatalf("%d: %x", i, got)
		}
		if _, err := call("POST write", url.Values{"tree": {r.Tree}, "path": {"sharded"}, "region": {"10:12,30:34"}}, bytes.Repeat([]byte{7, 0}, 8)); err != nil {
			t.Fatalf("%d: %v", i, err)
		}
		if got := must2(call("GET read", url.Values{"tree": {r.Tree}, "path": {"sharded"}, "region": {"10:12,30:34"}, "npy": {"1"}}, nil)); !bytes.HasSuffix(got, bytes.Repeat([]byte{7, 0}, 8)) {
			t.Fatalf("%d: %x", i, got)
		}
		x := ArrayChange{Tree: r.Tree, Path: "grp", Pyramid: &ArrayPyramid{Source: "t", Levels: 2, Factors: []int64{1, 2, 2}}}
		if _, err := call("POST change", nil, must2(json.Marshal(x))); err != nil {
			t.Fatalf("%d: %v", i, err)
		}
		var d ArrayDiffResult
		mustOK(t, json.Unmarshal(must2(call("GET diff", url.Values{"tree": {r.Tree}, "generation": {"1"}, "with": {r.Tree}}, nil)), &d))
		if !slices.Equal(d.Added, []string{"grp/1", "grp/2"}) || !slices.ContainsFunc(d.Arrays, func(a *ArrayDiff) bool { return a.Path == "sharded" && a.Elements == 2 }) {
			t.Fatalf("%d: %+v", i, d)
		}
		if (s.ownerOf("tree", r.Tree) != nil) != (i == 2) {
			t.Fatalf("%d: whose is it?", i)
		}
		// Over S3: the metadata, and the index of a shard by a range.
		at := map[bool]syncClientConfig{true: team, false: cfg}[i == 2]
		resp, data, err := at.signAndDo(context.Background(), http.MethodGet, syncObjectPath(treeBucketName(r.Tree, 3), "grp/1/zarr.json"), nil, nil)
		if err != nil || resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"shape"`) {
			t.Fatalf("%d: %v %v %s", i, err, resp, data)
		}
		resp, data, err = at.signAndDo(context.Background(), http.MethodGet, syncObjectPath(treeBucketName(r.Tree, 3), "sharded/c/0/0"), nil, map[string]string{"Range": "bytes=-324"})
		if err != nil || resp.StatusCode != http.StatusPartialContent || len(data) != 20*16+4 {
			t.Fatalf("%d: %v %v %d", i, err, resp, len(data))
		}
	}
	for _, x := range []struct {
		op, q, code string
		cfg         syncClientConfig
	}{
		{"GET show", "tree=" + trees[0], "NoSuch", team},
		{"POST import", "bucket=other&prefix=z/", "NoSuch", team},
		{"GET read", "tree=" + trees[0] + "&path=nothing", "NoSuchArray", cfg},
		{"GET read", "tree=" + trees[0] + "&path=sharded&region=0:200", "InvalidArgument", cfg},
		{"GET read", "tree=" + trees[0] + "&path=grp", "InvalidArgument", cfg},
		{"POST write", "tree=" + trees[0] + "&path=sharded&region=0:1,0:1", "InvalidArgument", cfg},
		{"GET show", "tree=" + trees[0] + "&x=1", "InvalidArgument", cfg},
		{"GET nothing", "", "InvalidArgument", cfg},
	} {
		method, name, _ := strings.Cut(x.op, " ")
		q, _ := url.ParseQuery(x.q)
		resp, data, err := x.cfg.signAndDo(context.Background(), method, zeros3ArrayPrefix+name+"?"+q.Encode(), nil, nil)
		if mustOK(t, err); resp.StatusCode < 400 || !strings.Contains(string(data), x.code) {
			t.Errorf("%+v: %d %s", x, resp.StatusCode, data)
		}
	}
	var disc syncDiscoveryResponse
	resp, data, err := cfg.signAndDo(context.Background(), http.MethodGet, zeros3SyncInfoPath, nil, nil)
	if mustOK(t, err); resp.StatusCode != http.StatusOK || json.Unmarshal(data, &disc) != nil || disc.Arrays != arrayAPIVersion {
		t.Fatalf("discovery: %s", data)
	}
}

// FuzzDF217Metadata: any zarr.json is read or refused, never more.
func FuzzDF217Metadata(f *testing.F) {
	for _, p := range []string{"plain", "gz", "sharded", "half", "grp/t", "scalar", ""} {
		f.Add(must2(os.ReadFile(filepath.Join("testdata/df217/zarr", p, "zarr.json"))))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		n, err := parseArrayNode("a", b)
		if err != nil || n.group || n.opaque != "" {
			return
		}
		if arrayProd(n.shape) < 1<<16 && arrayProd(n.chunk) < 1<<16 {
			n.grid()
			n.keyOf(make([]int64, len(n.shape)))
		}
	})
}

// FuzzDF217Chunk: the bytes of a chunk or shard, whatever they are, decode or fail as damaged.
func FuzzDF217Chunk(f *testing.F) {
	s, err := openStoreWith(f.TempDir(), true, true, true)
	if err != nil {
		f.Fatal(err)
	}
	defer s.Close()
	r := must2(s.ArrayImportDir(context.Background(), "testdata/df217/zarr", "", ""))
	files := must2(s.arrayOpen(r.Tree, 0))
	var arrs []*arrayNode
	for _, p := range []string{"plain", "gz", "sharded", "half", "grp/t", "cplx"} {
		a := must2(files.array(p))
		arrs = append(arrs, a)
		for _, c := range must2(files.cells(a))[:1] {
			f.Add(uint8(len(arrs)-1), must2(files.read(a.fileOf(c))))
		}
	}
	files.close()
	f.Fuzz(func(t *testing.T, which uint8, b []byte) {
		a := arrs[int(which)%len(arrs)]
		var st arrayReadStats
		whole := arrayBox{make([]int64, len(a.chunk)), a.chunk}.sel()
		out := make([]byte, arrayProd(a.chunk)*int64(a.dtype.size))
		err := a.gather(arrayBytes(b), a.chain, a.chunk, make([]int64, len(a.chunk)), whole, out, &st)
		if err != nil && !errors.Is(err, errArrayDamaged) && !errors.Is(err, errArray) {
			t.Fatalf("%v", err)
		}
		if err := a.checkUnits(arrayBytes(b), a.chain, a.chunk, make([]int64, len(a.chunk)), whole, nil, &st); err != nil && !errors.Is(err, errArrayDamaged) && !errors.Is(err, errArray) {
			t.Fatalf("%v", err)
		}
	})
}

// TestDF217Archive: arrays leave a store and come back exact, in a tree bundle (whole and from a base generation)
// and as a host directory that is imported again.
func TestDF217Archive(t *testing.T) {
	s := df163Open(t, t.TempDir())
	r := must2(s.ArrayImportDir(context.Background(), "testdata/df217/zarr", "", ""))
	first := must2(s.ArrayCheck(r.Tree, 0, "", true))
	data := bytes.Repeat([]byte{7, 0, 0, 0, 0, 0, 0, 0}, 4)
	df217Do(t, s, ArrayChange{Tree: r.Tree, Path: "grp/t", Write: &ArrayWrite{Region: "0:2,0:2,0:1", Data: data}})
	head := must2(s.ArrayCheck(r.Tree, 0, "", true))
	digests := func(c *ArrayCheckResult) map[string]string {
		m := map[string]string{}
		for _, a := range c.Arrays {
			m[a.Path] = a.Digest
		}
		return m
	}
	if maps.Equal(digests(first), digests(head)) {
		t.Fatal("the write changed nothing")
	}
	var whole, delta bytes.Buffer
	must2(s.FileTreeBundleExport(r.Tree, first.Generation, 0, &whole))
	must2(s.FileTreeBundleExport(r.Tree, 0, first.Generation, &delta))
	if delta.Len() >= whole.Len()/2 {
		t.Fatalf("the bundle from a base is %d bytes, the whole one %d", delta.Len(), whole.Len())
	}
	s2 := df163Open(t, t.TempDir())
	must2(s2.FileTreeBundleImport(&whole, false))
	if c := must2(s2.ArrayCheck(r.Tree, 0, "", true)); !maps.Equal(digests(c), digests(first)) || c.Damaged != 0 {
		t.Fatalf("whole bundle: %+v", c)
	}
	must2(s2.FileTreeBundleImport(&delta, false))
	if c := must2(s2.ArrayCheck(r.Tree, 0, "", true)); !maps.Equal(digests(c), digests(head)) || c.Damaged != 0 || c.Generation != head.Generation {
		t.Fatalf("bundle from a base: %+v", c)
	}
	// Out to a host directory and in again as a new tree: the same elements.
	rd := must2(s2.FileTreeOpenReader(r.Tree, 0))
	out := filepath.Join(t.TempDir(), "out")
	_, err := rd.Export("", out, false)
	rd.Close()
	if err != nil {
		t.Fatal(err)
	}
	again := must2(s2.ArrayImportDir(context.Background(), out, "", ""))
	if c := must2(s2.ArrayCheck(again.Tree, 0, "", true)); !maps.Equal(digests(c), digests(head)) {
		t.Fatalf("host directory: %+v", c)
	}
}
