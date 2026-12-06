package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"sync"
	"testing"
)

type fixture124 struct {
	src   []byte
	sum   [32]byte
	block packBlocks
	st    packState
	loc   packLoc
	path  string
}

func packed124(t testing.TB, native bool, log uint8, blocks int, mixed bool) *fixture124 {
	t.Helper()
	sz := 1 << log
	data := make([]byte, (blocks-1)*sz+701)
	x := uint32(0x29b42a75)
	for i := range data {
		x ^= x << 13
		x ^= x >> 17
		x ^= x << 5
		if mixed && (i/sz)%3 == 1 {
			data[i] = byte(x)
		} else {
			j := (i % sz) % 673
			data[i] = byte((j*117 + j*j%419) >> 2)
		}
	}
	f, err := os.CreateTemp(t.TempDir(), "span124-*.pack")
	if err != nil {
		t.Fatal(err)
	}
	w := &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), off: packHeaderSize}
	var h [packHeaderSize]byte
	putPackHeader(h[:])
	w.w.Write(h[:])
	c := newPackCompressor()
	c.blockLog = log
	var out []byte
	var ok bool
	code := packCodecBlocked
	if native {
		out, ok = c.encodeNative(data)
		code = packCodecNative
	} else {
		out, ok = c.encodeBlocked(data)
	}
	if !ok {
		t.Fatalf("fixture declined native=%t blocks=%d log=%d", native, blocks, log)
	}
	table, err := parsePackBlocksCodec(code, out, len(out), uint32(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	raw, tiny := 0, 0
	for _, v := range table.lens {
		if v&packBlockRaw != 0 {
			raw++
		} else {
			tiny++
		}
	}
	if tiny == 0 || mixed && raw == 0 {
		t.Fatalf("invalid mix: %d raw, %d compressed", raw, tiny)
	}
	key := sha256.Sum256(data)
	w.addEncoded(key, len(data), out, code)
	path, rows, err := w.Finish()
	if err != nil || len(rows) != 1 {
		t.Fatal(len(rows), err)
	}
	ff, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer ff.Close()
	info, e := ff.Stat()
	if e != nil {
		t.Fatal(e)
	}
	index, _, e := readPackLayout(ff, info.Size())
	if e != nil || len(index) != 1 {
		t.Fatal(len(index), e)
	}
	r := index[0]
	loc := packLoc{off: r.off, stored: r.stored, logical: r.logical, codec: r.codec}
	return &fixture124{data, key, table, packState{packs: []packInfo{{path: path}}}, loc, path}
}

func (f *fixture124) expect(t testing.TB, w *packWindows, o, n int64) []byte {
	t.Helper()
	data, at, e := f.st.readPackedSpan(f.sum, f.loc, o, n, nil, w)
	end := min(o+n, int64(len(f.src)))
	if e != nil || at < 0 || at > o || at+int64(len(data)) < end || at+int64(len(data)) > int64(len(f.src)) || !bytes.Equal(data, f.src[at:at+int64(len(data))]) {
		t.Fatalf("offset=%d length=%d: read at %d length %d: %v", o, n, at, len(data), e)
	}
	return data
}

func TestMA124SpanOwnership(t *testing.T) {
	for _, native := range []bool{false, true} {
		for _, shape := range []struct {
			log uint8
			n   int
		}{{15, 5}, {12, 33}} {
			t.Run(fmt.Sprintf("%t-%d", native, shape.n), func(t *testing.T) {
				f := packed124(t, native, shape.log, shape.n, true)
				w := new(packWindows)
				o := int64(1<<shape.log) - 117
				for _, r := range [][2]int64{{0, 1}, {o, 8192}, {int64(len(f.src)) - 221, 1210}, {0, int64(len(f.src))}, {o * 2, 177}} {
					f.expect(t, nil, r[0], r[1])
					b := f.expect(t, w, r[0], r[1])
					before := append([]byte(nil), b...)
					for j := range b {
						b[j] ^= 255
					}
					repeat := f.expect(t, w, r[0], r[1])
					if !bytes.Equal(repeat, before) {
						t.Fatal("window or returned results alias")
					}
				}
				k := f.expect(t, w, 0, 101)
				before := append([]byte(nil), k...)
				w.mu.Lock()
				w.wins = nil
				w.resident = 0
				w.mu.Unlock()
				f.expect(t, w, o, 8192)
				if !bytes.Equal(k, before) {
					t.Fatal("eviction changed finished output")
				}
				fmt.Printf("MA124IO\t%t\t%d\t%d\t%d\n", native, shape.n, w.Reads, w.Bytes)
			})
		}
	}
}

func TestMA124ParallelSpan(t *testing.T) {
	for _, native := range []bool{false, true} {
		f := packed124(t, native, 15, 5, true)
		w := new(packWindows)
		var wg sync.WaitGroup
		for j := range 24 {
			wg.Go(func() {
				o := int64(j * 4127)
				got, at, e := f.st.readPackedSpan(f.sum, f.loc, o, 8192, nil, w)
				if e != nil || at < 0 || at > o || at+int64(len(got)) < o+8192 || at+int64(len(got)) > int64(len(f.src)) || !bytes.Equal(got, f.src[at:at+int64(len(got))]) {
					t.Errorf("parallel native=%t at=%d len=%d: %v", native, at, len(got), e)
				}
			})
		}
		wg.Wait()
	}
}

func BenchmarkMA124(b *testing.B) {
	for _, native := range []bool{false, true} {
		for _, shape := range []struct {
			log uint8
			n   int
		}{{15, 5}, {12, 33}} {
			f := packed124(b, native, shape.log, shape.n, true)
			label := fmt.Sprintf("DEFLATE/%d", shape.n)
			if native {
				label = fmt.Sprintf("LZRC/%d", shape.n)
			}
			for _, width := range []int{4096, 65536} {
				for _, state := range []string{"warm", "cold", "no-window"} {
					b.Run(fmt.Sprintf("%s/%d/%s", label, width, state), func(b *testing.B) {
						b.ReportAllocs()
						offset := int64(323)
						n := min(int64(width), int64(len(f.src))-offset)
						var w *packWindows
						if state == "warm" {
							w = new(packWindows)
							f.expect(b, w, offset, n)
						}
						b.SetBytes(n)
						b.ResetTimer()
						for range b.N {
							if state == "cold" {
								w = new(packWindows)
							}
							res, at, err := f.st.readPackedSpan(f.sum, f.loc, offset, n, nil, w)
							if err != nil || at > offset || len(res) == 0 || res[offset-at] != f.src[offset] {
								b.Fatal(at, err)
							}
						}
					})
				}
			}
		}
	}
}
