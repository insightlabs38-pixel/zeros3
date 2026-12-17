package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// DF92+DF93 integration: the DF93 fixture (shared, disjoint, history, snapshots, multipart, repeated runs) plus
// loose objects, authority bodies and a duplicate copy. At every capture: DF92's inventory candidates equal the
// walk's (df92Audit), DF93's reachability rows equal its oracle, and stats' loose and manifest file figures equal an
// independent enumeration; after an explicit pass the inventory equals that enumeration exactly. Then reopen and
// deep verify. Runs in both authority lanes.

// df9293Files enumerates digest-named loose chunk files and <uuid>.json manifest files with their sizes.
func df9293Files(t *testing.T, s *Store) (chunks map[string]int64, mans map[string]int64) {
	t.Helper()
	chunks, mans = map[string]int64{}, map[string]int64{}
	walk := func(dir string, keep func(name string) bool, out map[string]int64) {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if os.IsNotExist(err) {
					return nil
				}
				return err
			}
			if d.IsDir() || !keep(d.Name()) {
				return nil
			}
			fi, err := d.Info()
			if err != nil {
				return err
			}
			out[path] = fi.Size()
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
	walk(filepath.Join(s.root, "chunks"), func(n string) bool { _, ok := hexDigest(n); return ok }, chunks)
	walk(filepath.Join(s.root, "manifests"), func(n string) bool { return strings.HasSuffix(n, ".json") }, mans)
	return chunks, mans
}

func df9293Capture(t *testing.T, s *Store, label string, keys []string, cfg func(bucket, key string) syncClientConfig, exact bool) {
	t.Helper()
	df93CheckAll(t, s, cfg, keys)
	chunks, mans := df9293Files(t, s)
	var cb, mb int64
	for _, n := range chunks {
		cb += n
	}
	for _, n := range mans {
		mb += n
	}
	for _, sel := range []statsScope{{}, {bucket: "b"}, {bucket: "b", prefix: "small/"}, {bucket: "c", key: "shared2"}} {
		res, err := s.computeStats(sel)
		mustOK(t, err)
		// Loose figures equal the enumeration; inline manifest records move between the two totals, whose sum is
		// the enumeration plus the pack and open-segment files.
		if res.LooseChunkCount != len(chunks) || res.LooseChunkFileBytes != cb || res.ManifestFileBytes < mb ||
			res.ChunkStoreFileBytes+res.ManifestFileBytes != cb+mb+res.PackFileBytes+res.OpenSegmentBytes {
			t.Fatalf("%s %+v: stats loose %d/%d B, manifests %d B; enumeration %d/%d B, %d B", label, sel,
				res.LooseChunkCount, res.LooseChunkFileBytes, res.ManifestFileBytes, len(chunks), cb, mb)
		}
	}
	if !exact {
		return
	}
	// Right after an explicit pass (and nothing written since), the inventory covers the enumeration exactly.
	inv := map[string]bool{}
	for i := range s.linv.files {
		for sum := range s.linv.files[i] {
			inv[s.chunkPath(sum)] = true
		}
	}
	for i := range s.linv.odd {
		for path := range s.linv.odd[i] {
			inv[path] = true
		}
	}
	for path := range s.linv.mans {
		inv[path] = true
	}
	for path := range inv { // an entry beyond the enumeration may only name a file that is gone (dropped later)
		_, c := chunks[path]
		_, m := mans[path]
		if !c && !m && fileExists(path) {
			t.Fatalf("%s: inventory names %s, which the enumeration skipped", label, path)
		}
	}
	for path := range chunks {
		if !inv[path] {
			t.Fatalf("%s: inventory lacks %s", label, path)
		}
	}
	for path := range mans {
		if !inv[path] {
			t.Fatalf("%s: inventory lacks %s", label, path)
		}
	}
}

func TestDF92DF93Combined(t *testing.T) {
	passes := df92Audit(t)
	defer func() { smallObjectSegments = true }()
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer func() { s.Close() }()
	keys := df93Populate(t, s)
	smallObjectSegments = false
	for i := range 12 {
		mustPutObject(t, s, "c", fmt.Sprintf("loose/%d", i), genRandomBytes(int64(92000+i), 3000+700*i), "", nil)
		keys = append(keys, fmt.Sprintf("c/loose/%d", i))
	}
	_, _, err = s.CopyObject(CopyObjectRequest{SrcBucket: "c", SrcKey: "loose/3", DstBucket: "b", DstKey: "dup"})
	mustOK(t, err)
	keys = append(keys, "b/dup")
	for _, k := range []string{"loose/4", "loose/5"} {
		_, body, err := s.GetObject("c", k)
		mustOK(t, err)
		_, err = g1Pin(s, body)
		mustOK(t, err)
	}
	cfg := df93Server(t, s)
	check := func(label string) {
		t.Helper()
		p := passes()
		df92Check(t, p[len(p)-1], map[string]bool{})
	}
	df92Pass1(t, s, true)
	check("first")
	df9293Capture(t, s, "first", keys, cfg, false)
	df92Pass1(t, s, false)
	check("explicit")
	df9293Capture(t, s, "explicit", keys, cfg, true)

	// Mutations: overwrites, deletes, a prune, an abandoned write; scheduled reclaim.
	for i := 6; i < 9; i++ {
		mustPutObject(t, s, "c", fmt.Sprintf("loose/%d", i), genRandomBytes(int64(92100+i), 2500), "", nil)
	}
	mustOK(t, s.DeleteObject("c", "loose/9"))
	keys = append(keys[:0:0], keys...)
	for i, k := range keys {
		if k == "c/loose/9" {
			keys = append(keys[:i], keys[i+1:]...)
			break
		}
	}
	df92Prune(t, s, "c")
	_, err = s.casWrite(genRandomBytes(92999, 1234))
	mustOK(t, err)
	for range markMemoRotation {
		df92Pass1(t, s, true)
		check("scheduled reclaim")
	}
	df9293Capture(t, s, "after scheduled reclaim", keys, cfg, false)
	if rep := df92Pass1(t, s, false); rep.InventoryUntracked != 0 {
		t.Fatalf("explicit pass after reclaim: %d untracked", rep.InventoryUntracked)
	}
	check("explicit after reclaim")
	df9293Capture(t, s, "explicit after reclaim", keys, cfg, true)

	mustOK(t, s.Close())
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.ok() {
		t.Fatalf("deep verify after reopen: %+v", v.Issues)
	}
	cfg = df93Server(t, s)
	df92Pass1(t, s, true)
	check("reopened")
	df9293Capture(t, s, "reopened", keys, cfg, false)
}
