//go:build f37lab

// F37 lab adapter: builds stores from authentic version histories, exports
// the physical/logical inventory the portable protection code consumes, and
// checks physical reconstructions against the engine. Research only; it is
// copied next to zeros3.go in a disposable worktree of the pinned engine.
//
//	F37_CFG='{"name":"jq","real_dir":"/data/hist-jq","out":"/data/st-jq","keep":3,"seals":4}' \
//	  go test -tags f37lab -run TestF37Build -v -timeout 0
package main

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

type f37Cfg struct {
	Name    string `json:"name"`
	RealDir string `json:"real_dir"`
	Out     string `json:"out"`
	Keep    int    `json:"keep"`  // keep-last history versions per key
	Seals   int    `json:"seals"` // seal points (and maintenance passes) per step
	Steps   int    `json:"steps"` // 0: every version directory
	NoMaint bool   `json:"no_maint"`
	// Syn generates a labelled synthetic history instead of reading RealDir.
	Syn *f37Syn `json:"syn,omitempty"`
}

// f37Syn is the SYNTHETIC scale family: Objects initial objects with
// log-normal sizes (median Median bytes, sigma Sigma, capped at Cap); each
// step rewrites a random window of Modify of the objects, deletes Delete and
// adds Add of them. Half the objects are text-like (compressible), half
// random. Deterministic in Seed.
type f37Syn struct {
	Objects int     `json:"objects"`
	Median  float64 `json:"median"`
	Sigma   float64 `json:"sigma"`
	Cap     int     `json:"cap"`
	Steps   int     `json:"steps"`
	Modify  float64 `json:"modify"`
	Delete  float64 `json:"delete"`
	Add     float64 `json:"add"`
	Seed    uint64  `json:"seed"`
}

// f37SynVersions returns a function producing step i's full key->content map
// lazily (content generated on demand, shared across steps when unchanged).
func f37SynSteps(c *f37Syn) []map[string][]byte {
	r := rand.New(rand.NewPCG(c.Seed, 37))
	words := make([][]byte, 4096)
	for i := range words {
		w := make([]byte, 3+r.IntN(9))
		for j := range w {
			w[j] = byte('a' + r.IntN(26))
		}
		words[i] = w
	}
	fill := func(b []byte, text bool) {
		if !text {
			for i := 0; i+8 <= len(b); i += 8 {
				binary.LittleEndian.PutUint64(b[i:], r.Uint64())
			}
			for i := len(b) &^ 7; i < len(b); i++ {
				b[i] = byte(r.Uint32())
			}
			return
		}
		for i := 0; i < len(b); {
			w := words[int(math.Abs(r.NormFloat64())*300)%len(words)]
			i += copy(b[i:], w)
			if i < len(b) {
				b[i] = ' '
				i++
			}
		}
	}
	newObj := func() []byte {
		n := int(c.Median * math.Exp(c.Sigma*r.NormFloat64()))
		n = max(1, min(n, c.Cap))
		b := make([]byte, n)
		fill(b, r.IntN(2) == 0)
		return b
	}
	cur := map[string][]byte{}
	next := 0
	add := func() {
		cur[fmt.Sprintf("o%07d", next)] = newObj()
		next++
	}
	for i := 0; i < c.Objects; i++ {
		add()
	}
	steps := []map[string][]byte{maps.Clone(cur)}
	for st := 1; st < c.Steps; st++ {
		keys := slices.Sorted(maps.Keys(cur))
		for _, k := range keys {
			x := r.Float64()
			switch {
			case x < c.Delete:
				delete(cur, k)
			case x < c.Delete+c.Modify:
				old := cur[k]
				b := append([]byte(nil), old...)
				w := min(len(b), 64<<10+r.IntN(1<<20))
				at := r.IntN(len(b) - w + 1)
				fill(b[at:at+w], r.IntN(2) == 0)
				cur[k] = b
			}
		}
		for i := 0; i < int(c.Add*float64(c.Objects)); i++ {
			add()
		}
		steps = append(steps, maps.Clone(cur))
	}
	return steps
}

func f37Must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// ---- inventory -----------------------------------------------------------------

// f37Inv is one consistent snapshot of a store: every published pack with its
// records, the loose chunks, and every live root with the digests its content
// depends on (authoritative closure, plus its manifest when packed).
type f37Inv struct {
	Name    string           `json:"name"`
	Step    int              `json:"step"`
	Chunks  []string         `json:"chunks"` // digest table (hex); records and roots index into it
	Packs   []f37Pack        `json:"packs"`
	Loose   []int32          `json:"loose"`
	Roots   []f37Root        `json:"roots"`
	EngLive []int32          `json:"eng_live"` // digests the engine's own liveness scan marks live
	Files   map[string]int64 `json:"files"`    // non-pack store files by class: bytes
}

