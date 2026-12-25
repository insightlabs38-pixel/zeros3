package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogMT350(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_MT350_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "source.json"))
	if e != nil {
		t.Fatal(e)
	}
	var sp SourceSpec
	if e = json.Unmarshal(raw, &sp); e != nil {
		t.Fatal(e)
	}
	want, e := os.ReadFile(filepath.Join(root, "data.bin"))
	if e != nil {
		t.Fatal(e)
	}
	rng := rand.New(rand.NewPCG(350, 17))
	off := make([]int64, 128)
	for i := range off {
		off[i] = rng.Int64N(int64(len(want) - (64 << 10)))
	}
	orig := srcMTEvery
	defer func() { srcMTEvery = orig }()
	for _, spacing := range []int64{32, 64, 210, 840, 2100} {
		t.Run(fmt.Sprint(spacing), func(t *testing.T) {
			srcMTEvery = spacing
			r, e := sp.recipe()
			if e != nil {
				t.Fatal(e)
			}
			var parts [][]byte
			at := time.Now()
			if e = r.checkpoints(func() error { return nil }, func(b []byte) error { parts = append(parts, bytes.Clone(b)); return nil }); e != nil {
				t.Fatal(e)
			}
			buildWall := time.Since(at)
			if len(parts) != r.parts {
				t.Fatal("exact native part count", len(parts), r.parts)
			}
			states := func(first int, k int64, st *[srcMTWords]uint32) error {
				return srcLoadState(parts[first+int(k/srcMTPerPart)], k%srcMTPerPart, st)
			}
			full := make([]byte, len(want))
			if e = r.read(full, 0, states); e != nil || !bytes.Equal(full, want) {
				t.Fatal("actual CPython oracle full exact", e)
			}
			var batch []compactCandidate
			data := map[[32]byte][]byte{}
			var rawBytes int
			for i, p := range parts {
				if int64(len(p)) != r.partSize(i) {
					t.Fatal("native checkpoint length")
				}
				rawBytes += len(p)
				k := sha256.Sum256(p)
				if data[k] == nil {
					data[k] = p
					batch = append(batch, compactCandidate{sum: k, size: int64(len(p))})
				}
			}
			var packed int64
			if len(batch) > 0 {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				read := func(k [32]byte) ([]byte, error) {
					p, ok := data[k]
					if !ok {
						return nil, fmt.Errorf("unknown checkpoint")
					}
					return p, nil
				}
				p, _, e := s.stagePack(tierHot, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
				if e != nil {
					t.Fatal(e)
				}
				seen := map[[32]byte]bool{}
				info, _, e := verifyPackFileWhile(p, func(x packEntry, l, stored []byte) bool {
					if isPackDict(x.codec) {
						return true
					}
					v, ok := data[x.sha]
					if ok && bytes.Equal(v, l) {
						seen[x.sha] = true
						return true
					}
					return false
				})
				if e != nil || len(seen) != len(batch) {
					t.Fatal("exact native checkpoint pack", e)
				}
				packed = info.size
				s.Close()
			}
			for _, n := range []int64{4 << 10, 64 << 10} {
				var wall time.Duration
				b := make([]byte, n)
				for _, o := range off {
					at := time.Now()
					e = r.read(b, o, states)
					wall += time.Since(at)
					if e != nil || !bytes.Equal(b, want[o:o+n]) {
						t.Fatal("actual independent producer range", o, e)
					}
				}
				t.Logf("spacing_twists=%d output_interval_bytes=%d native_recipe_bytes=%d checkpoint_parts=%d raw_checkpoint_bytes=%d actual_native_checkpoint_pack_bytes=%d checkpoint_build_wall=%s range_bytes=%d reads=%d read_wall=%s full_sha=%x", spacing, spacing*int64(srcMTWords)*4, len(r.marshal()), len(parts), rawBytes, packed, buildWall, n, len(off), wall, sha256.Sum256(full))
			}
		})
	}
}
