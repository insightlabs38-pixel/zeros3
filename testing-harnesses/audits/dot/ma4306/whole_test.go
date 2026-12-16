package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

var ma4306Scratch bool
var ma4306Calls int

type ma4306Obj struct {
	n      int
	hash   [32]byte
	probes map[int][]byte
}

func ma4306Fixture(t *testing.T, src []byte) (*Store, string, map[string]ma4306Obj) {
	t.Helper()
	root, e := os.MkdirTemp(os.Getenv("ZEROS3_MA4306_EXT4"), "repack-")
	mustOK(t, e)
	t.Cleanup(func() { mustOK(t, os.RemoveAll(root)) })
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("need actual ext4")
	}
	s := b4OpenMaint(t, root)
	t.Cleanup(func() { s.Close() })
	mustOK(t, s.CreateBucket("b"))
	objects := map[string]ma4306Obj{}
	for family, n := range []int{32768, 32768, 40960} {
		b, e := s.newPackBuilder(tierHot, nil, n)
		mustOK(t, e)
		defer b.Abort()
		var refs []chunkRef
		sum := sha256.New()
		etag := md5.New()
		body := make([]byte, 0, n*800)
		for j := range n {
			width := 384 + j%769
			begin := int(uint64(j) * 104729 % uint64(len(src)-width))
			p := bytes.Clone(src[begin : begin+width])
			if family == 0 || family == 2 && j%3 == 0 {
				for k := 0; k < width; k += 32 {
					x := sha256.Sum256(binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint64(nil, uint64(family*n+j)), uint64(k)))
					copy(p[k:], x[:])
				}
			}
			binary.LittleEndian.PutUint64(p, uint64(family)<<32|uint64(j))
			id := sha256.Sum256(p)
			b.Add(id, p)
			if family == 1 && j%2 != 0 || family == 2 && j%4 != 0 {
				continue
			}
			refs = append(refs, chunkRef{SHA256: hex.EncodeToString(id[:]), Length: int64(width)})
			sum.Write(p)
			etag.Write(p)
			body = append(body, p...)
		}
		staged, entries, e := b.Finish()
		mustOK(t, e)
		_, e = s.publishPack(tierHot, staged, entries)
		mustOK(t, e)
		id := ([32]byte)(sum.Sum(nil))
		m := buildManifestV1FromRefs(refs, int64(len(body)), id, hex.EncodeToString(etag.Sum(nil)), "application/octet-stream", nil)
		m.ManifestUUID = fmt.Sprintf("018f7271-0000-7000-8000-%012x", family+1)
		m.VersionID = m.ManifestUUID
		m.CreatedAt = time.Unix(1800000000, 0).UTC()
		u, d, e := s.publishManifest(m)
		mustOK(t, e)
		key := fmt.Sprintf("family-%d", family)
		_, e = s.commitObjectRoot("b", key, u, d, m)
		mustOK(t, e)
		obj := ma4306Obj{n: len(body), hash: id, probes: map[int][]byte{}}
		for _, i := range []int{0, 377, len(body) / 3, len(body) / 2, len(body) - 8192} {
			obj.probes[i] = bytes.Clone(body[i : i+4096])
		}
		objects[key] = obj
	}
	return s, root, objects
}

func ma4306PackProof(t *testing.T, s *Store) ([]string, int64) {
	t.Helper()
	var out []string
	var blocks int64
	for _, p := range s.packSnap().packs {
		st, e := os.Stat(p.path)
		mustOK(t, e)
		fs := st.Sys().(*syscall.Stat_t)
		blocks += fs.Blocks * 512
		out = append(out, fmt.Sprintf("%s:%s:%d", p.tier.String(), p.id, st.Size()))
	}
	slices.Sort(out)
	return out, blocks
}

