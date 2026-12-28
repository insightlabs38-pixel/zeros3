package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type selectedRange2820 struct {
	label  string
	off, n int64
	key    string
}

func TestBacklogSparseVirtualSource2820(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2806/fixtures"
	raw, e := os.ReadFile(filepath.Join(dir, "catalog.json"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "40a3fab20640d08c795a459d3d6025be7aa3b0a779c01b9f00feb14690a3295d" {
		t.Fatal("actual catalog")
	}
	refs, e := datasetCatalog(raw)
	must(e)
	hashes := []string{"678cd145fa3f38d7a72b3d9ff116bcc7cb617ea167329681420a3e94c10e6e2f", "7af05616cf462a3daa2ff43232ee8cc14ac80b4560ed35c04853cea4aa532fdb", "715d74634c72f1cf7d344bbc6ef16f546afe24fb661a635ab4fff649e7da6c93", "5ee4bb8ad13998a9d66b9e3500229c7978a09a52a3dc0c2f7974868515f035a5"}
	data := map[string][]byte{}
	for i, h := range hashes {
		label := fmt.Sprintf("aligned-%d.h5", i)
		b, e := os.ReadFile(filepath.Join(dir, label))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != h {
			t.Fatal("source hash")
		}
		data[label] = b
	}
	rng := rand.New(rand.NewPCG(2820, 11))
	var random, band, all []selectedRange2820
	for _, r := range refs {
		if r.url == "" {
			continue
		}
		x := selectedRange2820{r.url, r.off, r.n, r.key}
		all = append(all, x)
		if rng.IntN(100) == 0 {
			random = append(random, x)
		}
		k, _, _ := strings.Cut(r.key, ".")
		i, e := strconv.Atoi(k)
		must(e)
		if 120 <= i && i < 156 {
			band = append(band, x)
		}
	}
	for _, sel := range []struct {
		name string
		r    []selectedRange2820
	}{{"random1pct", random}, {"band10pct", band}, {"full", all}} {
		group := map[string][]selectedRange2820{}
		var selected int64
		catalog := map[string]any{}
		for _, r := range sel.r {
			group[r.label] = append(group[r.label], r)
			selected += r.n
			catalog[r.key] = []any{r.label, r.off, r.n}
		}
		catalog[".zarray"] = string(refs[0].data)
		cb, e := json.Marshal(catalog)
		must(e)
		labels := make([]string, 0, len(group))
		for k := range group {
			labels = append(labels, k)
		}
		slices.Sort(labels)
		for _, sparse := range []bool{false, true} {
			root := t.TempDir()
			s, e := openStoreWith(root, true, nsCheckpointDefault(), true)
			must(e)
			must(s.CreateBucket("fixture"))
			must(s.KeepVersions("fixture"))
			sources := map[string]ComposeSource{}
			for _, k := range labels {
				ent, e := s.PutObject("fixture", k, data[k], "", nil)
				must(e)
				sources[k] = ComposeSource{Bucket: "fixture", Key: k, Version: ent.manifestUUID, ETag: ent.etag}
			}
			var ops []FileTreeOp
			expected := map[string][]byte{}
			var union int
			var unionBytes int64
			for _, label := range labels {
				src := sources[label]
				b := data[label]
				want := b
				var ranges []RootRange
				if !sparse {
					ranges = []RootRange{{From: &src}}
				} else {
					rows := slices.Clone(group[label])
					slices.SortFunc(rows, func(a, b selectedRange2820) int {
						if a.off < b.off {
							return -1
						}
						if a.off > b.off {
							return 1
						}
						return 0
					})
					want = make([]byte, len(b))
					var pos int64
					for i := 0; i < len(rows); {
						begin, end := rows[i].off, rows[i].off+rows[i].n
						j := i + 1
						for j < len(rows) && rows[j].off <= end {
							end = max(end, rows[j].off+rows[j].n)
							j++
						}
						if begin > pos {
							ranges = append(ranges, RootRange{Zeros: begin - pos})
						}
						n := end - begin
						ranges = append(ranges, RootRange{From: &src, Offset: begin, Length: &n})
						copy(want[begin:end], b[begin:end])
						pos = end
						union++
						unionBytes += n
						i = j
					}
					if pos < int64(len(b)) {
						ranges = append(ranges, RootRange{Zeros: int64(len(b)) - pos})
					}
				}
				path := "/" + label
				expected[path] = want
				ops = append(ops, FileTreeOp{Op: "compose", Path: path, Ranges: ranges, SHA256: fmt.Sprintf("%x", sha256.Sum256(want))})
			}
			ops = append(ops, FileTreeOp{Op: "put", Path: "/catalog.json", Data: cb})
			disk := func() int64 {
				var n int64
				must(filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if !d.IsDir() {
						n += allocatedBytes(p)
					}
					return nil
				}))
				return n
			}
			before, e := s.computeStats(statsScope{})
			must(e)
			initial := disk()
			id := newUUIDv7()
			at := time.Now()
			out, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
				for i := range ops {
					if e := fn(i+1, &ops[i]); e != nil {
						return e
					}
				}
				return nil
			})
			must(e)
			build := time.Since(at)
			after, e := s.computeStats(statsScope{})
			must(e)
			allocated := disk() - initial
			for _, k := range labels {
				must(s.DeleteObject("fixture", k))
			}
			keep := 0
			p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
			must(e)
			must(s.ApplyHistoryPrune(&p))
			result, e := s.maintainOnline(t.Context(), MaintOptions{GC: true, Repack: true, Wait: time.Second, MaxSourcePacks: 64, MaxDeletes: 100000, TargetBytes: 1 << 20, MaxLivePercent: 90})
			must(e)
			if !result.LiveSetOK {
				t.Fatal("GC")
			}
			final, e := s.computeStats(statsScope{})
			must(e)
			physical := disk()
			must(s.Close())
			s, e = OpenStore(root)
			must(e)
			rr, e := s.FileTreeOpenReader(id, 1)
			must(e)
			if rr.Root().Commitment() != out.Root.Commitment() {
				t.Fatal("root identity")
			}
			files := map[string]*FileTreeFileReader{}
			at = time.Now()
			for path, want := range expected {
				f, e := rr.Open(path)
				must(e)
				got, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				if !bytes.Equal(got, want) {
					t.Fatal("whole projected source truth", path)
				}
				files[path] = f
			}
			for _, r := range sel.r {
				f := files["/"+r.label]
				b := make([]byte, r.n)
				n, e := f.ReadAt(b, r.off)
				must(e)
				if n != len(b) || !bytes.Equal(b, data[r.label][r.off:r.off+r.n]) {
					t.Fatal("selected exact", r.key)
				}
			}
			elapsed := time.Since(at)
			must(rr.Close())
			checked, e := s.Verify(true)
			must(e)
			if !checked.OK() {
				t.Fatal(checked.Issues)
			}
			must(s.Close())
			t.Logf("%s sparse=%t refs=%d selected=%d unions=%d unionBytes=%d emitted=%d root additional reachable=%d allocated=%d post-retire reachable=%d store allocated=%d build=%s verify-read=%s", sel.name, sparse, len(sel.r), selected, union, unionBytes, len(ops), after.UniqueReachableChunkBytes-before.UniqueReachableChunkBytes, allocated, final.UniqueReachableChunkBytes, physical, build, elapsed)
		}
	}
}
