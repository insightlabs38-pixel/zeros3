package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

type lr37Mode struct {
	name  string
	id    byte
	level int
}

var lr37Modes = []lr37Mode{
	{"stock", 255, flate.BestSpeed}, {"stock6", 255, flate.DefaultCompression}, {"scale-gate", 254, flate.BestSpeed},
	{"column", lr37Fixed, flate.BestSpeed}, {"shuffle", lr37Shuffle, flate.BestSpeed},
	{"varint", lr37Varint, flate.BestSpeed}, {"xor", lr37Xor, flate.BestSpeed},
	{"dict", lr37Dict, flate.BestSpeed}, {"scale", lr37Scale, flate.BestSpeed},
	{"key", lr37Prefix | lr37Fixed, flate.BestSpeed}, {"key-shuffle", lr37Prefix | lr37Shuffle, flate.BestSpeed},
	{"key-xor", lr37Prefix | lr37Xor, flate.BestSpeed}, {"key-dict", lr37Prefix | lr37Dict, flate.BestSpeed},
	{"key-scale", lr37Prefix | lr37Scale, flate.BestSpeed},
	{"adaptive", lr37Adaptive, flate.BestSpeed}, {"key-adaptive", lr37Prefix | lr37Adaptive, flate.BestSpeed},
}
var lr37CRC = crc32.MakeTable(crc32.Castagnoli)

func lr37PackEntry(t testing.TB, head []byte, raw []byte, level int) []byte {
	var z bytes.Buffer
	w, e := flate.NewWriter(&z, level)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write(raw); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	n := z.Len()
	b := make([]byte, 0, n+45)
	b = append(b, head[:37]...)
	b = binary.LittleEndian.AppendUint32(b, uint32(n))
	b = append(b, z.Bytes()...)
	return binary.LittleEndian.AppendUint32(b, crc32.Checksum(b, lr37CRC))
}
func lr37UnpackEntry(b []byte, head []byte) ([]byte, bool) {
	if len(head) < 37 || len(b) < 45 || !bytes.Equal(b[:37], head[:37]) {
		return nil, false
	}
	n := binary.LittleEndian.Uint32(b[37:41])
	if int(n) != len(b)-45 || crc32.Checksum(b[:len(b)-4], lr37CRC) != binary.LittleEndian.Uint32(b[len(b)-4:]) {
		return nil, false
	}
	z := flate.NewReader(bytes.NewReader(b[41 : len(b)-4]))
	defer z.Close()
	raw, e := io.ReadAll(io.LimitReader(z, 16*1024*1024+1))
	return raw, e == nil && len(raw) <= 16*1024*1024
}
func lr37Raw(m lr37Mode, rows []lr37Row, old []byte) []byte {
	if m.id == 255 {
		return old
	}
	return lr37Encode(rows, m.id)
}
func lr37PackMode(t testing.TB, x lr37Fixture, m lr37Mode) ([]byte, []byte) {
	if m.id != 254 {
		raw := lr37Raw(m, x.rows, x.old)
		if m.id == 255 {
			raw = lr37Old(x.rows)
		}
		return lr37PackEntry(t, x.head, raw, m.level), raw
	}
	raw := lr37Old(x.rows)
	stock := lr37PackEntry(t, x.head, raw, m.level)
	if len(x.rows) < 128 {
		return stock, raw
	}
	alternate := lr37Encode(x.rows, lr37Scale)
	if len(alternate) >= len(raw) {
		return stock, raw
	}
	compact := lr37PackEntry(t, x.head, alternate, m.level)
	if 100*len(compact) <= 92*len(stock) {
		return compact, alternate
	}
	return stock, raw
}

func lr37AllocFile(t testing.TB, dir string, b []byte) int64 {
	t.Helper()
	p := filepath.Join(dir, "frame")
	if e := os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
	fi, e := os.Stat(p)
	if e != nil {
		t.Fatal(e)
	}
	s, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		t.Fatal("missing Linux file blocks")
	}
	return s.Blocks * 512
}

type lr37Fixture struct {
	name             string
	rows             []lr37Row
	old, head, frame []byte
}