type f37Pack struct {
	ID    string     `json:"id"`
	Tier  string     `json:"tier"`
	Size  int64      `json:"size"`
	MTime int64      `json:"mtime"`
	Recs  [][4]int64 `json:"recs"` // chunk index, payload offset, stored, logical
}

type f37Root struct {
	S string  `json:"s"` // cur:key | hist:key@version
	N int64   `json:"n"` // logical bytes
	C []int32 `json:"c"` // distinct chunk indices (manifest included when packed)
}

func f37Inventory(t testing.TB, s *Store, name string, step int) *f37Inv {
	inv := &f37Inv{Name: name, Step: step, Files: map[string]int64{}}
	idx := map[[32]byte]int32{}
	id := func(sum [32]byte) int32 {
		if i, ok := idx[sum]; ok {
			return i
		}
		i := int32(len(inv.Chunks))
		idx[sum] = i
		inv.Chunks = append(inv.Chunks, hex.EncodeToString(sum[:]))
		return i
	}
	files, err := listPackInventory(s.root, s.formatSnapshot().StoreFormatVersion)
	f37Must(t, err)
	for _, f := range files {
		info, entries, err := loadPackFile(f.path)
		if err != nil {
			t.Logf("inventory: skip %s: %v", f.path, err)
			continue
		}
		fi, _ := os.Stat(f.path)
		p := f37Pack{ID: info.id, Tier: f.t.String(), Size: info.size, MTime: fi.ModTime().Unix()}
		for _, e := range entries {
			p.Recs = append(p.Recs, [4]int64{int64(id(e.sha)), int64(e.off), int64(e.stored), int64(e.logical)})
		}
		inv.Packs = append(inv.Packs, p)
	}
	filepath.WalkDir(s.root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(s.root, p)
		fi, _ := d.Info()
		cls := strings.SplitN(rel, string(filepath.Separator), 2)[0]
		switch {
		case strings.HasSuffix(p, packFileSuffix):
			cls = "packs"
		case cls == "chunks":
			if sum, err := decodeHexSHA256(filepath.Base(p)); err == nil {
				inv.Loose = append(inv.Loose, id(sum))
			}
		}
		inv.Files[cls] += fi.Size()
		return nil
	})
	st := s.packSnap()
	var locs [4]packLoc
	closure := func(manUUID string, manSHA [32]byte) ([]int32, error) {
		man, err := s.readVerifiedManifest(manUUID, manSHA)
		if err != nil {
			return nil, err
		}
		seen := map[int32]bool{}
		var out []int32
		add := func(sum [32]byte) {
			i := id(sum)
			if !seen[i] {
				seen[i] = true
				out = append(out, i)
			}
		}
		if len(st.appendLocs(locs[:0], manSHA)) > 0 {
			add(manSHA)
		}
		for _, c := range s.rootDependencyChunks(man) {
			sum, err := decodeHexSHA256(c.SHA256)
			if err != nil {
				return nil, err
			}
			add(sum)
		}
		return out, nil
	}
	cur, err := s.snapshotNamespace()
	f37Must(t, err)
	for _, o := range cur {
		c, err := closure(o.entry.manifestUUID, o.entry.manifestSHA256)
		f37Must(t, err)
		inv.Roots = append(inv.Roots, f37Root{S: "cur:" + o.bucket + "/" + o.key, N: o.entry.size, C: c})
	}
	hist, err := s.snapshotHistory()
	f37Must(t, err)
	for _, o := range hist {
		c, err := closure(o.entry.manifestUUID, o.entry.manifestSHA256)
		f37Must(t, err)
		inv.Roots = append(inv.Roots, f37Root{S: "hist:" + o.bucket + "/" + o.key + "@" + o.entry.versionID, N: o.entry.size, C: c})
	}
	rr, err := s.reachabilityScan(false, nil)
	f37Must(t, err)
	ls := rr.liveSet()
	for sum, i := range idx {
		if ls.has(sum) || ls.hasManifest(sum) {
			inv.EngLive = append(inv.EngLive, i)
		}
	}
	slices.Sort(inv.EngLive)
	return inv
}

func f37WriteJSONGz(t testing.TB, path string, v any) {
	f, err := os.Create(path)
	f37Must(t, err)
	zw := gzip.NewWriter(f)
	f37Must(t, json.NewEncoder(zw).Encode(v))
	f37Must(t, zw.Close())
	f37Must(t, f.Close())
}

// ---- build ---------------------------------------------------------------------

