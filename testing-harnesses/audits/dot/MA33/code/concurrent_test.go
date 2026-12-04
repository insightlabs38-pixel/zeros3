package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestMA33Concurrent(t *testing.T) {
	for _, a := range ma33Archives(t) {
		if a.name != "multi" && a.name != "lua" && a.name != "text" {
			continue
		}
		for j := 0; j < 4; j++ {
			t.Run(fmt.Sprintf("%s-%d", a.name, j), func(t *testing.T) {
				t.Parallel()
				h, st, e := splitTranslationGzip(a.gz)
				if e != nil {
					t.Fatal(e)
				}
				wire := a.gz[h : len(a.gz)-8]
				out, e := st.Bytes()
				if e != nil || !bytes.Equal(out, wire) {
					t.Fatalf("independent parser shared state: %v", e)
				}
				w := repDFNewWindow(32768)
				var replay bytes.Buffer
				sink := &ma33Sink{w: w, wr: repDFNewStreamWriter(&replay)}
				res, e := repDFStreamParse(bytes.NewReader(wire), w, sink, repDFOptions{})
				if e != nil {
					t.Fatal(e)
				}
				if e = sink.wr.Finish(res.TailPadBits, res.TailPadLen); e != nil || !bytes.Equal(replay.Bytes(), wire) {
					t.Fatalf("concurrent writer mismatch: %v", e)
				}
			})
		}
	}
}

// The generator only constructs ordinary legal matches with an initialized
// history. It is not a malformed archive or parser vulnerability test.
func FuzzMA33ValidMatch(f *testing.F) {
	for _, v := range [][4]uint32{{1, 258, 32767, 0}, {2, 258, 1, 12}, {32768, 258, 32767, 1}, {32765, 258, 19, 44}, {7, 3, 258, 811}, {31, 16, 32756, 12}} {
		f.Add(v[0], v[1], v[2], v[3])
	}
	f.Fuzz(func(t *testing.T, d0, n0, pos0, seed uint32) {
		const sz = 32768
		d, n, pos := 1+int((d0-1)%sz), int(n0%259), int(pos0%sz)
		r := rand.New(rand.NewPCG(1271, uint64(seed)))
		a, z := repDFNewWindow(sz), repDFNewWindow(sz)
		for i := range a.buf {
			a.buf[i] = byte(r.Uint64())
		}
		copy(z.buf, a.buf)
		a.n, z.n = int64(2*sz+pos), int64(2*sz+pos)
		a.Copy(d, n)
		ma33ByteRing(z, d, n)
		if a.n != z.n || !bytes.Equal(a.buf, z.buf) {
			t.Fatalf("initial offset=%d distance=%d length=%d", pos, d, n)
		}
	})
}