func lr37NativeInputs(t testing.TB, split string) []lr37Fixture {
	dir := filepath.Join(os.Getenv("LR37_CAPTURE"), split)
	fs, e := filepath.Glob(filepath.Join(dir, "*.raw"))
	if e != nil || len(fs) == 0 {
		t.Fatalf("no %s captures in %s: %v", split, dir, e)
	}
	out := make([]lr37Fixture, 0, len(fs))
	for _, f := range fs {
		q := strings.TrimSuffix(f, ".raw")
		raw, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		framed, e := os.ReadFile(q + ".rgpc")
		if e != nil {
			t.Fatal(e)
		}
		r, ok := lr37OldRead(raw)
		orig, ok2 := lr37UnpackEntry(framed, framed)
		if !ok || !ok2 || !bytes.Equal(orig, raw) || !bytes.Equal(lr37Old(r), raw) {
			t.Fatalf("bad incumbent %s", q)
		}
		out = append(out, lr37Fixture{filepath.Base(q), r, raw, framed[:37], framed})
	}
	return out
}
func lr37Synthetic(n int, kind string) lr37Fixture {
	g := rand.New(rand.NewPCG(uint64(n+37), 27037))
	rows := make([]lr37Row, n)
	edge := []uint64{0, 1, 1 << 63, 1<<63 | 1, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff8123456789080, 0x7ff0000000000009, math.Float64bits(-28.23), math.Float64bits(13569.4431), math.Float64bits(0.1), 0xfffffffffffffffe}
	for i := range rows {
		r := &rows[i]
		binary.LittleEndian.PutUint64(r.key[:8], g.Uint64())
		binary.LittleEndian.PutUint64(r.key[8:], g.Uint64())
		r.whole = 1
		switch kind {
		case "repeat":
			r.a, r.b = math.Float64bits(float64(i%18)*.01), math.Float64bits(float64(i%28)*.125)
		case "decimal":
			r.a, r.b = math.Float64bits(float64(19001+(i%70000))/100), math.Float64bits(float64((i*87)%19081)/1000)
		case "edge":
			r.a, r.b = edge[i%len(edge)], edge[(i*7+1)%len(edge)]
			r.whole = byte(i % 2)
		case "noisy":
			r.a, r.b = g.Uint64(), g.Uint64()
			r.whole = byte(i % 2)
		}
	}
	if kind != "decimal" {
		slices.SortFunc(rows, func(a, b lr37Row) int { return bytes.Compare(a.key[:], b.key[:]) })
	}
	h := make([]byte, 37)
	copy(h, "ZRC1R")
	return lr37Fixture{fmt.Sprintf("%s-%d", kind, n), rows, lr37Old(rows), h, nil}
}
func lr37ModesWanted(t testing.TB) []lr37Mode {
	s := os.Getenv("LR37_MODES")
	if s == "" {
		return lr37Modes
	}
	wanted := strings.Split(s, ",")
	var out []lr37Mode
	for _, w := range wanted {
		for _, m := range lr37Modes {
			if m.name == w {
				out = append(out, m)
				break
			}
		}
	}
	if len(out) != len(wanted) {
		t.Fatalf("unrecognized modes: %s", s)
	}
	return out
}
func TestLR37Screen(t *testing.T) {
	split := os.Getenv("LR37_SPLIT")
	if split == "" {
		t.Skip("set training or heldout capture split")
	}
	var f []lr37Fixture
	if split == "controls" {
		f = append(f, lr37Synthetic(0, "edge"), lr37Synthetic(1, "edge"))
		for _, n := range []int{127, 1024, 1 << 17} {
			for _, m := range []string{"repeat", "decimal", "edge", "noisy"} {
				f = append(f, lr37Synthetic(n, m))
			}
		}
	} else {
		f = lr37NativeInputs(t, split)
	}
	for _, x := range f {
		t.Run(x.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, m := range lr37ModesWanted(t) {
				frame, raw := lr37PackMode(t, x, m)
				gotRaw, ok := lr37UnpackEntry(frame, x.head)
				got, ok2 := lr37Decode(gotRaw)
				if !ok || !ok2 || !slices.Equal(got, x.rows) {
					t.Fatalf("non-exact reconstruction %s/%s", x.name, m.name)
				}
				if m.name == "stock" && x.frame != nil && !bytes.Equal(frame, x.frame) {
					t.Fatal("stock wrapper did not reproduce native bytes")
				}
				a := lr37AllocFile(t, dir, frame)
				t.Logf("LR37SIZE split=%s family=%s rows=%d variant=%s frame=%d alloc=%d raw=%d sha=%x", split, x.name, len(x.rows), m.name, len(frame), a, len(raw), sha256.Sum256(frame))
			}
		})
	}
}
func TestLR37ShortControls(t *testing.T) {
	x := lr37Synthetic(513, "edge")
	for _, m := range lr37Modes[2:] {
		if m.id >= 254 {
			continue
		}
		raw := lr37Raw(m, x.rows, x.old)
		for _, n := range []int{0, 1, 2, 3, 4, 5, 6, len(raw) / 2, len(raw) - 1} {
			if got, ok := lr37Decode(raw[:n]); ok && !(n == 1 && len(got) == 0) {
				t.Fatalf("accepted incomplete %s len=%d", m.name, n)
			}
		}
		invalid := append([]byte{0, 'R', '3', m.id}, binary.AppendUvarint(nil, lr37RowCap+1)...)
		if _, ok := lr37Decode(invalid); ok {
			t.Fatal("accepted excessive row count")
		}
		if _, ok := lr37Decode(append(bytes.Clone(raw), 0)); ok {
			t.Fatal("accepted surplus data")
		}
		frame := lr37PackEntry(t, x.head, raw, m.level)
		frame[len(frame)-1] ^= 1
		if _, ok := lr37UnpackEntry(frame, x.head); ok {
			t.Fatal("a damaged CRC was not discarded")
		}
		for _, n := range []int{0, 1, 44, len(frame) - 1} {
			if _, ok := lr37UnpackEntry(frame[:n], x.head); ok {
				t.Fatal("short physical frame accepted")
			}
		}
	}
}

