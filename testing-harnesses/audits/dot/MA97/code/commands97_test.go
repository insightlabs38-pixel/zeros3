package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"reflect"
	"testing"
)

func ma97Err(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
func ma97Compared(t testing.TB, p []byte, lim repSNLimits) ([]byte, []repSNCmd) {
	t.Helper()
	x, a, e := repSNParse(p, lim)
	y, b, f := ma97OriginalParse(p, lim)
	if ma97Err(e) != ma97Err(f) || !bytes.Equal(x, y) || !reflect.DeepEqual(a, b) {
		t.Fatal("parse changed", len(p), lim, e, f, len(x), len(y), len(a), len(b))
	}
	if e != nil {
		return nil, nil
	}
	w := repSNMarshal(a)
	if !bytes.Equal(w, ma97OriginalMarshal(b)) {
		t.Fatal("marshal changed")
	}
	j, k := repSNUnmarshal(w, int64(len(x)), lim)
	m, n := ma97OriginalUnmarshal(w, int64(len(x)), lim)
	if ma97Err(k) != ma97Err(n) || !reflect.DeepEqual(j, m) || !reflect.DeepEqual(j, a) {
		t.Fatal("unmarshal changed", k, n)
	}
	var dst bytes.Buffer
	if e = repSNReplay(&dst, x, j); e != nil || !bytes.Equal(dst.Bytes(), p) {
		t.Fatal("replay changed", e)
	}
	return x, a
}

type ma97Writer struct {
	calls, fail int
	bytes.Buffer
}

var ma97Stop = errors.New("writer stopped")

func (w *ma97Writer) Write(b []byte) (int, error) {
	w.calls++
	if w.calls == w.fail {
		return 0, ma97Stop
	}
	return w.Buffer.Write(b)
}

func ma97Control(seed, n, offset, lenCopy, kind, extra int) []byte {
	tot := n + lenCopy
	p := binary.AppendUvarint(nil, uint64(tot))
	if extra == 0 {
		p = append(p, byte(n-1)<<2)
	} else {
		p = append(p, byte(59+extra)<<2)
		for i := 0; i < extra; i++ {
			p = append(p, byte((n-1)>>(8*i)))
		}
	}
	for i := 0; i < n; i++ {
		p = append(p, byte((i*13)^(i>>3)^seed))
	}
	switch kind {
	case 1:
		p = append(p, byte((offset>>8)<<5|(lenCopy-4)<<2|1), byte(offset))
	case 2:
		p = binary.LittleEndian.AppendUint16(append(p, byte((lenCopy-1)<<2|2)), uint16(offset))
	case 3:
		p = binary.LittleEndian.AppendUint32(append(p, byte((lenCopy-1)<<2|3)), uint32(offset))
	}
	return p
}

func TestMA97Control(t *testing.T) {
	r := rand.New(rand.NewSource(97097))
	hash := sha256.New()
	total := 0
	for _, n := range []int{1, 2, 3, 7, 8, 15, 16, 31, 32, 59, 60, 61, 127, 128, 255, 256, 257, 1025, 2047, 2048, 65535, 65536, 65537} {
		for kind := 1; kind <= 3; kind++ {
			for trial := 0; trial < 32; trial++ {
				off := 1 + r.Intn(n)
				if trial%4 == 0 {
					off = 1 + trial/4
					if off > n {
						off = n
					}
				}
				if kind == 1 && off >= 2048 {
					off = 2047
				}
				if kind == 2 && off >= 65536 {
					off = 65535
				}
				ln := 1 + r.Intn(64)
				if kind == 1 {
					ln = 4 + r.Intn(8)
				}
				extra := int(repSNminForm(uint32(n)))
				if trial%4 >= 2 {
					extra = extra + 1 + r.Intn(4-extra)
				}
				payload := ma97Control(trial, n, off, ln, kind, extra)
				d, cs := ma97Compared(t, payload, repSNLimits{})
				if len(d) != n+ln || len(cs) != 2 {
					t.Fatal("control parse failed")
				}
				hash.Write(d)
				hash.Write(repSNMarshal(cs))
				if n <= 257 {
					// Writer failure and first mismatch must have the same ordering.
					for _, i := range []int{-1, n, n + ln/2, n + ln - 1} {
						c := bytes.Clone(d)
						if i >= 0 {
							c[i] ^= 0x80
						}
						for fail := 0; fail <= 5; fail++ {
							a, b := &ma97Writer{fail: fail}, &ma97Writer{fail: fail}
							e, f := repSNReplay(a, c, cs), ma97OriginalReplay(b, c, cs)
							if ma97Err(e) != ma97Err(f) || a.calls != b.calls || !bytes.Equal(a.Bytes(), b.Bytes()) {
								t.Fatal("write ordering", n, ln, off, i, fail, e, f)
							}
						}
					}
				}
				total++
			}
		}
	}
	for _, x := range []uint64{0, 1, 127, 128, 16383, 16384, 1<<63 - 1, 1 << 63, ^uint64(0)} {
		if repSNuvLen(x) != ma97OriginaluvLen(x) {
			t.Fatal("length", x)
		}
	}
	t.Logf("controls=%d forms and failure ordering exact=%x", total, hash.Sum(nil))
}
func TestMA97Physical(t *testing.T) {
	govern := repSNLimits{}
	f := sha256.New()
	for _, k := range []string{"fare", "mixed", "pressure"} {
		p := ma96Read(t, k+".snappy")
		d, c := ma97Compared(t, p, govern)
		if !bytes.Equal(d, ma96Read(t, k+".body")) {
			t.Fatal(k)
		}
		wire := repSNMarshal(c)
		count := [4]int{}
		overlaps := 0
		for _, v := range c {
			count[v.Kind]++
			if v.Kind != 0 && v.Off < v.Len {
				overlaps++
			}
		}
		_, _ = f.Write(wire)
		for _, always := range []bool{false, true} {
			codec := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
			codec.NoPredict = always
			body, r, e := codec.Analyze(p, int64(len(d)))
			if e != nil || !bytes.Equal(body, d) || (always && (r.ID != repPQCompSnapCmds || !bytes.Equal(r.Cmds, wire))) {
				t.Fatal(k, always, e, r.ID)
			}
		}
		t.Logf("%s cmds=%v overlaps=%d wire=%d", k, count, overlaps, len(wire))
	}
	for _, name := range ma96Native {
		for _, p := range ma96Pages(t, name) {
			d, cs := ma97Compared(t, p.packed, govern)
			if !bytes.Equal(d, p.raw) {
				t.Fatal(name)
			}
			_, _ = f.Write(repSNMarshal(cs))
		}
	}
	for _, n := range []int{1, 16, 65536} {
		// Deliberately four-byte literal length encoding: strictly legal but
		// not produced by the four available minimal literal encoders.
		p := ma97Control(n, n, 1, 17, 3, 4)
		d, cs := ma97Compared(t, p, govern)
		codec := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
		body, r, e := codec.Analyze(p, int64(len(d)))
		if e != nil || r.ID != repPQCompSnapCmds || !bytes.Equal(body, d) || !bytes.Equal(r.Cmds, repSNMarshal(cs)) {
			t.Fatal("natural prediction miss", n, e, r.ID)
		}
	}
	t.Logf("native recipes=%x", f.Sum(nil))
}
func FuzzMA97Differential(f *testing.F) {
	f.Add([]byte{0})
	f.Add(ma97Control(875, 16, 8, 37, 3, 2))
	f.Add(ma97Control(97, 8, 7, 11, 1, 0))
	f.Fuzz(func(t *testing.T, p []byte) {
		if len(p) > 4096 {
			return
		}
		ma97Compared(t, p, repSNLimits{MaxDecoded: 1 << 14, MaxCommands: 1 << 10})
		for _, n := range []int64{0, 8, 32, 512} {
			v, e := repSNUnmarshal(p, n, repSNLimits{MaxCommands: 128})
			w, d := ma97OriginalUnmarshal(p, n, repSNLimits{MaxCommands: 128})
			if ma97Err(e) != ma97Err(d) || !reflect.DeepEqual(v, w) {
				t.Fatal("recipe", n, e, d)
			}
		}
	})
}

var ma97Sink int

func BenchmarkMA97(b *testing.B) {
	for _, name := range []string{"fare", "mixed", "pressure", "overlap", "miss"} {
		var p, d []byte
		if name == "overlap" {
			d = bytes.Repeat([]byte("zip!"), 32771)
			p = repSNEncodeFragments(d, repSNEncodeRef)
		} else if name == "miss" {
			p = ma97Control(97, 65536, 1, 64, 3, 4)
			var e error
			d, _, e = repSNParse(p, repSNLimits{})
			if e != nil {
				b.Fatal(e)
			}
		} else {
			p = ma96Read(b, name+".snappy")
			d = ma96Read(b, name+".body")
		}
		x, c, e := repSNParse(p, repSNLimits{})
		if e != nil || !bytes.Equal(x, d) {
			b.Fatal(name, e)
		}
		w := repSNMarshal(c)
		lanes := []string{"parse", "marshal", "unmarshal", "replay_io", "explicit", "auto", "forced"}
		for _, lane := range lanes {
			b.Run(fmt.Sprintf("%s/%s", name, lane), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(d)))
				z := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
				for b.Loop() {
					switch lane {
					case "parse":
						x, c, e := repSNParse(p, repSNLimits{})
						if e != nil {
							b.Fatal(e)
						}
						ma97Sink += len(x) + len(c)
					case "marshal":
						ma97Sink += len(repSNMarshal(c))
					case "unmarshal":
						y, e := repSNUnmarshal(w, int64(len(d)), repSNLimits{})
						if e != nil {
							b.Fatal(e)
						}
						ma97Sink += len(y)
					case "replay_io":
						if e := repSNReplay(io.Discard, d, c); e != nil {
							b.Fatal(e)
						}
					case "explicit":
						y, e := z.Replay(repPQCompRec{ID: repPQCompSnapCmds, Cmds: w}, d)
						if e != nil {
							b.Fatal(e)
						}
						ma97Sink += len(y)
					default:
						z.NoPredict = lane == "forced"
						y, r, e := z.Analyze(p, int64(len(d)))
						if e != nil {
							b.Fatal(e)
						}
						ma97Sink += len(y) + len(r.Cmds)
					}
				}
			})
		}
	}
}
