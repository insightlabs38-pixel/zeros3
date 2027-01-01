package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

// Test-only bounded LZ4 block writer. The output buffer is never grown; a
// failed complete block is discarded. Final five bytes are literal.
func spillFast5401(src, dst []byte, tab []uint16) ([]byte, bool) {
	clear(tab)
	dst = dst[:0]
	n := len(src)
	if n == 0 || n > 65536 || len(tab) == 0 || len(tab)&(len(tab)-1) != 0 {
		return nil, false
	}
	put := func(b byte) bool {
		if len(dst) == cap(dst) {
			return false
		}
		dst = append(dst, b)
		return true
	}
	extend := func(n int) bool {
		for n >= 255 {
			if !put(255) {
				return false
			}
			n -= 255
		}
		return put(byte(n))
	}
	data := func(p []byte) bool {
		if len(p) > cap(dst)-len(dst) {
			return false
		}
		dst = append(dst, p...)
		return true
	}
	anchor, i := 0, 0
	for i+12 <= n {
		h := int((binary.LittleEndian.Uint32(src[i:]) * 2654435761) >> uint(32-(bitsLen5401(len(tab))-1)))
		m := int(tab[h]) - 1
		tab[h] = uint16(i + 1)
		if m < 0 || i <= m || i-m > 65535 || !bytes.Equal(src[m:m+4], src[i:i+4]) {
			i++
			continue
		}
		l := 4
		for i+l < n-5 && src[m+l] == src[i+l] {
			l++
		}
		lit := i - anchor
		mc := l - 4
		if !put(byte(min(lit, 15)<<4 | min(mc, 15))) {
			return nil, false
		}
		if lit >= 15 && !extend(lit-15) {
			return nil, false
		}
		if !data(src[anchor:i]) || !put(byte(i-m)) || !put(byte((i-m)>>8)) {
			return nil, false
		}
		if mc >= 15 && !extend(mc-15) {
			return nil, false
		}
		i += l
		anchor = i
	}
	lit := n - anchor
	if !put(byte(min(lit, 15) << 4)) {
		return nil, false
	}
	if lit >= 15 && !extend(lit-15) {
		return nil, false
	}
	if !data(src[anchor:]) {
		return nil, false
	}
	return dst, true
}
func bitsLen5401(n int) int {
	b := 0
	for n > 0 {
		n >>= 1
		b++
	}
	return b
}

// Bounded test-only decode into a preallocated exact output. Independent
// native decoder cross-check is run for every retained compressed block.
func spillRead5401(src, out []byte) ([]byte, error) {
	i, j := 0, 0
	extra := func(v int) (int, bool) {
		if v < 15 {
			return v, true
		}
		for i < len(src) {
			x := int(src[i])
			i++
			if v > len(out)-x {
				return 0, false
			}
			v += x
			if x != 255 {
				return v, true
			}
		}
		return 0, false
	}
	for i < len(src) {
		tok := src[i]
		i++
		n, ok := extra(int(tok >> 4))
		if !ok || n > len(src)-i || n > len(out)-j {
			return nil, fmt.Errorf("literal bounds")
		}
		copy(out[j:], src[i:i+n])
		i += n
		j += n
		if i == len(src) {
			if j != len(out) {
				return nil, fmt.Errorf("output length")
			}
			return out, nil
		}
		if i+2 > len(src) {
			return nil, fmt.Errorf("offset")
		}
		off := int(binary.LittleEndian.Uint16(src[i:]))
		i += 2
		n, ok = extra(int(tok & 15))
		if !ok || off <= 0 || off > j || n > len(out)-j-4 {
			return nil, fmt.Errorf("match bounds")
		}
		n += 4
		for k := 0; k < n; k++ {
			out[j+k] = out[j+k-off]
		}
		j += n
	}
	return nil, fmt.Errorf("incomplete block")
}

type event5401 struct {
	Project  string `json:"project"`
	Key      string `json:"key"`
	Filename string `json:"filename"`
	SHA      string `json:"sha256"`
	ID       string `json:"id"`
	T        int64  `json:"t"`
	V        int64  `json:"v"`
}

