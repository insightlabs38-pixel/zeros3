package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// DF122: an offline repack verifies each staged replacement once, as soon as it
// is staged (every record decoded against its digest), binds that verification to
// the sealed file (sameSealedPack: same inode, size and mtime through rename and
// publication), and lets it stand for the final carry gate's reread of the
// replacement's records; transported records are not decoded before staging, and
// a replacement that fails its verification is staged again with every
// transported payload checked first (the carry without sealProof). The tests
// compare the sealed carry with the full gate (carrySealProof off) on copies of
// one store, and cut the sealed file at each publication point.

// df122Copy copies a closed store directory.
func df122Copy(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		to := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(to, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(to, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// df122Packs lists the store's pack IDs with their tiers, sorted.
func df122Packs(t *testing.T, dir string) []string {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var out []string
	for _, p := range s.packSnap().packs {
		out = append(out, fmt.Sprintf("%d:%s", p.tier, filepath.Base(p.path)))
	}
	slices.Sort(out)
	return out
}

// df122Repack runs an offline repack of dir with sealProof on or off.
func df122Repack(t *testing.T, dir string, sealed bool, opt repackOptions) (RepackResult, error) {
	t.Helper()
	saved := carrySealProof
	carrySealProof = sealed
	defer func() { carrySealProof = saved }()
	return repackStore(dir, opt)
}

// df122Counts lists a repack's selection, carry and write figures.
func df122Counts(r RepackResult) string {
	return fmt.Sprint(r.PacksSelected, r.PacksRewritten, r.PacksKeptUnchanged, r.PacksFullyDead, r.HeldPacks, len(r.Quarantined),
		r.RecordsTransported, r.DictsKept, r.PlainTransported, r.PresetTransported, r.KeepRefused, r.KeepScreened,
		r.RecordsCopied, r.BytesRead, r.PacksWritten, r.BytesWritten, r.RawRecords, r.CompressedRecords, r.LogicalBytes,
		r.StoredBytes, r.PacksDeleted, r.BytesDeleted, r.BytesReclaimed)
}

type df122Fixture struct {
	name string
	cdc  bool // asserts physical records: exempt from the retire-all lane
	make func(t *testing.T) (dir string, objs map[string][]byte, opt repackOptions)
}

var df122Fixtures = []df122Fixture{
	{"plain", true, func(t *testing.T) (string, map[string][]byte, repackOptions) {
		objs := df47TextObjects(40)
		dir := df47Warm(t, objs)
		df47Shrink(t, dir, objs, func(k string) bool { return k[len(k)-1] == '3' })
		return dir, objs, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true}
	}},
	{"cold", true, func(t *testing.T) (string, map[string][]byte, repackOptions) {
		objs := df47Covered(df33SmallObjects(400), false)
		dir := df23Native(t, objs)
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range slices.Sorted(func(y func(string) bool) {
			for k := range objs {
				if !y(k) {
					return
				}
			}
		}) {
			if df46Gone(k, false) {
				mustOK(t, s.DeleteObject("b", k))
				delete(objs, k)
			}
		}
		s.maintPruneHistory(0)
		s.Close()
		if _, err := gcCollect(dir, true); err != nil {
			t.Fatal(err)
		}
		return dir, objs, repackOptions{Tier: "cold", TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true}
	}},
	{"raw", false, func(t *testing.T) (string, map[string][]byte, repackOptions) {
		objs := df47TextObjects(30)
		dir := t.TempDir()
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		b5PutAll(t, s, objs)
		s.Close()
		df47Shrink(t, dir, objs, func(k string) bool { return k[len(k)-1] == '7' })
		return dir, objs, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100}
	}},
	{"mixed", false, func(t *testing.T) (string, map[string][]byte, repackOptions) {
		objs := df47TextObjects(24)
		for k, v := range df47SmallObjects(120) {
			objs[k] = v
		}
		dir := df47Warm(t, objs)
		df47Shrink(t, dir, objs, func(k string) bool { return k[len(k)-1] == '1' || k[len(k)-1] == '6' })
		return dir, objs, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true}
	}},
}

// TestDF122SealedCarryMatchesGate: on copies of one store, the sealed carry
// writes exactly the replacement packs the full gate writes, with the same
// carry counts; its proof stands for every carried record's reread (the gate
// arm proves none); both stores read back exactly and verify deep.
func TestDF122SealedCarryMatchesGate(t *testing.T) {
	dfDenseCold(t)
	for _, fx := range df122Fixtures {
		t.Run(fx.name, func(t *testing.T) {
			if fx.cdc {
				g1CDCSpecific(t, "layout") // asserts transported physical records
			}
			dir, objs, opt := fx.make(t)
			gate := df122Copy(t, dir)
			rs, err := df122Repack(t, dir, true, opt)
			if err != nil {
				t.Fatal(err)
			}
			rg, err := df122Repack(t, gate, false, opt)
			if err != nil {
				t.Fatal(err)
			}
			if rs.PacksRewritten == 0 || rs.RecordsCopied == 0 {
				t.Fatalf("nothing carried: %+v", rs)
			}
			if rs.RecordsSealProven == 0 || rg.RecordsSealProven != 0 {
				t.Fatalf("sealed proofs: sealed %d, gate %d", rs.RecordsSealProven, rg.RecordsSealProven)
			}
			if fx.cdc && rs.PlainTransported+rs.RecordsTransported+rs.PresetTransported == 0 {
				t.Fatalf("no record transported: %+v", rs)
			}
			if a, b := df122Counts(rs), df122Counts(rg); a != b {
				t.Fatalf("results differ:\nsealed %s\ngate   %s", a, b)
			}
			if a, b := df122Packs(t, dir), df122Packs(t, gate); !slices.Equal(a, b) {
				t.Fatalf("replacement packs differ:\nsealed %v\ngate   %v", a, b)
			}
			df47Check(t, dir, objs)
			df47Check(t, gate, objs)
		})
	}
}

