package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Build the same exact research components but use native compressed record
// block geometry. No changes to the stock authenticated span reader.
func ext96Pack(t *testing.T, records, known map[[32]byte][]byte, log uint8, native bool) (*Store, int64, map[byte]int) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	var ids [][32]byte
	for id := range records {
		if _, ok := known[id]; !ok {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	var stored int64
	codecs := map[byte]int{}
	for i := 0; i < len(ids); {
		j := i
		var size int
		for j < len(ids) && (j == i || size+len(records[ids[j]]) <= 8<<20) {
			size += len(records[ids[j]])
			j++
		}
		c := newBlockCompressor(true, log)
		c.static = log == 0
		c.native = native
		b, e := s.newPackBuilder(tierWarm, c, j-i)
		if e != nil {
			t.Fatal(e)
		}
		for _, id := range ids[i:j] {
			b.Add(id, records[id])
		}
		p, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPack(tierWarm, p, entries)
		if e != nil {
			t.Fatal(e)
		}
		stored += info.size
		for _, row := range entries {
			codecs[row.codec]++
		}
		i = j
	}
	return s, stored, codecs
}

type ext96Span struct {
	data []byte
	at   int64
}

func ext96Range(t *testing.T, m ext94Model, image []byte, files map[[32]byte][]byte, fileStore, imgStore *Store) {
	t.Helper()
	var payloadBytes, traceLogical, traceReads int64
	trace := &packTrace{OnRecord: func(_ *[32]byte, _ int32, _ int64, stored, logical uint32, _ byte, _, _ int64) {
		payloadBytes += int64(stored)
		traceLogical += int64(logical)
		traceReads++
	}}
	fileStore.packTrace = trace
	imgStore.packTrace = trace
	defer func() { fileStore.packTrace = nil; imgStore.packTrace = nil }()
	rng := rand.New(rand.NewPCG(0x94, uint64(len(image))))
	var fetch []int64
	var total, whole, partial int64
	at := time.Now()
	for range 192 {
		lo := int64(rng.Uint64N(uint64(len(image) - 4096)))
		hi := lo + 4096
		start, _ := slices.BinarySearchFunc(m.pieces, lo, func(p ext94Piece, x int64) int {
			if p.at+p.n <= x {
				return -1
			}
			if p.at > x {
				return 1
			}
			return 0
		})
		out := make([]byte, 0, 4096)
		charge := int64(0)
		windows := map[[32]byte][]ext96Span{}
		for _, p := range m.pieces[start:] {
			if p.at >= hi {
				break
			}
			a, b := max(p.at, lo), min(p.at+p.n, hi)
			if b <= a {
				continue
			}
			if p.zero {
				out = append(out, make([]byte, b-a)...)
				continue
			}
			from, to := p.src+a-p.at, p.src+b-p.at
			var found *ext96Span
			for _, r := range windows[p.sum] {
				if from >= r.at && to <= r.at+int64(len(r.data)) {
					v := r
					found = &v
					break
				}
			}
			if found == nil {
				store := imgStore
				source, ok := files[p.sum]
				if ok {
					store = fileStore
				} else {
					source, ok = m.records[p.sum]
				}
				if !ok || from < 0 || to > int64(len(source)) {
					t.Fatal("range source")
				}
				data, off, isWhole, e := store.casReadSpan(p.sum, int64(len(source)), from, to-from, nil)
				if e != nil || from < off || to > off+int64(len(data)) {
					t.Fatal("native verified span", e)
				}
				found = &ext96Span{data: data, at: off}
				windows[p.sum] = append(windows[p.sum], *found)
				charge += int64(len(data))
				if isWhole {
					whole++
				} else {
					partial++
				}
			}
			out = append(out, found.data[from-found.at:to-found.at]...)
		}
		if !bytes.Equal(out, image[lo:hi]) {
			t.Fatal("exact native span restore", lo)
		}
		fetch = append(fetch, charge)
		total += charge
	}
	slices.Sort(fetch)
	t.Logf("range_count=192 mean_logical_amp=%.2f p95_logical_amp=%.2f logical_returned=%d native_whole=%d native_partial=%d traced_payload=%d traced_logical=%d traced_calls=%d elapsed=%s", float64(total)/float64(192*4096), float64(fetch[(len(fetch)-1)*95/100])/4096, total, whole, partial, payloadBytes, traceLogical, traceReads, time.Since(at))
}
func TestBacklogExt96(t *testing.T) {
	root := os.Getenv("ZEROS3_EXT94_ROOT")
	for _, label := range []string{"A", "B"} {
		t.Run(label, func(t *testing.T) {
			image := ext94Read(t, filepath.Join(root, "image"+label+".ext4"))
			filePieces, fileRecords := ext94Files(t, filepath.Join(root, "tree"+label))
			extents := ext94Extents(t, filepath.Join(root, "extents"+label+".tsv"))
			m := ext94ModelFile(t, image, filePieces, extents, true)
			recipe, shared, refs := ext94Recipe(t, m, image, fileRecords)
			for _, arm := range []struct {
				name   string
				log    uint8
				native bool
			}{
				{"static-whole", 0, false}, {"blocked-4k", 12, false}, {"blocked-16k", 14, false}, {"dense-16k", 14, true},
			} {
				t.Run(arm.name, func(t *testing.T) {
					at := time.Now()
					fileStore, fp, fc := ext96Pack(t, fileRecords, nil, arm.log, arm.native)
					defer fileStore.Close()
					imgStore, ip, ic := ext96Pack(t, m.records, fileRecords, arm.log, arm.native)
					defer imgStore.Close()
					ext94VerifyRecipe(t, recipe, image, fileRecords, fileStore, imgStore)
					ext96Range(t, m, image, fileRecords, fileStore, imgStore)
					t.Logf("image=%s coder=%s file_pack=%d image_pack=%d recipe=%d total=%d shared=%d refs=%d file_codecs=%s gap_codecs=%s wall=%s", label, arm.name, fp, ip, len(recipe), fp+ip+int64(len(recipe)), shared, refs, fmt.Sprint(fc), fmt.Sprint(ic), time.Since(at))
				})
			}
		})
	}
}
