package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func encodeWalk1189(w walk1187, delta bool) []byte {
	var b []byte
	put := func(x int64) { b = binary.AppendVarint(b, x) }
	for _, v := range []int64{int64(w.State), flag1187(w.AfterMeta), w.Pos, w.Next, int64(w.Tried), w.Col, w.Rows, w.Enc, w.Cuts, flag1187(w.Keep)} {
		put(v)
	}
	put(int64(len(w.Carry)))
	b = append(b, w.Carry...)
	put(int64(len(w.Places)))
	var a, z int64
	for _, p := range w.Places {
		if delta {
			put(p.At - a)
			put(p.Least - z)
		} else {
			put(p.At)
			put(p.Least)
		}
		a, z = p.At, p.Least
	}
	put(int64(len(w.At)))
	a = 0
	for _, x := range w.At {
		if delta {
			put(x - a)
		} else {
			put(x)
		}
		a = x
	}
	return b
}
func decodeWalk1189(b []byte, delta bool) (walk1187, error) {
	var w walk1187
	r := bytes.NewReader(b)
	var err error
	num := func() int64 {
		if err != nil {
			return 0
		}
		var n int64
		n, err = binary.ReadVarint(r)
		return n
	}
	w.State = int8(num())
	w.AfterMeta = num() != 0
	w.Pos = num()
	w.Next = num()
	w.Tried = int(num())
	w.Col = num()
	w.Rows = num()
	w.Enc = num()
	w.Cuts = num()
	w.Keep = num() != 0
	n := num()
	if n < 0 || n > int64(r.Len()) {
		return w, fmt.Errorf("owned carry count")
	}
	if n > 0 {
		w.Carry = make([]byte, n)
		if _, e := io.ReadFull(r, w.Carry); e != nil {
			return w, e
		}
	}
	n = num()
	if n < 0 || n > mpPlacesMax {
		return w, fmt.Errorf("owned places count")
	}
	var a, z int64
	for i := int64(0); i < n; i++ {
		p := cut1187{num(), num()}
		if delta {
			p.At += a
			p.Least += z
		}
		w.Places = append(w.Places, p)
		a, z = p.At, p.Least
	}
	n = num()
	if n < 0 || n > mpPlacesMax {
		return w, fmt.Errorf("owned cut count")
	}
	a = 0
	for i := int64(0); i < n; i++ {
		v := num()
		if delta {
			v += a
		}
		w.At = append(w.At, v)
		a = v
	}
	if err != nil || r.Len() != 0 {
		return w, fmt.Errorf("owned walk framing %v", err)
	}
	return w, nil
}
func TestBacklogPrefixCodec1189(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1189_ROOT")
	fixtures := []struct {
		file   string
		stride int
	}{{"pq245-study/fixtures/wide-1024-stats.parquet", 64 << 10}, {"pq245-study/fixtures/wide-1024-nostats.parquet", 64 << 10}, {"pq103-acquisition/fixtures/mixed.parquet", 16 << 10}, {"pq103-acquisition/fixtures/plain-lz4.parquet", 16 << 10}, {"pq103-acquisition/fixtures/large-brotli.parquet", 16 << 10}}
	for _, f := range fixtures {
		t.Run(filepath.Base(f.file), func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, f.file))
			if e != nil {
				t.Fatal(e)
			}
			w := &pqWalk{}
			var states []walk1187
			for at := 0; at < len(raw); {
				end := min(len(raw), at+f.stride)
				w.feed(raw[at:end])
				states = append(states, walkDTO1187(w))
				at = end
			}
			var buf bytes.Buffer
			z, _ := flate.NewWriter(&buf, flate.BestSpeed)
			allAbs, allDelta, allComp, spacedComp, lastComp, maxComp := 0, 0, 0, 0, 0, 0
			for i, s := range states {
				a, b := encodeWalk1189(s, false), encodeWalk1189(s, true)
				for j, p := range [][]byte{a, b} {
					out, e := decodeWalk1189(p, j == 1)
					if e != nil || !reflect.DeepEqual(out, s) {
						t.Fatal("exact portable walk", e)
					}
				}
				buf.Reset()
				z.Reset(&buf)
				if _, e = z.Write(b); e != nil {
					t.Fatal(e)
				}
				if e = z.Close(); e != nil {
					t.Fatal(e)
				}
				rd := flate.NewReader(bytes.NewReader(buf.Bytes()))
				c, e := io.ReadAll(rd)
				rd.Close()
				if e != nil || !bytes.Equal(c, b) {
					t.Fatal("exact compressed coordinate stream", e)
				}
				// Include a one-byte mode tag, take raw delta stream if compression expands.
				sz := min(len(b), buf.Len()) + 1
				allAbs += len(a)
				allDelta += len(b) + 1
				allComp += sz
				lastComp = sz
				maxComp = max(maxComp, sz)
				if (i+1)%4 == 0 || i+1 == len(states) {
					spacedComp += sz
				}
			}
			// Rough encoding CPU on true accumulated native geometry; no disk/host life claim.
			for rot := 0; rot < 4; rot++ {
				for j := 0; j < 3; j++ {
					arm := (rot + j) % 3
					start := time.Now()
					total := 0
					for k := 0; k < 4; k++ {
						for _, s := range states {
							b := encodeWalk1189(s, arm != 0)
							if arm == 2 {
								buf.Reset()
								z.Reset(&buf)
								z.Write(b)
								z.Close()
								total += min(len(b), buf.Len()) + 1
							} else {
								total += len(b)
							}
						}
					}
					t.Logf("walkcodec1189 file=%s sha=%x bytes=%d count=%d rot=%d arm=%d all_abs=%d all_delta=%d all_comp=%d sparse_comp=%d last_comp=%d max_comp=%d encode_ns=%d total=%d", filepath.Base(f.file), sha256.Sum256(raw), len(raw), len(states), rot, arm, allAbs, allDelta, allComp, spacedComp, lastComp, maxComp, time.Since(start).Nanoseconds(), total)
				}
			}
		})
	}
}