// TestDF122SealedCarryRestagesDamage: a damaged source record that the sealed
// carry copies fails the staged replacement's verification; the batch is staged
// again with every payload checked, and the outcome (held and quarantined pack,
// transported count, packs written) is the full gate's.
func TestDF122SealedCarryRestagesDamage(t *testing.T) {
	dfDenseCold(t)
	g1CDCSpecific(t, "layout") // damages a physical record
	for _, fx := range df122Fixtures[:2] {
		t.Run(fx.name, func(t *testing.T) {
			dir, objs, opt := fx.make(t)
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			want := packCodecDeflate
			if fx.name == "cold" {
				want = packCodecNative
			}
			live := map[[32]byte]bool{} // objects under 16 KiB are one chunk
			for _, v := range objs {
				live[sha256.Sum256(v)] = true
			}
			flipped := false
			for _, p := range s.packSnap().packs {
				_, entries, _ := loadPackFile(p.path)
				for _, e := range entries {
					if e.codec == want && live[e.sha] && !flipped {
						df46Flip(t, p.path, int64(e.off)+int64(e.stored)/2)
						flipped = true
					}
				}
			}
			s.Close()
			if !flipped {
				t.Fatal("no live record to damage")
			}
			gate := df122Copy(t, dir)
			restaged := carrySealRestages.Load()
			rs, err := df122Repack(t, dir, true, opt)
			if err != nil {
				t.Fatal(err)
			}
			restaged = carrySealRestages.Load() - restaged
			rg, err := df122Repack(t, gate, false, opt)
			if err != nil {
				t.Fatal(err)
			}
			if fx.name == "plain" && restaged == 0 {
				t.Fatal("the damaged DEFLATE record was not copied and restaged")
			}
			t.Logf("%s: %d replacement(s) staged again", fx.name, restaged)
			if rs.HeldPacks == 0 || rs.HeldPacks != rg.HeldPacks || len(rs.Quarantined) != len(rg.Quarantined) ||
				rs.PlainTransported != rg.PlainTransported || rs.RecordsTransported != rg.RecordsTransported || rs.PacksWritten != rg.PacksWritten {
				t.Fatalf("damaged source:\nsealed %+v\ngate   %+v", rs, rg)
			}
			if a, b := df122Packs(t, dir), df122Packs(t, gate); !slices.Equal(a, b) {
				t.Fatalf("packs differ:\nsealed %v\ngate   %v", a, b)
			}
		})
	}
}

// TestDF122SealedCarryFaultCuts: a sealed replacement written to after its
// verification -- staged, renamed, or published and indexed -- never stands for
// the reread: the repack fails before anything is removed, every original pack
// stays, and a later repack completes with every object exact.
func TestDF122SealedCarryFaultCuts(t *testing.T) {
	for _, cut := range []string{hookPackBeforePublish, hookPackAfterRename, hookPackPublished} {
		t.Run(cut, func(t *testing.T) {
			dir, objs, opt := df122Fixtures[3].make(t)
			before := df122Packs(t, dir)
			var once sync.Once
			testHook = func(p string) {
				if p != cut {
					return
				}
				once.Do(func() {
					var target string
					if cut == hookPackBeforePublish {
						for _, d := range []string{filepath.Join(dir, "tmp")} {
							filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
								if err == nil && strings.HasPrefix(e.Name(), "pack-") && strings.HasSuffix(e.Name(), ".tmp") {
									target = p
								}
								return nil
							})
						}
					} else {
						newest := int64(-1)
						filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
							if err == nil && strings.HasSuffix(e.Name(), packFileSuffix) {
								if fi, err := e.Info(); err == nil && fi.ModTime().UnixNano() > newest {
									newest, target = fi.ModTime().UnixNano(), p
								}
							}
							return nil
						})
					}
					if target == "" {
						t.Errorf("%s: no file to cut", cut)
						return
					}
					fi, err := os.Stat(target)
					if err != nil {
						t.Errorf("%s: %v", cut, err)
						return
					}
					df46Flip(t, target, fi.Size()/3) // inside the record area
				})
			}
			res, err := df122Repack(t, dir, true, opt)
			testHook = nil
			if err == nil || res.PacksDeleted != 0 {
				t.Fatalf("cut %s: repack err=%v %+v", cut, err, res)
			}
			for _, p := range before {
				id := p[strings.IndexByte(p, ':')+1:]
				m, _ := filepath.Glob(filepath.Join(dir, "*", id))
				m2, _ := filepath.Glob(filepath.Join(dir, "*", "*", id))
				if len(m)+len(m2) == 0 {
					t.Fatalf("cut %s: original pack %s removed", cut, id)
				}
			}
			df33ResetDicts()
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			b5CheckAll(t, s, objs)
			s.Close()
			// Drop the damaged published replacement (a redundant pack) as an
			// operator would after the failed run, then repack again.
			if cut != hookPackBeforePublish {
				filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
					if err == nil && strings.HasSuffix(e.Name(), packFileSuffix) && !slices.ContainsFunc(before, func(b string) bool { return strings.HasSuffix(b, ":"+e.Name()) }) {
						os.Remove(p)
					}
					return nil
				})
			}
			if _, err := df122Repack(t, dir, true, opt); err != nil {
				t.Fatal(err)
			}
			df47Check(t, dir, objs)
		})
	}
}
