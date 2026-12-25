package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type rr525History struct {
	family string
	files  []string
	gunzip bool
}

func rr525Load(t *testing.T, root string, f rr525History) ([][]byte, [][32]byte) {
	t.Helper()
	var data [][]byte
	var sums [][32]byte
	for _, n := range f.files {
		p, e := os.ReadFile(filepath.Join(root, n))
		if e != nil {
			t.Fatal(e)
		}
		if f.gunzip {
			r, e := gzip.NewReader(bytes.NewReader(p))
			if e != nil {
				t.Fatal(e)
			}
			p, e = io.ReadAll(r)
			if e != nil {
				t.Fatal(e)
			}
			if e = r.Close(); e != nil {
				t.Fatal(e)
			}
		}
		data = append(data, p)
		sums = append(sums, sha256.Sum256(p))
		t.Logf("family=%s input=%s plain=%d sha=%x", f.family, n, len(p), sums[len(sums)-1])
	}
	return data, sums
}
func TestBacklogReroot525(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	histories := []rr525History{
		{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"}, false},
		{"zstd-tar", []string{"elf116-corpus/zstd-1.5.5.tar.gz", "elf116-corpus/zstd-1.5.6.tar.gz", "elf116-corpus/zstd-1.5.7.tar.gz"}, true},
	}
	for _, fam := range histories {
		t.Run(fam.family, func(t *testing.T) {
			data, sums := rr525Load(t, root, fam)
			var segments [][]byte
			for i := 1; i < len(data); i++ {
				cpu := heat93CPU()
				idx, e := dwDcoreBuildIndex([][]byte{data[i-1]}, dwDcoreDefaultParams())
				if e != nil {
					t.Fatal(e)
				}
				ops := idx.Match(data[i])
				b := hsEncode(xdBaseRef{sums[i-1], int64(len(data[i-1]))}, xdBaseRef{sums[i], int64(len(data[i]))}, ops, func(b []byte) (byte, []byte) { return jhPack(b, false) })
				if len(b) == 0 {
					t.Logf("family=%s segment=%d outside bounds", fam.family, i)
					return
				}
				segments = append(segments, b)
				t.Logf("family=%s segment=%d bytes=%d build_cpu=%s", fam.family, i, len(b), heat93CPU()-cpu)
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			for floor := 0; floor <= 1; floor++ {
				records := map[[32]byte][]byte{}
				baseDir := canon126Chunks(t, data[floor], records)
				dirs := int64(len(canon126Directory(baseDir, sums[floor])))
				var sd [][]canon126Chunk
				for i := floor; i < len(segments); i++ {
					q := canon126Chunks(t, segments[i], records)
					sd = append(sd, q)
					dirs += int64(len(canon126Directory(q, sha256.Sum256(segments[i]))))
				}
				// Explicit per-surviving-version root length/digest and segment ordinal.
				dirs += int64((len(data) - 1) * (32 + 8 + 4))
				stored, size, _, enc, dec := canon126Pack(t, s, records, true)
				base := canon126Join(t, baseDir, stored)
				if sha256.Sum256(base) != sums[floor] {
					t.Fatal("base exact")
				}
				source := filepath.Join(t.TempDir(), "base")
				if e = os.WriteFile(source, base, 0600); e != nil {
					t.Fatal(e)
				}
				var prefixes [][]byte
				var joined []byte
				for _, d := range sd {
					joined = append(joined, canon126Join(t, d, stored)...)
					prefixes = append(prefixes, bytes.Clone(joined))
				}
				t.Logf("family=%s floor=%d retained_versions=%d pack=%d directory=%d total=%d pack_encode_cpu=%s pack_decode_cpu=%s", fam.family, floor, len(data)-1, size, dirs, size+dirs, enc, dec)
				// Compare two valid reference proof schedules. Both verify the native base
				// and every surviving version's full original digest with no proof reuse
				// across independently changing inputs. This is not an engine patch.
				for rep := 0; rep < 3; rep++ {
					for _, cache := range []bool{rep%2 == 1, rep%2 == 0} {
						file, e := os.Open(source)
						if e != nil {
							t.Fatal(e)
						}
						cpu, wall := heat93CPU(), time.Now()
						var readBytes int64
						var reads int
						var memo []byte
						for v := 1; v < len(data); v++ {
							if !cache || memo == nil {
								memo, e = io.ReadAll(io.NewSectionReader(file, 0, int64(len(base))))
								if e != nil || sha256.Sum256(memo) != sums[floor] {
									t.Fatal("full base proof", e)
								}
								readBytes += int64(len(memo))
								reads++
							}
							h := sha256.New()
							if v == floor {
								h.Write(memo)
							} else {
								hst, e := hsOpenStack(hsBytes(prefixes[v-floor-1]), int64(len(prefixes[v-floor-1])))
								if e != nil {
									t.Fatal(e)
								}
								for off := int64(0); off < int64(len(data[v])); off += 1 << 20 {
									end := min(off+1<<20, int64(len(data[v])))
									e = hst.walk(0, off, end, jhMaxSteps, func(lit []byte, off, n int64) {
										if lit != nil {
											h.Write(lit)
										} else {
											h.Write(memo[off : off+n])
										}
									})
									if e != nil {
										t.Fatal(e)
									}
								}
							}
							if !bytes.Equal(h.Sum(nil), sums[v][:]) {
								t.Fatal("surviving version full proof", v)
							}
						}
						file.Close()
						t.Logf("family=%s floor=%d rep=%d shared_verified_base=%v input_read_calls=%d input_bytes=%d all_leaf_sha=%d wall=%s cpu=%s", fam.family, floor, rep, cache, reads, readBytes, len(data)-1, time.Since(wall), heat93CPU()-cpu)
					}
				}
			}
		})
	}
}
