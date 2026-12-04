package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"math/rand/v2"
	"testing"
)

func lr23Number(h hash.Hash, v int64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(v))
	h.Write(b[:])
}

// Record every candidate in returned order, plus the cache-visible budget and
// input insertion cursor. Both normal "all positions" modes and emulators
// exercise this schedule; emulation is not changed by the patches.
func TestLR23RankTape(t *testing.T) {
	r := rand.New(rand.NewPCG(2303, 991))
	for _, shape := range []string{"mixed", "random", "periodic"} {
		raw := make([]byte, 43000)
		for i := range raw {
			switch shape {
			case "random":
				raw[i] = byte(r.Uint64())
			case "periodic":
				raw[i] = byte(i % 7)
			default:
				if i%257 < 144 && i > 399 {
					raw[i] = raw[i-313]
				} else {
					raw[i] = byte(r.Uint64())
				}
			}
		}
		for _, profile := range repIRProfiles {
			for _, dense := range []bool{false, true} {
				if dense && (profile.MaxInsert > 0 || profile.Emu > 0) {
					continue
				}
				for _, capBudget := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/p%d/dense=%t/lowBudget=%t", shape, profile.ID, dense, capBudget), func(t *testing.T) {
						const start = 32800
						w := repIRnewWindowMode(raw, start, len(raw)-start, &profile, dense)
						defer w.release()
						if capBudget {
							w.budget = 12000
						}
						h := sha256.New()
						previous := start
						calls := 0
						for i := start; i < w.end; i++ {
							cs, l, ok := w.search(i, min(258, w.end-i))
							lr23Number(h, int64(i))
							lr23Number(h, w.work)
							lr23Number(h, int64(w.inserted))
							lr23Number(h, int64(l))
							lr23Number(h, int64(len(cs)))
							calls++
							if !ok {
								lr23Number(h, -1)
								break
							}
							for _, c := range cs {
								lr23Number(h, int64(c.dist))
								lr23Number(h, int64(c.length))
							}
							if profile.Lazy && l > 0 && i+1 < w.end {
								_, l2, ok2 := w.search(i+1, min(258, w.end-i-1))
								lr23Number(h, int64(l2))
								lr23Number(h, w.work)
								if !ok2 {
									lr23Number(h, -2)
									break
								}
							}
							if l >= 19 && i-previous > 53 {
								w.afterMatch(i, l)
								previous = i
								i += l - 1
							}
						}
						t.Logf("LR23RANK shape=%s profile=%d dense=%t limited=%t calls=%d sum=%x", shape, profile.ID, dense, capBudget, calls, h.Sum(nil))
					})
				}
			}
		}
	}
}

func TestLR23NativeProfileTape(t *testing.T) {
	for _, a := range ma33Archives(t) {
		if a.name != "lua" && a.name != "multi" && a.name != "nginx" {
			continue
		}
		for _, profile := range []uint8{0, 2, 4, 7, 11} {
			// The larger archive is the independent authentic content check
			// for this branch of the profile matrix; other profiles still
			// qualify against Lua, controlled dynamic blocks and rank oracle.
			if a.name == "nginx" && profile != 0 && profile != 7 {
				continue
			}
			t.Run(fmt.Sprintf("%s/%d", a.name, profile), func(t *testing.T) {
				start, e := gzipHeaderLen(a.gz)
				if e != nil {
					t.Fatal(e)
				}
				sink := &ma33IR{}
				in := bytes.NewReader(a.gz[start:])
				st, rest, e := repIREncodeStream(in, repIRStreamConfig{Workers: 1, Target: 16 << 10, Profile: profile}, sink)
				if e != nil {
					t.Fatal(e)
				}
				suffix, e := io.ReadAll(in)
				if e != nil || !bytes.Equal(append(rest, suffix...), a.gz[len(a.gz)-8:]) {
					t.Fatalf("trailer parity %v", e)
				}
				ix, e := st.Index()
				if e != nil {
					t.Fatal(e)
				}
				var out bytes.Buffer
				e = repIRReconstructStream(&out, st.Skeleton, func(i int) ([]byte, error) { return sink.units[i], nil }, bytes.NewReader(sink.plain), repIRStreamDecodeOptions{Workers: 1, UnitBits: ix.UnitBits})
				if e != nil || !bytes.Equal(out.Bytes(), a.gz[start:len(a.gz)-8]) {
					t.Fatalf("wire/seek unit parity %v", e)
				}
				z, e := gzip.NewReader(bytes.NewReader(a.gz))
				if e != nil {
					t.Fatal(e)
				}
				plain, e := io.ReadAll(z)
				z.Close()
				if e != nil || !bytes.Equal(plain, sink.plain) {
					t.Fatalf("plaintext parity %v", e)
				}
				p, u := sink.digests()
				t.Logf("LR23NATIVE %s profile=%d skel=%x index=%x plain=%s units=%s bytes=%d", a.name, profile,
					sha256.Sum256(st.Skeleton), sha256.Sum256(st.RangeIndexData), p, u, st.UnitBytes)
			})
		}
	}
}

func BenchmarkLR23Native(b *testing.B) {
	for _, a := range ma33Archives(b) {
		if a.name != "lua" && a.name != "nginx" && a.name != "multi" {
			continue
		}
		h, e := gzipHeaderLen(a.gz)
		if e != nil {
			b.Fatal(e)
		}
		length := int(binary.LittleEndian.Uint32(a.gz[len(a.gz)-4:]))
		for _, p := range []uint8{0, 7} {
			b.Run(fmt.Sprintf("%s/p%d", a.name, p), func(b *testing.B) {
				b.SetBytes(int64(length))
				b.ReportAllocs()
				begin := ma33CPU()
				defer ma33ReportCPU(b, begin)
				for b.Loop() {
					sink := &ma33CountSink{}
					r := bytes.NewReader(a.gz[h:])
					st, _, e := repIREncodeStream(r, repIRStreamConfig{Workers: 1, Profile: p}, sink)
					if e != nil || int(st.PlainLen) != length || sink.n != st.Units || int64(sink.units) != st.UnitBytes {
						b.Fatalf("encode drift %v", e)
					}
				}
			})
		}
	}
}