type lr37Cost struct {
	a, b  uint64
	whole bool
}

func lr37CostOf(v lr37Row) lr37Cost { return lr37Cost{v.a, v.b, v.whole != 0} }

func lr37OldMap(raw []byte, pre bool) (map[[16]byte]lr37Cost, bool) {
	r := lr37Reader{b: raw}
	n := r.count(lr37RowCap)
	if r.bad || n > len(r.b)/19 {
		return nil, false
	}
	var rows map[[16]byte]lr37Cost
	if pre {
		rows = make(map[[16]byte]lr37Cost, n)
	} else {
		rows = make(map[[16]byte]lr37Cost)
	}
	for range n {
		var v lr37Row
		copy(v.key[:], r.take(16))
		v.a, v.b = r.u(), r.u()
		flag := r.u()
		if flag > 1 {
			r.bad = true
		}
		v.whole = byte(flag)
		rows[v.key] = lr37CostOf(v)
	}
	return rows, !r.bad && len(r.b) == 0
}

var lr37WireSink []byte
var lr37MapSink map[[16]byte]lr37Cost

func BenchmarkLR37File(b *testing.B) {
	split := os.Getenv("LR37_SPLIT")
	var f []lr37Fixture
	if split == "controls" {
		for _, kind := range []string{"decimal", "noisy", "repeat"} {
			f = append(f, lr37Synthetic(1<<17, kind))
		}
	} else {
		f = lr37NativeInputs(b, split)
	}
	for _, x := range f {
		for _, m := range lr37ModesWanted(b) {
			frame, _ := lr37PackMode(b, x, m)
			b.Run(x.name+"/"+m.name+"/encode", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					lr37WireSink, _ = lr37PackMode(b, x, m)
				}
			})
			for _, pre := range []bool{false, true} {
				name := "decode"
				if pre {
					name = "decode-prealloc"
				}
				if pre && m.name != "stock" {
					continue
				}
				b.Run(x.name+"/"+m.name+"/"+name, func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						raw, yes := lr37UnpackEntry(frame, x.head)
						if !yes {
							b.Fatal("decode envelope failed")
						}
						if !bytes.HasPrefix(raw, lr37Magic) {
							out, ok := lr37OldMap(raw, pre)
							if !ok {
								b.Fatal("old decode failed")
							}
							lr37MapSink = out
							continue
						}
						rows, ok := lr37Decode(raw)
						if !ok {
							b.Fatal("new decode failed")
						}
						out := make(map[[16]byte]lr37Cost, len(rows))
						for _, row := range rows {
							out[row.key] = lr37CostOf(row)
						}
						lr37MapSink = out
					}
				})
			}
		}
	}
}
