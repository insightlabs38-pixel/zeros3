package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

type gate74 struct {
	name   string
	native bool
	fn     func([]byte) bool
}

func h074(h *[256]uint32, n int) float64 {
	if n == 0 {
		return 0
	}
	var a float64
	for _, k := range h {
		if k > 0 {
			a += float64(k) * math.Log2(float64(k))
		}
	}
	return math.Log2(float64(n)) - a/float64(n)
}

// Match probes are exact observations. No absence-of-match inference is safe.
func repeats74(b []byte, stride int, syncSample bool, minMatch int) int {
	if len(b) < 16 {
		return 0
	}
	var vals [2048]uint64
	var at [2048]uint32
	hits := 0
	step := stride
	if syncSample {
		step = 1
	}
	for i := 0; i+8 <= len(b); i += step {
		x := binary.LittleEndian.Uint64(b[i:])
		h := bits.RotateLeft64((x^(x>>33))*0xc2b2ae3d27d4eb4f, 27)
		if syncSample && h&15 != 0 {
			continue
		}
		k := int(h>>32) & (len(vals) - 1)
		if at[k] != 0 && vals[k] == x && i-int(at[k]-1) >= 8 {
			hits++
			if hits >= minMatch {
				return hits
			}
		}
		vals[k], at[k] = x, uint32(i+1)
	}
	return hits
}
func rescue74(stride int, syncSample bool, minMatch int) func([]byte) bool {
	return func(b []byte) bool {
		return lzrcWorthTrying(b) || repeats74(b, stride, syncSample, minMatch) >= minMatch
	}
}
func sample74(b []byte, rescue bool) bool {
	if len(b) < 8192 {
		return lzrcWorthTrying(b)
	}
	var h [256]uint32
	const w = 512
	for i := 0; i < 8; i++ {
		start := i * (len(b) - w) / 7
		for _, x := range b[start : start+w] {
			h[x]++
		}
	}
	if h074(&h, 8*w) < 7.83 {
		return true
	}
	return rescue && repeats74(b, 8, true, 6) >= 6
}
func conditional74(b []byte) bool {
	if lzrcWorthTrying(b) {
		return true
	}
	if repeats74(b, 8, true, 6) >= 6 {
		return true
	}
	var h [256]uint32
	for i := 1; i < len(b); i++ {
		h[byte(b[i]-b[i-1])]++
	}
	return h074(&h, len(b)-1) < 7.50
}

var gates74 = []gate74{
	{"independent", false, nil},
	{"blocked", false, nil},
	{"stock", true, lzrcWorthTrying},
	{"always", true, func([]byte) bool { return true }},
	{"stride-rescue", true, rescue74(8, false, 6)},
	{"sync-rescue", true, rescue74(8, true, 6)},
	{"sample-only", true, func(b []byte) bool { return sample74(b, false) }},
	{"sample-rescue", true, func(b []byte) bool { return sample74(b, true) }},
	{"conditional-rescue", true, conditional74},
	{"cover8", true, coverGate74(8, 15)},
	{"cover16", true, coverGate74(16, 15)},
	{"cover32", true, coverGate74(32, 15)},
	{"cover16-sparse", true, coverGate74(16, 63)},
	{"sample-cover", true, sampledCover74},
	{"sample-predict", true, sampledPredict74},
}

type cell74 struct {
	family, name string
	b            []byte
}