func TestMA4306WholeRepack(t *testing.T) {
	defer func() { ma4306Scratch = false }()
	file := os.Getenv("ZEROS3_MA4306_SOURCE")
	b, e := os.ReadFile(file)
	mustOK(t, e)
	pin, e := os.ReadFile(file + ".sha256")
	mustOK(t, e)
	if fmt.Sprintf("%x", sha256.Sum256(b)) != string(bytes.TrimSpace(pin)) {
		t.Fatal("source blob mismatch")
	}
	s, dryRoot, objects := ma4306Fixture(t, b)
	scratch := &rawSampleIndexScratch{}
	indexChecks := 0
	for _, p := range s.packSnap().packs {
		if !isPackFileName(filepath.Base(p.path)) {
			continue
		}
		a, x, e := loadPackFile(p.path)
		mustOK(t, e)
		b, y, e := loadPackFileWithScratch(p.path, scratch)
		mustOK(t, e)
		if !reflect.DeepEqual(a, b) || !slices.Equal(x, y) {
			t.Fatal("identical pack index changed", p.id, len(x), len(y))
		}
		indexChecks++
	}
	if indexChecks < 3 {
		t.Fatal("no repeated scratch loads", indexChecks)
	}
	t.Logf("MA4306 exact index scratch loads=%d", indexChecks)

	r, e := s.reachabilityScan(false, nil)
	mustOK(t, e)
	if !r.OK() {
		t.Fatal("invalid official root graph", r.Issues)
	}
	if u := s.packUsagesLive(r.liveSet()); len(u) < 3 {
		t.Fatal("needs physical production packs", len(u))
	}
	rounds := 4
	if testRace {
		rounds = 1
	}
	stock := repackOptions{TargetBytes: 128 << 20, MaxLivePercent: 0, Compress: true, RawMinBenefit: .2, MaxSourcePacks: 1, DryRun: true}
	recompress := repackOptions{TargetBytes: 128 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, MinBenefit: .82, BlockLog: 15, MaxSourcePacks: 1, DryRun: true}
	type panel struct {
		name string
		opt  repackOptions
	}
	for _, which := range []panel{{"default", stock}, {"recompress", recompress}} {
		for _, temp := range []string{"cold", "warm"} {
			for q := range rounds {
				var result [2]RepackResult
				for k := range 2 {
					arm := (q + k) & 1
					ma4306Scratch = arm == 1
					ma4306Calls = 0
					var resident, pages int
					for _, p := range s.packSnap().packs {
						x, y := ma4306SetCache(t, p.path, temp)
						resident += x
						pages += y
					}
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					now := time.Now()
					res, e := s.repack(&r, which.opt)
					mustOK(t, e)
					ns := time.Since(now).Nanoseconds()
					runtime.ReadMemStats(&m1)
					if res.BenefitProbeBytes == 0 || arm == 1 && ma4306Calls == 0 || res.PacksSelected > 1 {
						t.Fatal("no guarded production screen", which.name, arm, res.BenefitProbeBytes, ma4306Calls, res.PacksSelected)
					}
					result[arm] = res
					t.Logf("MA4306 dry mode=%s temp=%s round=%d arm=%d resident=%d pages=%d calls=%d probe=%d selected=%d ns=%d alloc=%d", which.name, temp, q, arm, resident, pages, ma4306Calls, res.BenefitProbeBytes, res.PacksSelected, ns, m1.TotalAlloc-m0.TotalAlloc)
				}
				if !reflect.DeepEqual(result[0], result[1]) {
					t.Fatal("policy differs", which.name, result)
				}
			}
		}
	}
	mustOK(t, s.Close())
	var results [2]RepackResult
	var before, after [2][]string
	var inBlocks, outBlocks [2]int64
	for arm := range 2 {
		root, e := os.MkdirTemp(os.Getenv("ZEROS3_MA4306_EXT4"), "apply-")
		mustOK(t, e)
		t.Cleanup(func() { mustOK(t, os.RemoveAll(root)) })
		if msg, e := exec.Command("cp", "-a", "--reflink=never", "--sparse=never", dryRoot+"/.", root).CombinedOutput(); e != nil {
			t.Fatal("freeze clone", e, string(msg))
		}
		x := b4OpenMaint(t, root)
		r, e := x.reachabilityScan(false, nil)
		mustOK(t, e)
		before[arm], inBlocks[arm] = ma4306PackProof(t, x)
		opts := stock
		opts.DryRun = false
		ma4306Scratch = arm == 1
		ma4306Calls = 0
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		now := time.Now()
		res, e := x.repack(&r, opts)
		mustOK(t, e)
		ns := time.Since(now).Nanoseconds()
		runtime.ReadMemStats(&m1)
		if res.PacksWritten == 0 || res.PacksDeleted == 0 || res.BenefitProbeBytes == 0 || arm == 1 && ma4306Calls == 0 {
			t.Fatal("whole apply did not exercise complete policy", arm, res, ma4306Calls)
		}
		results[arm] = res
		t.Logf("MA4306 apply arm=%d calls=%d probe=%d written=%d reclaimed=%d ns=%d alloc=%d", arm, ma4306Calls, res.BenefitProbeBytes, res.BytesWritten, res.BytesReclaimed, ns, m1.TotalAlloc-m0.TotalAlloc)
		mustOK(t, x.Close())
		x = b4OpenMaint(t, root)
		read := gf2SignedReader(t, &authLab{t: t, dir: root, s: x})
		for k, o := range objects {
			for off, want := range o.probes {
				if !bytes.Equal(read(k, off, len(want)), want) {
					t.Fatal("signed probe drift", k, off)
				}
			}
			if got := read(k, 0, 0); len(got) != o.n || sha256.Sum256(got) != o.hash {
				t.Fatal("signed whole drift", k)
			}
		}
		after[arm], outBlocks[arm] = ma4306PackProof(t, x)
		t.Logf("MA4306 ext4 arm=%d before=%d after=%d delta=%d", arm, inBlocks[arm], outBlocks[arm], inBlocks[arm]-outBlocks[arm])
		mustOK(t, x.Close())
	}
	if !reflect.DeepEqual(results[0], results[1]) || !slices.Equal(before[0], before[1]) || !slices.Equal(after[0], after[1]) {
		t.Fatal("actual apply or identified pack bytes differ", results, before, after)
	}

	t.Log("MA4306 exact apply and signed bytes on both arms")
}
