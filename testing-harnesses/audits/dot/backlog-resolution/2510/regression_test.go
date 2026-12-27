package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

type b2Row2510 struct {
	lo, hi int64
	sha    [32]byte
}

func b2Rows2510(t *testing.T, s *Store, m *servedManifest) []b2Row2510 {
	t.Helper()
	var r []b2Row2510
	for at := int64(0); at < m.man.TotalLength; {
		to := min(m.man.TotalLength, at+listWindow)
		v, e := s.listView(m, at, to)
		if e != nil {
			t.Fatal(e)
		}
		for i := v.locate(at); i < v.chunkCount() && at < to; i++ {
			lo, n := v.start(i), v.length(i)
			if lo != at || n <= 0 {
				t.Fatal("native manifest geometry", at, lo, n)
			}
			r = append(r, b2Row2510{lo, lo + n, v.sum(i)})
			at = lo + n
		}
		if at < to {
			t.Fatal("manifest coverage")
		}
	}
	return r
}
func b2Disk2510(t *testing.T, root string) (files, physical, logical int64) {
	t.Helper()
	e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			v, e := d.Info()
			if e != nil {
				return e
			}
			files++
			logical += v.Size()
			physical += v.Sys().(*syscall.Stat_t).Blocks * 512
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return
}
func TestBacklogNativeVLBlock2510(t *testing.T) {
	type query struct {
		Row, Chunk, Block, Plain int
		Header, Payload, Full    [2]int64
		SHA                      string
	}
	type frame struct {
		Name, Path, SHA    string
		Components, Blocks []int
		Meta               [][2]int64
		Queries            []query
	}
	var fixtures []frame
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2510/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &fixtures))
	for f := 0; f < len(fixtures); f += 2 {
		a, z := fixtures[f], fixtures[f+1]
		t.Run(a.Name, func(t *testing.T) {
			for _, floor := range []int{-2, -1, 0, 4096, 16384} {
				t.Run(fmt.Sprint("floor-", floor), func(t *testing.T) {
					root := t.TempDir()
					s, e := OpenStore(root)
					must(e)
					must(s.CreateBucket("actual"))
					old := map[[32]byte]bool{}
					var bytesOld int64
					for k, r := range []frame{a, z} {
						raw, e := os.ReadFile(r.Path)
						must(e)
						sum := sha256.Sum256(raw)
						if fmt.Sprintf("%x", sum) != r.SHA {
							t.Fatal("producer identity")
						}
						key := fmt.Sprintf("frame-%d", k)
						if floor == -2 {
							_, e = s.PutObject("actual", key, raw, "", nil)
							must(e)
						} else {
							n := int64(len(raw))
							req := ComposeRequest{Version: 2, Bucket: "actual", Key: key, CutAtRanges: true, Size: &n, SHA256: hex.EncodeToString(sum[:])}
							cuts := r.Blocks
							if floor == -1 {
								cuts = r.Components
							}
							last := 0
							for i, end := range cuts {
								if i < len(cuts)-1 && end-last < floor {
									continue
								}
								if end <= last || end > len(raw) {
									t.Fatal("cut coverage")
								}
								req.Ranges = append(req.Ranges, ComposeRange{Data: raw[last:end]})
								last = end
							}
							if last != len(raw) {
								t.Fatal("tail")
							}
							_, e = s.Compose(context.Background(), req)
							must(e)
						}
						must(s.Close())
						files, physical, logical := b2Disk2510(t, root)
						s, e = OpenStoreShared(root)
						must(e)
						_, m, e := s.headServed("actual", key)
						must(e)
						refs := b2Rows2510(t, s, m)
						var unmatched int64
						for _, x := range refs {
							if k == 0 {
								old[x.sha] = true
							} else if !old[x.sha] {
								unmatched += x.hi - x.lo
							}
						}
						if k == 0 {
							bytesOld = physical
						}
						var request, overlap, uniqueTotal, full int64
						for _, q := range r.Queries {
							seen := map[int]bool{}
							read := func(v [2]int64) []byte {
								t.Helper()
								if v[0] < 0 || v[1] <= v[0] || v[1] > int64(len(raw)) {
									t.Fatal("range")
								}
								got, e := s.readServedRange(m, v[0], v[1])
								must(e)
								if !bytes.Equal(got, raw[v[0]:v[1]]) {
									t.Fatal("exact range", q.Row)
								}
								request += v[1] - v[0]
								for j, x := range refs {
									if x.lo < v[1] && x.hi > v[0] {
										overlap += x.hi - x.lo
										if !seen[j] {
											uniqueTotal += x.hi - x.lo
											seen[j] = true
										}
									}
								}
								return got
							}
							for _, v := range r.Meta {
								read(v)
							}
							h := read(q.Header)
							p := read(q.Payload)
							full += q.Full[1] - q.Full[0]
							nb := int(binary.LittleEndian.Uint32(h[8:12]))
							if h[0] != 6 || h[30]&1 == 0 || len(h) != 32+nb*4 || q.Block >= nb || q.Block < 0 {
								t.Fatal("actual VL header", q.Row)
							}
							st := int64(binary.LittleEndian.Uint32(h[32+q.Block*4:]))
							if q.Header[0]+st != q.Payload[0] {
								t.Fatal("actual VL block identity", q.Row)
							}
							end := int64(binary.LittleEndian.Uint32(h[12:16]))
							for i := 0; i < nb; i++ {
								off := int64(binary.LittleEndian.Uint32(h[32+i*4:]))
								if off > st && off < end {
									end = off
								}
							}
							if q.Header[0]+end != q.Payload[1] || len(p) < 4 || int(binary.LittleEndian.Uint32(p[:4])) != q.Plain {
								t.Fatal("actual variable length", q.Row)
							}
							plain := p[4:]
							if len(plain) >= 4 && bytes.Equal(plain[:4], []byte{0x28, 0xb5, 0x2f, 0xfd}) {
								plain, e = arrayUnzstd(plain, int64(q.Plain))
								must(e)
							}
							if len(plain) != q.Plain || fmt.Sprintf("%x", sha256.Sum256(plain)) != q.SHA {
								t.Fatal("decoded independent block", q.Row)
							}
						}
						v, e := s.Verify(true)
						must(e)
						if !v.OK() {
							t.Fatal(v.Issues)
						}
						t.Logf("layout=%s floor=%d rows=%d paged=%v files=%d allocated=%d growth=%d fileBytes=%d unmatched=%d points=%d fullChunks=%d selectedWithMetadata=%d overlapAll=%d uniqueOrdinal=%d", r.Name, floor, len(refs), m.list != nil, files, physical, physical-bytesOld, logical, unmatched, len(r.Queries), full, request, overlap, uniqueTotal)
						must(s.Close())
						if k == 0 {
							s, e = OpenStore(root)
							must(e)
						}
					}
				})
			}
		})
	}
}