func windows74(t testing.TB, path string, n int) []cell74 {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	s, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	var out []cell74
	if s.Size() < 512 {
		return nil
	}
	for i := range n {
		size := min(int64(1<<(15+i%3)), s.Size())
		at := int64(i) * max(0, s.Size()-size) / int64(max(1, n-1))
		b := make([]byte, size)
		if _, e = f.ReadAt(b, at); e != nil && e != io.EOF {
			t.Fatal(e)
		}
		out = append(out, cell74{filepath.Base(path), fmt.Sprintf("%s@%d+%d", filepath.Base(path), at, size), b})
	}
	return out
}
func assets74(t testing.TB) []cell74 {
	t.Helper()
	var out []cell74
	for _, pat := range strings.Split(os.Getenv("LR74_INPUTS"), ":") {
		if pat == "" {
			continue
		}
		files, e := filepath.Glob(pat)
		if e != nil || len(files) == 0 {
			t.Fatal(pat, e)
		}
		for _, p := range files {
			out = append(out, windows74(t, p, 12)...)
		}
	}
	if os.Getenv("LR74_CONTROL") != "" {
		for j, n := range []int{32768, 65536, 131072, 262144} {
			for i, pat := range []string{"iid", "aligned", "unaligned", "half", "adjacent", "noise-tail", "sparse", "late-copy", "shifted-repeat"} {
				r := rand.New(rand.NewSource(int64(1000 + j*41 + i*131)))
				b := make([]byte, n)
				r.Read(b)
				switch pat {
				case "aligned", "unaligned":
					p := 4096
					if pat == "unaligned" {
						p = 4093
					}
					for k := p; k < n; k++ {
						b[k] = b[k%p]
					}
				case "half":
					copy(b[n/2:], b[:n/2])
				case "adjacent":
					for k := 1; k < n; k++ {
						b[k] = b[k-1] + byte(r.Intn(11)-5)
					}
				case "noise-tail":
					for k := 2048; k < n*3/5; k++ {
						b[k] = b[k%2048]
					}
				case "sparse":
					for k := 0; k < n; k++ {
						if k%31 != 0 {
							b[k] = 0
						}
					}
				case "late-copy":
					for k := n / 2; k+12288 <= n; k += 12288 {
						copy(b[k:k+12288], b[k-12288:k])
					}
				case "shifted-repeat":
					for k := 1024; k+3200 < n; k += 3611 {
						copy(b[k:k+3200], b[9:3209])
					}
				}
				out = append(out, cell74{"@" + pat, fmt.Sprint(n), b})
			}
		}
	}
	if len(out) == 0 {
		t.Fatal("no LR74 inputs")
	}
	return out
}
func sampleRec74(t testing.TB, k byte, b []byte, raw []byte, pos int) (int, int) {
	t.Helper()
	end := min(pos+4096, len(raw))
	if !isBlockedCodec(k) {
		if k == packCodecRaw {
			if !bytes.Equal(b[pos:end], raw[pos:end]) {
				t.Fatal("raw point")
			}
			return end - pos + packRecordHeaderSize, 2
		}
		q, e := decodePackPayload(k, b, uint32(len(raw)), sha256.Sum256(raw), nil)
		if e != nil || !bytes.Equal(raw[pos:end], q[pos:end]) {
			t.Fatal("whole-record inverse", e)
		}
		return len(b) + packRecordHeaderSize, 1
	}
	z, e := parsePackBlocksCodec(k, b, len(b), uint32(len(raw)))
	if e != nil {
		t.Fatal(e)
	}
	var got []byte
	total := packRecordHeaderSize + packBlockHeader + len(z.lens)*packBlockEntry
	reads := 1
	for i := pos >> z.log; i < len(z.lens); i++ {
		lo, hi := z.blockSpan(i, uint32(len(raw)))
		if lo >= end {
			break
		}
		x := int(z.lens[i] &^ packBlockRaw)
		total += x
		reads++
		q := make([]byte, hi-lo)
		if e := z.decodeBlock(i, b[z.offs[i]:z.offs[i]+x], packDictValue{}, q, true, make([]byte, hi-lo)); e != nil {
			t.Fatal("native block", e)
		}
		got = append(got, q[max(pos, lo)-lo:min(end, hi)-lo]...)
	}
	if !bytes.Equal(got, raw[pos:end]) {
		t.Fatal("native point")
	}
	return total, reads
}

type example74 struct {
	raw             cell74
	key             [32]byte
	k               byte
	enc             []byte
	attempts, offer int
	time            int64
}