func TestNativeFastSpill5401(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5401"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	var rows []event5401
	sc := bufio.NewScanner(g)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var v event5401
		if e = json.Unmarshal(sc.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, v)
	}
	if e = sc.Err(); e != nil || len(rows) != 21559 {
		t.Fatal(e, len(rows))
	}
	fs := []tqField{{Name: "project", Type: TypedType{Kind: TypedText}}, {Name: "key", Type: TypedType{Kind: TypedText}}, {Name: "filename", Type: TypedType{Kind: TypedText}}, {Name: "sha256", Type: TypedType{Kind: TypedText}}, {Name: "t", Type: TypedType{Kind: TypedInt64}}, {Name: "v", Type: TypedType{Kind: TypedInt64}}, {Name: "id", Type: TypedType{Kind: TypedText}}}
	cs := make([]tqCol, len(fs))
	for i := range fs {
		fs[i].seal()
		cs[i].reset(fs[i].class, len(rows))
		for j := range rows {
			cs[i].state[j] = TypedPresent
		}
	}
	for i, r := range rows {
		for j, x := range []string{r.Project, r.Key, r.Filename, r.SHA} {
			cs[j].b[i] = []byte(x)
		}
		cs[4].n[i] = typedOfInt(r.T)
		cs[5].n[i] = typedOfInt(r.V)
		cs[6].b[i] = []byte(r.ID)
	}
	for _, key := range []int{-1, 0, 2, 4, 5, 6} {
		x := bagSort{fs: fs}
		if key >= 0 {
			x.by = append(x.by, bagOrder{field: key})
		}
		for j := range fs {
			if j != key {
				x.by = append(x.by, bagOrder{field: j})
			}
		}
		actual := make([][]byte, len(rows))
		for i := range rows {
			actual[i] = bytes.Clone(x.encode(cs, i))
		}
		if key >= 0 {
			slices.SortFunc(actual, func(a, b []byte) int { return bytes.Compare(a[bagHead:], b[bagHead:]) })
		}
		for _, size := range []int{16384, 65536} {
			var pages [][]byte
			var p []byte
			for _, v := range actual {
				if len(p) > 0 && len(p)+len(v) > size {
					pages = append(pages, p)
					p = nil
				}
				p = append(p, v...)
			}
			if len(p) > 0 {
				pages = append(pages, p)
			}
			for _, slots := range []int{2048, 4096, 8192} {
				tab := make([]uint16, slots)
				dst := make([]byte, size)
				plain := make([]byte, size)
				var raw, stored, oldExt, newExt, oldLogical int64
				var enc, dec, stockTime time.Duration
				declined := 0
				for _, p := range pages {
					extent := (len(p) + bagBlock - 1) / bagBlock * bagBlock
					oldExt += int64(extent)
					raw += int64(len(p))
					lim := extent - bagBlock - 9
					if lim <= 0 {
						declined++
						newExt += int64(extent)
						stored += int64(len(p))
						oldLogical += int64(len(p))
						continue
					}
					start := time.Now()
					b, ok := spillFast5401(p, dst[:0:lim], tab)
					enc += time.Since(start)
					start = time.Now()
					stock, oldOK := hcLz4z3PredictBlock(hcLz4z3PredDefault, p, 1)
					stockTime += time.Since(start)
					if !oldOK {
						t.Fatal("native predictor")
					}
					oldLogical += int64(min(len(p), len(stock)+9))
					if !ok {
						declined++
						newExt += int64(extent)
						stored += int64(len(p))
						continue
					}
					if len(b) > lim {
						t.Fatal("bounded output")
					}
					start = time.Now()
					got, e := spillRead5401(b, plain[:len(p)])
					dec += time.Since(start)
					if e != nil || !bytes.Equal(got, p) {
						t.Fatal("direct roundtrip", len(p), e)
					}
					n, _, e := hcLz4z3Decode(b, len(p), hcLz4z3Limits{})
					if e != nil || !bytes.Equal(n, p) {
						t.Fatal("native block oracle", e)
					}
					stored += int64(len(b) + 9)
					newExt += int64((len(b) + 9 + bagBlock - 1) / bagBlock * bagBlock)
				}
				t.Logf("order=%d page=%d slots=%d raw=%d stored=%d rawExtent=%d storedExtent=%d nativePredictorLogical=%d declined=%d encode=%s decode=%s nativePredictor=%s scratch=%d", key, size, slots, raw, stored, oldExt, newExt, oldLogical, declined, enc, dec, stockTime, slots*2+size)
			}
		}
	}
}
