package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"sort"
	"testing"
)

type lrZBChunk struct {
	lo, hi, paid int64
	id           [32]byte
}
type lrZBPriced struct {
	chunks   map[[32]byte]int64
	pinBytes int64
}

func lrZBChop(t *testing.T, body []byte, boundary []int, known map[[32]byte]int64) ([]lrZBChunk, lrZBPriced) {
	t.Helper()
	var got []lrZBChunk
	each := map[[32]byte]int64{}
	var recipe int64
	h := sha256.New()
	for i, a := range boundary[:len(boundary)-1] {
		b := boundary[i+1]
		s := newCDCChunker(bytes.NewReader(body[a:b]))
		at := int64(a)
		for {
			raw, e := s.nextView()
			if e == io.EOF {
				break
			}
			mustOK(t, e)
			id := sha256.Sum256(raw)
			cost := known[id]
			if cost == 0 {
				cost = packPriceLen(raw) + packRecordBytes
				known[id] = cost
			}
			got = append(got, lrZBChunk{at, at + int64(len(raw)), cost, id})
			at += int64(len(raw))
			h.Write(raw)
			n := len(binary.AppendUvarint(nil, uint64(len(raw))))
			recipe += int64(32 + n)
			each[id] = cost
		}
		s.release()
		if at != int64(b) {
			t.Fatal("incomplete CDC bound")
		}
	}
	if !bytes.Equal(h.Sum(nil), nil) {
		want := sha256.Sum256(body)
		if !bytes.Equal(want[:], h.Sum(nil)) {
			t.Fatal("canonical concat differs")
		}
	}
	return got, lrZBPriced{each, recipe}
}
func lrZBP95(xs []int64) int64 {
	if len(xs) == 0 {
		return 0
	}
	sort.Slice(xs, func(i, j int) bool { return xs[i] < xs[j] })
	return xs[(len(xs)*95-1)/100]
}
func TestLRZipBoundary(t *testing.T) {
	params := []struct {
		family, prefix string
		names          []string
	}{
		{"curl", "lib/", []string{"curl-8_10_1", "curl-8_15_0", "curl-8_17_0"}},
		{"nginx", "src/", []string{"release-1.26.3", "release-1.28.0", "release-1.29.4"}},
		{"jq", "src/", []string{"jq-1.6", "jq-1.7", "jq-1.8.1"}},
	}
	for _, x := range params {
		t.Run(x.family, func(t *testing.T) {
			known := map[[32]byte]int64{}
			histories := [3][]lrZBPriced{}
			for _, release := range x.names {
				entries := lrZipEntries(t, release, x.prefix)
				raw := lrZipArchive(t, entries)
				l := newAuthLab(t)
				l.put("source.zip", raw)
				root, can, e := l.s.repConstructCanon(l.man("source.zip"), nil, 0, nil, false)
				mustOK(t, e)
				body, e := io.ReadAll(io.NewSectionReader(can.File, 0, can.Size))
				mustOK(t, e)
				source := l.s.newRepSource(root.Descs, nil)
				env := &repEnv{Src: source, Limits: repProdLimits, Body: func(id [32]byte, n int64) (io.ReaderAt, error) {
					if id != can.SHA || n != can.Size {
						return nil, errRepMissing
					}
					return can.File, nil
				}}
				var exact bytes.Buffer
				n, sum, e := env.reconstruct(root.Rep, &exact)
				mustOK(t, e)
				if n != int64(len(raw)) || sum != sha256.Sum256(raw) || !bytes.Equal(exact.Bytes(), raw) {
					t.Fatal("native archive differs")
				}
				source.close()
				can.close()
				type req struct {
					lane int
					off  int64
				}
				var queries []req
				var starts [3][]int
				for a := range starts {
					starts[a] = []int{0}
				}
				off := 0
				for _, w := range entries {
					if off != 0 && len(w.body) >= 32<<10 {
						starts[1] = append(starts[1], off)
					}
					if off != 0 && len(w.body) >= 128<<10 {
						starts[2] = append(starts[2], off)
					}
					if len(w.body) >= 4096 {
						queries = append(queries, req{0, int64(off)})
						if off >= 2048 {
							queries = append(queries, req{2, int64(off - 2048)})
						}
						queries = append(queries, req{1, int64(off + (len(w.body)-4096)/2)})
					}
					off += len(w.body)
				}
				if off != len(body) {
					t.Fatal("entry roster differs")
				}
				for i := range 128 {
					queries = append(queries, req{3, int64((len(body) - 4096) * i / 127)})
				}
				for arm := range starts {
					starts[arm] = append(starts[arm], len(body))
					chunks, prices := lrZBChop(t, body, starts[arm], known)
					histories[arm] = append(histories[arm], prices)
					var packs, counts [4][]int64
					for _, q := range queries {
						i := sort.Search(len(chunks), func(i int) bool { return chunks[i].hi > q.off })
						j := sort.Search(len(chunks), func(i int) bool { return chunks[i].lo >= q.off+4096 })
						if j <= i {
							t.Fatal("empty modeled range")
						}
						var paid int64
						for _, r := range chunks[i:j] {
							paid += r.paid
						}
						packs[q.lane] = append(packs[q.lane], paid)
						counts[q.lane] = append(counts[q.lane], int64(j-i))
					}
					for lane := range packs {
						var aggregate int64
						for _, p := range packs[lane] {
							aggregate += p
						}
						t.Logf("LRZB family=%s release=%s arm=%d positions=%d lane=%d requests=%d records=%d cost=%d p95=%d chunkp95=%d digest=%x", x.family, release, arm, len(starts[arm])-2, lane, len(packs[lane]), len(chunks), aggregate, lrZBP95(packs[lane]), lrZBP95(counts[lane]), sum)
					}
				}
			}
			for arm, hs := range histories {
				for _, k := range []int{1, 3} {
					m := map[[32]byte]int64{}
					var refs, total int64
					for _, h := range hs[len(hs)-k:] {
						refs += h.pinBytes
						for id, n := range h.chunks {
							m[id] = n
						}
					}
					for _, n := range m {
						total += n
					}
					t.Logf("LRZB family=%s retain=%d arm=%d chunks=%d recordsPaid=%d pinReferences=%d total=%d", x.family, k, arm, len(m), total, refs, total+refs)
				}
			}
		})
	}
}
