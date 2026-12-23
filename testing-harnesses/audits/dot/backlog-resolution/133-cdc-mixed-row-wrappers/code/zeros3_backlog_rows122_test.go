package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

type rows122Layout struct {
	w      int
	fields []int
}

func rows122Infer(b []byte) int {
	if len(b) < 8192 {
		return 0
	}
	n := min(len(b), 32768)
	best := 0
	score := -1.0
	for w := 4; w <= 128; w++ {
		same := 0
		for i := w; i < n; i++ {
			if b[i] == b[i-w] {
				same++
			}
		}
		v := float64(same)/float64(n-w) - float64(w)*0.00035
		if v > score {
			score = v
			best = w
		}
	}
	return best
}
func rows122Split(b []byte, w int, fields []int) [][]byte {
	if w == 0 {
		return [][]byte{bytes.Clone(b)}
	}
	rows := len(b) / w
	out := make([][]byte, 0, len(fields)+1)
	col := 0
	for _, n := range fields {
		v := make([]byte, rows*n)
		for i := 0; i < rows; i++ {
			copy(v[i*n:], b[i*w+col:i*w+col+n])
		}
		out = append(out, v)
		col += n
	}
	if col != w {
		panic("layout")
	}
	if len(b)%w != 0 {
		out = append(out, bytes.Clone(b[rows*w:]))
	}
	return out
}
func rows122Join(parts [][]byte, w int, fields []int, size int) []byte {
	if w == 0 {
		if len(parts) != 1 || len(parts[0]) != size {
			return nil
		}
		return parts[0]
	}
	rows := size / w
	n := rows * w
	out := make([]byte, size)
	col := 0
	for i, k := range fields {
		if i >= len(parts) || len(parts[i]) != rows*k {
			return nil
		}
		for j := 0; j < rows; j++ {
			copy(out[j*w+col:j*w+col+k], parts[i][j*k:(j+1)*k])
		}
		col += k
	}
	if col != w {
		return nil
	}
	if n < size {
		if len(parts) != len(fields)+1 || len(parts[len(fields)]) != size-n {
			return nil
		}
		copy(out[n:], parts[len(fields)])
	} else if len(parts) != len(fields) {
		return nil
	}
	return out
}
func rows122InferFields(b []byte, w int) []int {
	if w == 0 {
		return nil
	}
	rows := min(len(b)/w, 256)
	if rows < 8 {
		return []int{w}
	}
	// Sample projected to a 64KiB row group, with each extra native
	// record charged a conservative header/digest allowance.
	dp := make([]int64, w+1)
	prev := make([]int, w+1)
	for i := 1; i <= w; i++ {
		dp[i] = 1 << 62
	}
	for i := 1; i <= w; i++ {
		for _, k := range []int{1, 2, 3, 4, 6, 8} {
			j := i - k
			if j < 0 {
				continue
			}
			p := make([]byte, rows*k)
			for a := 0; a < rows; a++ {
				copy(p[a*k:], b[a*w+j:a*w+i])
			}
			v := packDeflateLen(p)*int64(max(1, (64<<10)/w))/int64(rows) + 96
			if dp[j]+v < dp[i] {
				dp[i] = dp[j] + v
				prev[i] = k
			}
		}
	}
	var out []int
	for i := w; i > 0; {
		k := prev[i]
		if k <= 0 {
			panic("field coverage")
		}
		out = append(out, k)
		i -= k
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

type rows122Part struct {
	ids [][32]byte
	sha [32]byte
	n   int
}

func rows122Pack(t *testing.T, s *Store, data []byte, layout rows122Layout, mode string) {
	t.Helper()
	w, fields := layout.w, layout.fields
	block := 64 << 10
	if w > 0 {
		block = block / w * w
	}
	comp := newPackCompressor()
	comp.static = true
	comp.num = true
	builder, e := s.newPackBuilder(tierHot, comp, 128)
	if e != nil {
		t.Fatal(e)
	}
	var parts []rows122Part
	seen := map[[32]byte]bool{}
	at, cpu := time.Now(), heat93CPU()
	for off := 0; off < len(data); off += block {
		raw := data[off:min(off+block, len(data))]
		components := rows122Split(raw, w, fields)
		// Pure byte-plane order uses one native record, not a component per plane.
		if mode == "planes" {
			var z bytes.Buffer
			for _, p := range components {
				z.Write(p)
			}
			components = [][]byte{z.Bytes()}
		}
		row := rows122Part{sha: sha256.Sum256(raw), n: len(raw)}
		for _, p := range components {
			if len(p) == 0 {
				continue
			}
			id := sha256.Sum256(p)
			row.ids = append(row.ids, id)
			if !seen[id] {
				seen[id] = true
				builder.Add(id, p)
			}
		}
		parts = append(parts, row)
	}
	path, _, e := builder.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	encWall, encCPU := time.Since(at), heat93CPU()-cpu
	whole := sha256.Sum256(data)
	recipe := []byte("RW122")
	recipe = binary.AppendUvarint(recipe, uint64(w))
	recipe = binary.AppendUvarint(recipe, uint64(len(fields)))
	for _, n := range fields {
		recipe = binary.AppendUvarint(recipe, uint64(n))
	}
	if mode == "planes" {
		recipe = append(recipe, 1)
	} else {
		recipe = append(recipe, 0)
	}
	recipe = binary.AppendUvarint(recipe, uint64(len(data)))
	recipe = append(recipe, whole[:]...)
	recipe = binary.AppendUvarint(recipe, uint64(len(parts)))
	for _, p := range parts {
		recipe = append(recipe, p.sha[:]...)
		recipe = binary.AppendUvarint(recipe, uint64(p.n))
		recipe = binary.AppendUvarint(recipe, uint64(len(p.ids)))
		for _, id := range p.ids {
			recipe = append(recipe, id[:]...)
		}
	}
	// Parse actual serialized layout and the ordered, original block witnesses.
	d := recipe[5:]
	read := func() int {
		v, k := binary.Uvarint(d)
		if k <= 0 {
			t.Fatal("recipe integer")
		}
		d = d[k:]
		return int(v)
	}
	if read() != w || read() != len(fields) {
		t.Fatal("recipe layout")
	}
	for _, n := range fields {
		if read() != n {
			t.Fatal("field width")
		}
	}
	if (d[0] == 1) != (mode == "planes") {
		t.Fatal("recipe mode")
	}
	d = d[1:]
	if read() != len(data) || !bytes.Equal(d[:32], whole[:]) {
		t.Fatal("recipe identity")
	}
	d = d[32:]
	if read() != len(parts) {
		t.Fatal("recipe block count")
	}
	for _, p := range parts {
		if !bytes.Equal(d[:32], p.sha[:]) {
			t.Fatal("recipe block digest")
		}
		d = d[32:]
		if read() != p.n || read() != len(p.ids) {
			t.Fatal("recipe block shape")
		}
		for _, id := range p.ids {
			if !bytes.Equal(d[:32], id[:]) {
				t.Fatal("recipe component")
			}
			d = d[32:]
		}
	}
	if len(d) != 0 {
		t.Fatal("recipe tail")
	}
	info, entries, e := verifyPackFile(path)
	if e != nil || len(entries) != len(seen) {
		t.Fatal("physical pack", e)
	}
	idx := map[[32]byte]packEntry{}
	var codecs [256]int
	for _, pe := range entries {
		idx[pe.sha] = pe
		codecs[pe.codec]++
	}
	st := &packState{packs: []packInfo{info}}
	readBlock := func(i int) ([]byte, int64) {
		p := parts[i]
		var z [][]byte
		var logical int64
		for _, id := range p.ids {
			pe, ok := idx[id]
			if !ok {
				t.Fatal("component absent")
			}
			v, e := st.readPacked(id, packLoc{pack: 0, tier: tierHot, codec: pe.codec, stored: pe.stored, logical: pe.logical, off: pe.off})
			if e != nil {
				t.Fatal(e)
			}
			z = append(z, v)
			logical += int64(pe.stored) + pe.recHdr()
		}
		if mode == "planes" {
			v := z[0]
			z = nil
			pos := 0
			for _, n := range fields {
				k := p.n / w * n
				z = append(z, v[pos:pos+k])
				pos += k
			}
			if pos < len(v) {
				z = append(z, v[pos:])
			}
		}
		raw := rows122Join(z, w, fields, p.n)
		if len(raw) != p.n || sha256.Sum256(raw) != p.sha || !bytes.Equal(raw, data[i*block:i*block+p.n]) {
			t.Fatal("native exact row block")
		}
		return raw, logical
	}
	full := sha256.New()
	for i := range parts {
		p, _ := readBlock(i)
		full.Write(p)
	}
	if !bytes.Equal(full.Sum(nil), whole[:]) {
		t.Fatal("whole exact")
	}
	rng := rand.New(rand.NewPCG(122, 2))
	at, cpu = time.Now(), heat93CPU()
	var fetched int64
	for range 32 {
		i := rng.IntN(len(parts))
		p, n := readBlock(i)
		k := min(4096, len(p))
		off := rng.IntN(len(p) - k + 1)
		if !bytes.Equal(p[off:off+k], data[i*block+off:i*block+off+k]) {
			t.Fatal("actual range")
		}
		fetched += n
	}
	t.Logf("mode=%s stride=%d fields=%v decoded=%d pack=%d recipe=%d total=%d numeric=%d static=%d records=%d encodeCPU=%s encodeWall=%s rangeCPU=%s rangeWall=%s fetched=%d SHA=%x", mode, w, fields, len(data), info.size, len(recipe), info.size+int64(len(recipe)), codecs[packCodecNum], codecs[packCodecStatic], len(entries), encCPU, encWall, heat93CPU()-cpu, time.Since(at), fetched, whole)
}
func TestBacklogRows122(t *testing.T) {
	root := os.Getenv("ZEROS3_ROWS122_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "*.bin"))
	if e != nil || len(files) < 3 {
		t.Fatal("fixtures", e)
	}
	sort.Strings(files)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, p := range files {
		t.Run(filepath.Base(p), func(t *testing.T) {
			data, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			if len(data) < 16<<10 {
				t.Log("tiny producer fixture retained; below mixed-record experiment floor")
				return
			}
			base := strings.TrimSuffix(p, ".bin")
			ss := strings.Split(base, "-")
			w, e := strconv.Atoi(ss[len(ss)-1])
			if e != nil || w <= 0 {
				t.Fatal(e)
			}
			schema, e := os.ReadFile(base + ".schema")
			if e != nil {
				t.Fatal(e)
			}
			var fields []int
			for _, x := range strings.Split(strings.TrimSpace(string(schema)), ",") {
				v, e := strconv.Atoi(x)
				if e != nil {
					t.Fatal(e)
				}
				fields = append(fields, v)
			}
			// Fixed row-aligned ordinary byte packing is the raw control; the mode
			// w=0 below retains 64KiB standard records independent of schema.
			rows122Pack(t, s, data, rows122Layout{}, "raw")
			ones := make([]int, w)
			for i := range ones {
				ones[i] = 1
			}
			rows122Pack(t, s, data, rows122Layout{w, ones}, "planes")
			rows122Pack(t, s, data, rows122Layout{w, fields}, "declared-fields")
			inferred := rows122Infer(data)
			auto := rows122InferFields(data, inferred)
			t.Logf("known_stride=%d inferred_stride=%d inferred_fields=%v", w, inferred, auto)
			if inferred > 0 {
				rows122Pack(t, s, data, rows122Layout{inferred, auto}, "inferred-fields")
			}
		})
	}
}
