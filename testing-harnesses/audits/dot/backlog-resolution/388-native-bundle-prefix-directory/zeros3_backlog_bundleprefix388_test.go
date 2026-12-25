package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

func bp388Linear(v *bundleView, sum *[32]byte) (*bundleFile, *bundleRec) {
	for _, b := range v.files {
		if r, ok := b.find(sum); ok {
			return b, r
		}
	}
	return nil, nil
}
func TestBacklogBundlePrefix388(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	geom := VolumeGeometry{Block: 4096, Fanout: 64}
	r, e := s.VolumeCreate(256<<10, geom)
	if e != nil {
		t.Fatal(e)
	}
	id := r.Volume
	w, e := s.VolumeOpenWriter(id, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	dir := t.TempDir()
	body := make([]byte, 256<<10)
	copy(body, raw[1<<20:])
	var paths []string
	var wants [][32]byte
	rng := rand.New(rand.NewPCG(388, 100))
	for i := 0; i < 129; i++ {
		if i == 0 {
			if _, e = w.WriteAt(body, 0); e != nil {
				t.Fatal(e)
			}
		} else {
			// A real sparse-edit history: 3 changed blocks per generation.
			for j := 0; j < 3; j++ {
				off := rng.IntN(64) * 4096
				p := bytes.Clone(raw[(1<<20)+(i*3+j)*4096 : (1<<20)+(i*3+j+1)*4096])
				binary.LittleEndian.PutUint64(p[:8], uint64(i*3+j))
				copy(body[off:], p)
				if _, e = w.WriteAt(p, int64(off)); e != nil {
					t.Fatal(e)
				}
			}
		}
		prev := r.Gen
		r, e = w.Commit()
		if e != nil {
			t.Fatal(e)
		}
		if i == 0 {
			prev = 0
		}
		path := filepath.Join(dir, fmt.Sprintf("%04d.bundle", i))
		out, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		_, e = s.VolumeBundleExport(id, r.Gen, prev, out)
		ce := out.Close()
		if e != nil || ce != nil {
			t.Fatal(e, ce)
		}
		paths = append(paths, path)
		wants = append(wants, sha256.Sum256(body))
	}
	// Keep input order, add duplicate physical file to check first-file precedence.
	inputs := append(slices.Clone(paths), paths[0])
	v, e := openBundles(inputs, true)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(v)
	if v.bundles.chunkRoute == nil {
		t.Fatal("missing sparse route")
	}
	for _, i := range []int{0, 31, 63, 128} {
		rr, e := v.VolumeOpenReader(id, uint64(i+2))
		if e != nil {
			t.Fatal(i, e)
		}
		p := make([]byte, len(body))
		n, e := rr.ReadAt(p, 0)
		rr.Close()
		if e != nil || n != len(p) || sha256.Sum256(p) != wants[i] {
			t.Fatal("native read", i, n, e)
		}
	}
	// Actual native read workload, not only source-directory lookups.
	rd, e := v.VolumeOpenReader(id, 130)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	route := v.bundles.chunkRoute
	qs := make([]int64, 1024)
	for i := range qs {
		qs[i] = int64(rng.IntN(64) * 4096)
	}
	var native [2][]time.Duration
	for rep := 0; rep < 5; rep++ {
		for j := 0; j < 2; j++ {
			mode := (j + rep) % 2
			if mode == 0 {
				v.bundles.chunkRoute = nil
			} else {
				v.bundles.chunkRoute = route
			}
			p := make([]byte, 4096)
			at := time.Now()
			for _, off := range qs {
				n, e := rd.ReadAt(p, off)
				if e != nil || n != len(p) || !bytes.Equal(p, body[off:off+4096]) {
					t.Fatal("actual range", off, n, e)
				}
			}
			native[mode] = append(native[mode], time.Since(at))
		}
	}
	v.bundles.chunkRoute = route
	for i := range native {
		slices.Sort(native[i])
	}
	t.Logf("native_actual_4KiB_ranges=%d linear_median=%v route_median=%v", len(qs), native[0][2], native[1][2])
	for _, n := range []int{8, 16, 32, 65, 130} {
		shadow := newBundleView()
		shadow.files = v.bundles.files[:n]
		at := time.Now()
		shadow.buildChunkRoute()
		build := time.Since(at)
		var pool [][32]byte
		for _, f := range shadow.files {
			pool = append(pool, f.sums...)
		}
		if len(pool) == 0 {
			t.Fatal("empty")
		}
		var queries [][32]byte
		for i := 0; i < 30000; i++ {
			if i%4 == 0 {
				var b [8]byte
				binary.LittleEndian.PutUint64(b[:], uint64(i+1000000))
				queries = append(queries, sha256.Sum256(b[:]))
			} else {
				queries = append(queries, pool[rng.IntN(len(pool))])
			}
		}
		for _, sum := range queries {
			a, b := bp388Linear(shadow, &sum)
			c, d := shadow.chunkFile(&sum)
			if a != c || b != d {
				t.Fatal("exact first record", sum)
			}
		}
		var durations [2][]time.Duration
		var sink uint64
		for rep := 0; rep < 5; rep++ {
			for j := 0; j < 2; j++ {
				mode := (j + rep) % 2
				at := time.Now()
				for k := 0; k < 4; k++ {
					for _, sum := range queries {
						var rec *bundleRec
						if mode == 0 {
							_, rec = bp388Linear(shadow, &sum)
						} else {
							_, rec = shadow.chunkFile(&sum)
						}
						if rec != nil {
							sink += uint64(rec.logical)
						}
					}
				}
				durations[mode] = append(durations[mode], time.Since(at))
			}
		}
		if sink == 0 {
			t.Fatal("sink")
		}
		var routeBytes, routeCandidates int
		if r := shadow.chunkRoute; r != nil {
			routeBytes = len(r.offsets)*4 + len(r.files)*2
			for _, q := range queries {
				p := bundlePrefix(&q, r.bits)
				routeCandidates += int(r.offsets[p+1] - r.offsets[p])
			}
		}
		for i := range durations {
			slices.Sort(durations[i])
		}
		t.Logf("actual_bundle_files=%d actual_records=%d queries=%d route_bytes=%d route_candidates_mean=%.2f build=%v linear_median=%v route_median=%v sink=%d", n, len(pool), len(queries)*4, routeBytes, float64(routeCandidates)/float64(len(queries)), build, durations[0][2], durations[1][2], sink)
	}
	// Independent holdout: real complete bundle exports, much higher record
	// count than sparse deltas, exercise the 12-bit directory and precedence.
	fulls := make([]string, 0, 65)
	for i := 0; i < 65; i++ {
		name := filepath.Join(dir, fmt.Sprintf("full-%04d.bundle", i))
		out, e := os.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		_, e = s.VolumeBundleExport(id, uint64(i+2), 0, out)
		ce := out.Close()
		if e != nil || ce != nil {
			t.Fatal(e, ce)
		}
		fulls = append(fulls, name)
	}
	full, e := openBundles(fulls, true)
	if e != nil {
		t.Fatal(e)
	}
	var fullRecords int
	for _, f := range full.bundles.files {
		fullRecords += len(f.sums)
	}
	// Full typed bundles can coalesce contiguous blocks. Repeat the actual
	// file set only if needed to cross the large-directory boundary.
	if fullRecords < 4096 {
		if fullRecords == 0 {
			t.Fatal("empty full bundle holdout")
		}
		copies := (4096 + fullRecords - 1) / fullRecords
		if e = closeBundles(full); e != nil {
			t.Fatal(e)
		}
		input := make([]string, 0, len(fulls)*copies)
		for range copies {
			input = append(input, fulls...)
		}
		full, e = openBundles(input, true)
		if e != nil {
			t.Fatal(e)
		}
	}
	defer closeBundles(full)
	routeFull := full.bundles.chunkRoute
	if routeFull == nil || routeFull.bits != 12 {
		t.Fatal("large full-bundle directory", routeFull)
	}
	var total int
	for _, f := range full.bundles.files {
		for _, sum := range f.sums {
			a, b := bp388Linear(full.bundles, &sum)
			c, d := full.bundles.chunkFile(&sum)
			if a != c || b != d {
				t.Fatal("holdout first record", sum)
			}
			total++
		}
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rd, e := full.VolumeOpenReader(id, uint64(i*8+2))
			if e != nil {
				t.Error(e)
				return
			}
			defer rd.Close()
			p := make([]byte, 256<<10)
			n, e := rd.ReadAt(p, 0)
			if e != nil || n != len(p) || sha256.Sum256(p) != wants[i*8] {
				t.Error("concurrent full generation", i, n, e)
			}
		}()
	}
	wg.Wait()
	t.Logf("actual_full_holdout_distinct_files=%d actual_slots=%d records=%d route_bits=%d route_bytes=%d exact_concurrent_generations=8", len(fulls), len(full.bundles.files), total, routeFull.bits, len(routeFull.offsets)*4+len(routeFull.files)*2)
	// Dense routing control: all prefix buckets present in every file. This
	// is a directory-only control, not represented as a full native workload.
	dense := newBundleView()
	for range 16 {
		b := &bundleFile{}
		for i := range 4096 {
			var d [32]byte
			binary.BigEndian.PutUint16(d[:2], uint16(i<<4))
			b.sums = append(b.sums, d)
		}
		dense.files = append(dense.files, b)
	}
	dense.buildChunkRoute()
	if dense.chunkRoute != nil {
		t.Fatal("dense route should not allocate permanent directory")
	}

}
