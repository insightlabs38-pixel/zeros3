package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type leaseVersion5155 struct {
	key, version string
	entry        *objectEntry
	body         []byte
	chunks       map[[32]byte]int64
	packs        map[string]packInfo
	loose        map[[32]byte]int64
}

func TestActualArchiveVersionClosure5155(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	r := os.Getenv("ZS_ROOT5155")
	goRoot := os.Getenv("ZS_GO_ROOT")
	var inv []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	p, e := os.ReadFile(filepath.Join(r, "studies/5061/out/source.json"))
	must(e)
	must(json.Unmarshal(p, &inv))
	var corpus [][]byte
	for _, name := range []string{"cmd/compile/internal/ssa/opGen.go", "cmd/compile/internal/ssa/rewrite386.go", "cmd/compile/internal/ssa/_gen/simdAMD64ops.go"} {
		var got []byte
		for _, x := range inv {
			if x.Name == name {
				got, e = os.ReadFile(filepath.Join(goRoot, "src", name))
				must(e)
				h := sha256.Sum256(got)
				if len(got) != x.Bytes || hex.EncodeToString(h[:]) != x.SHA256 {
					t.Fatal("source changed")
				}
				break
			}
		}
		if len(got) < 256<<10 {
			t.Fatal("missing source", name, len(got))
		}
		corpus = append(corpus, got)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("archive-lease-fixture"))
	must(s.KeepVersions("archive-lease-fixture"))
	v1 := bytes.Clone(corpus[0][:min(len(corpus[0]), 1<<20)])
	v2 := append(bytes.Clone(v1[:len(v1)*3/4]), corpus[1][:len(v1)-len(v1)*3/4]...)
	v3 := bytes.Clone(corpus[2][:min(len(corpus[2]), 1<<20)])
	plans := []struct {
		key  string
		body []byte
	}{{"versioned", v1}, {"alias-a", v1}, {"versioned", v2}, {"independent", v3}, {"alias-b", v2}}
	var versions []leaseVersion5155
	for _, p := range plans {
		obj, e := s.PutObject("archive-lease-fixture", p.key, p.body, "application/octet-stream", nil)
		must(e)
		versions = append(versions, leaseVersion5155{key: p.key, version: obj.manifestUUID, entry: obj, body: p.body})
	}
	// Seal and compact actual owned native content into real immutable pack files.
	s.sealSegments()
	reach, e := s.reachabilityScan(false, nil)
	must(e)
	opt := defaultCompactOptions()
	opt.TargetBytes = 1 << 20
	opt.MinBytes = 0
	opt.PackSmall = true
	opt.Compress = false
	_, e = s.compactLive(reach.liveSet(), opt)
	must(e)
	s.sealSegments()
	native := s.packSnap()
	for i := range versions {
		v := &versions[i]
		obj, e := s.lookupSource("archive-lease-fixture", v.key, v.version)
		must(e)
		if obj.manifestUUID != v.entry.manifestUUID || obj.manifestSHA256 != v.entry.manifestSHA256 {
			t.Fatal("version identity")
		}
		man, e := s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
		must(e)
		sm, e := s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
		must(e)
		bytesNow, e := s.readServedRange(sm, 0, int64(len(v.body)))
		must(e)
		if !bytes.Equal(bytesNow, v.body) {
			t.Fatal("wrong version bytes")
		}
		refs := man.Chunks
		d, e := decodeHexSHA256(man.ObjectSHA256)
		must(e)
		auth, e := s.authLoad(d)
		must(e)
		if auth != nil {
			refs = nil
			closed, e := s.authClosureOrder(d, nil)
			must(e)
			for _, rec := range closed {
				rr, e := s.authRecordChunks(rec)
				must(e)
				refs = append(refs, rr...)
			}
		}
		v.chunks = map[[32]byte]int64{}
		v.packs = map[string]packInfo{}
		v.loose = map[[32]byte]int64{}
		for _, ref := range refs {
			h, e := decodeHexSHA256(ref.SHA256)
			must(e)
			if n, ok := v.chunks[h]; ok {
				if n != ref.Length {
					t.Fatal("closure length")
				}
				continue
			}
			b, e := s.casRead(h)
			must(e)
			if int64(len(b)) != ref.Length || sha256.Sum256(b) != h {
				t.Fatal("bad closure chunk")
			}
			v.chunks[h] = ref.Length
			locs := native.appendLocs(nil, h)
			var ps []packInfo
			for _, l := range locs {
				pi := native.packs[l.pack]
				if !pi.open && pi.size > 0 {
					ps = append(ps, pi)
				}
			}
			sort.Slice(ps, func(i, j int) bool { return ps[i].path < ps[j].path })
			if len(ps) > 0 {
				v.packs[ps[0].path] = ps[0]
			} else {
				v.loose[h] = ref.Length
			}
		}
		if len(v.chunks) == 0 || len(v.packs) == 0 {
			t.Fatal("nonvacuous native closure", i, len(v.chunks), len(v.packs))
		}
		var c, n int64
		for _, x := range v.chunks {
			c += x
		}
		for _, x := range v.packs {
			n += x.size
		}
		t.Logf("version=%d namespace=%s logical=%d native_auth=%t closure_chunks=%d closure_raw_bytes=%d selected_packs=%d selected_pack_bytes=%d loose=%d", i, v.key, len(v.body), auth != nil, len(v.chunks), c, len(v.packs), n, len(v.loose))
	}
	if versions[0].version == versions[1].version || versions[0].entry.manifestUUID == versions[1].entry.manifestUUID {
		t.Fatal("alias not independently versioned")
	}
	if len(versions[0].chunks) != len(versions[1].chunks) {
		t.Fatal("alias closure size")
	}
	for h, n := range versions[0].chunks {
		if versions[1].chunks[h] != n {
			t.Fatal("alias closure differs")
		}
	}
	// Two scratch byte-copy policies over exact native closures. Physical lease state
	// is test-only, independent of the native object's normal logical read state.
	cache := t.TempDir()
	whole := filepath.Join(cache, "whole")
	fine := filepath.Join(cache, "fine")
	must(os.Mkdir(whole, 0700))
	must(os.Mkdir(fine, 0700))
	ready := map[int]bool{}
	packRef := map[string]int{}
	chunkRefCount := map[[32]byte]int{}
	looseRef := map[[32]byte]int{}
	packPath := func(p string) string {
		return filepath.Join(whole, fmt.Sprintf("%x", sha256.Sum256([]byte(p))), filepath.Base(p))
	}
	chunkPath := func(root string, h [32]byte) string { return filepath.Join(root, hex.EncodeToString(h[:])) }
	copyChunk := func(root string, h [32]byte, n int64) int64 {
		b, e := s.casRead(h)
		must(e)
		if int64(len(b)) != n || sha256.Sum256(b) != h {
			t.Fatal("copy proof")
		}
		fn := chunkPath(root, h)
		must(os.WriteFile(fn, b, 0600))
		got, e := os.ReadFile(fn)
		must(e)
		if !bytes.Equal(got, b) {
			t.Fatal("copy mismatch")
		}
		return n
	}
	restore := func(i int) (int64, int64) {
		if ready[i] {
			t.Fatal("already ready")
		}
		v := versions[i]
		var w, c int64
		for p, info := range v.packs {
			if packRef[p] == 0 {
				b, e := os.ReadFile(p)
				must(e)
				if int64(len(b)) != info.size {
					t.Fatal("pack size")
				}
				fn := packPath(p)
				must(os.Mkdir(filepath.Dir(fn), 0700))
				must(os.WriteFile(fn, b, 0600))
				pi, _, e := verifyPackFile(fn)
				must(e)
				if pi.id != info.id || pi.size != info.size {
					t.Fatal("pack proof")
				}
				w += int64(len(b))
			}
			packRef[p]++
		}
		for h, n := range v.loose {
			if looseRef[h] == 0 {
				w += copyChunk(whole, h, n)
			}
			looseRef[h]++
		}
		for h, n := range v.chunks {
			if chunkRefCount[h] == 0 {
				c += copyChunk(fine, h, n)
			}
			chunkRefCount[h]++
		}
		ready[i] = true
		return w, c
	}
	release := func(i int) {
		if !ready[i] {
			t.Fatal("not ready")
		}
		v := versions[i]
		delete(ready, i)
		for p := range v.packs {
			packRef[p]--
			if packRef[p] == 0 {
				must(os.Remove(packPath(p)))
				must(os.Remove(filepath.Dir(packPath(p))))
				delete(packRef, p)
			}
		}
		for h := range v.loose {
			looseRef[h]--
			if looseRef[h] == 0 {
				must(os.Remove(chunkPath(whole, h)))
				delete(looseRef, h)
			}
		}
		for h := range v.chunks {
			chunkRefCount[h]--
			if chunkRefCount[h] == 0 {
				must(os.Remove(chunkPath(fine, h)))
				delete(chunkRefCount, h)
			}
		}
	}
	verifyReady := func(i int) {
		if !ready[i] {
			t.Fatal("version not leased")
		}
		v := versions[i]
		for p := range v.packs {
			if packRef[p] <= 0 {
				t.Fatal("missing pack ref")
			}
			if _, e := os.Stat(packPath(p)); e != nil {
				t.Fatal(e)
			}
		}
		for h, n := range v.chunks {
			b, e := os.ReadFile(chunkPath(fine, h))
			must(e)
			if int64(len(b)) != n || sha256.Sum256(b) != h {
				t.Fatal("leased chunk mismatch")
			}
		}
	}
	var wholeBytes, chunkBytes int64
	for _, i := range []int{0, 1, 2, 4, 3} {
		w, c := restore(i)
		wholeBytes += w
		chunkBytes += c
		if (i == 1 || i == 4) && (w != 0 || c != 0) {
			t.Fatal("exact alias fetched twice", i, w, c)
		}
		verifyReady(i)
		t.Logf("restore_version=%d new_whole_pack_copy=%d new_verified_raw_chunk_copy=%d ready_versions=%d", i, w, c, len(ready))
	}
	release(0)
	if ready[0] {
		t.Fatal("expired logical version")
	}
	verifyReady(1)
	verifyReady(2)
	release(2)
	verifyReady(4)
	release(1)
	release(4)
	verifyReady(3)
	release(3)
	if len(packRef) != 0 || len(looseRef) != 0 || len(chunkRefCount) != 0 || len(ready) != 0 {
		t.Fatal("lease leak")
	}
	for _, dir := range []string{whole, fine} {
		ents, e := os.ReadDir(dir)
		must(e)
		if len(ents) != 0 {
			t.Fatal("cached payload leak")
		}
	}
	current, _, e := s.HeadObject("archive-lease-fixture", "versioned")
	must(e)
	if current.manifestUUID != versions[2].version {
		t.Fatal("test restore changed native current root")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	t.Logf("verified actual versions=%d total_unique_whole_pack_copy=%d total_unique_raw_chunk_copy=%d aliases independent, no native head change", len(versions), wholeBytes, chunkBytes)
}