// TestF37Build ingests every version directory of an authentic history as one
// step: each file is PUT under its key (unchanged files dedup to the same
// chunks), keys absent from the version are deleted, history is pruned to
// keep-last Keep, and online maintenance (gc + repack at the default 50 %
// live threshold) runs between write bursts and after the step. An inventory
// is exported after every step; the final store is kept for physical work.
func TestF37Build(t *testing.T) {
	var c f37Cfg
	f37Must(t, json.Unmarshal([]byte(os.Getenv("F37_CFG")), &c))
	var vers []string
	var syn []map[string][]byte
	if c.Syn != nil {
		syn = f37SynSteps(c.Syn)
		vers = make([]string, len(syn))
	} else {
		ents, err := os.ReadDir(c.RealDir)
		f37Must(t, err)
		for _, e := range ents {
			if e.IsDir() {
				vers = append(vers, filepath.Join(c.RealDir, e.Name()))
			}
		}
		sort.Strings(vers)
	}
	if c.Steps > 0 && c.Steps < len(vers) {
		vers = vers[:c.Steps]
	}
	dir := filepath.Join(c.Out, "store")
	f37Must(t, os.MkdirAll(filepath.Join(c.Out, "inv"), 0o755))
	s0, err := OpenStore(dir)
	f37Must(t, err)
	f37Must(t, s0.CreateBucket("b"))
	f37Must(t, s0.Close())
	s, err := openStoreWith(dir, true, true, true) // serve-mode open: owns online maintenance
	f37Must(t, err)
	defer func() { s.Close() }()
	converge := func() {
		if c.NoMaint {
			return
		}
		opt := defaultMaintOptions()
		opt.Wait = time.Minute
		for pass := 0; pass < 6; pass++ {
			rep, err := s.maintainOnline(context.Background(), opt)
			f37Must(t, err)
			if rep.PacksRetired == 0 && rep.PacksDeferred == 0 && pass > 0 {
				break
			}
		}
	}
	cur := map[string][32]byte{}
	type stepLog struct {
		Step                     int
		Puts, Dels, Packs, Loose int
		PutBytes, PackBytes      int64
		WallMs                   float64
	}
	logf, err := os.Create(filepath.Join(c.Out, "build.jsonl"))
	f37Must(t, err)
	defer logf.Close()
	seals := max(1, c.Seals)
	for step, vd := range vers {
		t0 := time.Now()
		next := map[string][]byte{}
		if syn != nil {
			next = syn[step]
		} else {
			fs, err := os.ReadDir(vd)
			f37Must(t, err)
			for _, f := range fs {
				b, err := os.ReadFile(filepath.Join(vd, f.Name()))
				f37Must(t, err)
				next[f.Name()] = b
			}
		}
		var sl stepLog
		sl.Step = step
		keys := slices.Sorted(maps.Keys(next))
		per := max(1, (len(keys)+seals-1)/seals)
		for i, k := range keys {
			sum := sha256.Sum256(next[k])
			if old, ok := cur[k]; ok && old == sum {
				continue // unchanged: no new version
			}
			_, err := s.PutObject("b", k, next[k], "application/octet-stream", nil)
			f37Must(t, err)
			cur[k] = sum
			sl.Puts++
			sl.PutBytes += int64(len(next[k]))
			if (i+1)%per == 0 {
				s.sealSegments()
				converge()
			}
		}
		for k := range cur {
			if _, ok := next[k]; !ok {
				f37Must(t, s.DeleteObject("b", k))
				delete(cur, k)
				sl.Dels++
			}
		}
		if c.Keep >= 0 && step > 0 {
			s.maintPruneHistory(c.Keep)
		}
		s.sealSegments()
		converge()
		inv := f37Inventory(t, s, c.Name, step)
		f37WriteJSONGz(t, filepath.Join(c.Out, "inv", fmt.Sprintf("%02d.json.gz", step)), inv)
		sl.Packs, sl.Loose = len(inv.Packs), len(inv.Loose)
		for _, p := range inv.Packs {
			sl.PackBytes += p.Size
		}
		sl.WallMs = float64(time.Since(t0).Microseconds()) / 1000
		b, _ := json.Marshal(sl)
		logf.Write(append(b, '\n'))
		t.Logf("step %d: puts %d dels %d packs %d (%d B) loose %d", step, sl.Puts, sl.Dels, sl.Packs, sl.PackBytes, sl.Loose)
	}
	// oracle for the current namespace
	oracle := map[string]string{}
	for k, v := range cur {
		oracle[k] = hex.EncodeToString(v[:])
	}
	ob, _ := json.MarshalIndent(oracle, "", " ")
	f37Must(t, os.WriteFile(filepath.Join(c.Out, "oracle.json"), ob, 0o644))
	vr, err := s.Verify(true)
	f37Must(t, err)
	if !vr.OK() {
		t.Fatalf("final deep verify: %+v", vr)
	}
	for k, want := range cur {
		got, err := df31Read(s, k)
		f37Must(t, err)
		if sha256.Sum256(got) != want {
			t.Fatalf("%s: content differs", k)
		}
	}
}