func pack74(t testing.TB, es []example74) (int64, int64, int, int, int) {
	t.Helper()
	f, e := os.CreateTemp(t.TempDir(), "lr74-*.pack")
	if e != nil {
		t.Fatal(e)
	}
	p := &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), off: packHeaderSize}
	var hdr [packHeaderSize]byte
	putPackHeader(hdr[:])
	p.w.Write(hdr[:])
	seen := map[[32]byte]example74{}
	for _, x := range es {
		if _, ok := seen[x.key]; ok {
			continue
		}
		seen[x.key] = x
		p.addEncoded(x.key, len(x.raw.b), x.enc, x.k)
	}
	path, rows, e := p.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	g, _, e := readPackLayout(bytes.NewReader(b), int64(len(b)))
	if e != nil || len(g) != len(rows) {
		t.Fatal("read pack index", e)
	}
	var price, reads []int
	for _, q := range g {
		old := seen[q.sha]
		record := b[q.off : q.off+uint64(q.stored)]
		orig, e := decodePackPayloadD(q.codec, record, q.logical, q.sha, nil, nil, true)
		if e != nil || !bytes.Equal(orig, old.raw.b) || !bytes.Equal(record, old.enc) {
			t.Fatal("authenticate archive record", old.raw.name, e)
		}
		for j := 0; j < 6; j++ {
			off := j * max(0, len(orig)-4096) / 5
			x, y := sampleRec74(t, q.codec, record, old.raw.b, off)
			price = append(price, x)
			reads = append(reads, y)
		}
	}
	stored := stored74(t, f.Name())
	sort.Ints(price)
	sort.Ints(reads)
	i := (95*len(price)+99)/100 - 1
	return int64(len(b)), stored, len(g), price[i], reads[i]
}
func TestLR74Screen(t *testing.T) {
	tag := os.Getenv("LR74_COHORT")
	if tag == "" {
		tag = "pilot"
	}
	corpus := assets74(t)
	fmt.Println("GATE74\tcohort\tfamily\tcell\tpolicy\tlogical\tstored\tcodec\toffered_blocks\tattempted_blocks\tenc_ns\tsha")
	fmt.Println("ARCH74\tcohort\tfamily\tpolicy\trecords\tpack_B\tallocated_B\tpoint95_bytes\tpoint95_logical_ops")
	for _, policy := range gates74 {
		if m := os.Getenv("LR74_MODES"); m != "" && !strings.Contains(","+m+",", ","+policy.name+",") {
			continue
		}
		c := newPackCompressor()
		c.native = policy.native
		if policy.native || policy.name == "blocked" {
			c.blockLog = nativeBlockLog
		}
		var n, offers int
		if policy.native {
			c.lr74Rule = func(q []byte) bool {
				offers++
				yes := policy.fn(q)
				if yes {
					n++
				}
				return yes
			}
		}
		by := map[string][]example74{}
		for _, x := range corpus {
			n, offers = 0, 0
			start := time.Now()
			raw, k := c.encode(x.b)
			elapsed := time.Since(start).Nanoseconds()
			key := sha256.Sum256(x.b)
			store := bytes.Clone(raw)
			e := example74{raw: x, key: key, enc: store, k: k, attempts: n, offer: offers, time: elapsed}
			by[x.family] = append(by[x.family], e)
			fmt.Printf("GATE74\t%s\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%x\n", tag, x.family, x.name, policy.name, len(x.b), len(store), k, offers, n, elapsed, key)
		}
		names := make([]string, 0, len(by))
		for f := range by {
			names = append(names, f)
		}
		sort.Strings(names)
		for _, f := range names {
			b, alloc, n, b95, r95 := pack74(t, by[f])
			fmt.Printf("ARCH74\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\n", tag, f, policy.name, n, b, alloc, b95, r95)
		}
	}
}
func BenchmarkLR74Gate(b *testing.B) {
	for _, p := range gates74 {
		if p.fn == nil {
			continue
		}
		for _, x := range assets74(b) {
			if len(x.b) != 65536 {
				continue
			}
			b.Run(p.name+"/"+x.family, func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(x.b)))
				for b.Loop() {
					_ = p.fn(x.b)
				}
			})
		}
	}
}
