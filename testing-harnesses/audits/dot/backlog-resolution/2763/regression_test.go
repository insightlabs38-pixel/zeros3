package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"sort"
	"testing"
	"time"
)

func TestBacklogPresetKeep2763(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	git, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3820/tmp/full.pack")
	must(e)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	originals := map[[32]byte][]byte{}
	var batch []compactCandidate
	for i := 0; i < 1024; i++ {
		v := src[i*1024 : (i+1)*1024]
		sum := sha256.Sum256(v)
		if _, ok := originals[sum]; !ok {
			originals[sum] = v
			batch = append(batch, compactCandidate{sum: sum, size: int64(len(v))})
		}
	}
	for i := 0; i < 8; i++ {
		v := git[(i+1)*32768 : (i+2)*32768]
		sum := sha256.Sum256(v)
		if _, ok := originals[sum]; !ok {
			originals[sum] = v
			batch = append(batch, compactCandidate{sum: sum, size: int64(len(v))})
		}
	}
	read := func(sum [32]byte) ([]byte, error) {
		v := originals[sum]
		if v == nil {
			return nil, fmt.Errorf("missing actual data")
		}
		return v, nil
	}
	path, ent, e := s.stagePack(tierWarm, batch, read, nil, newBlockCompressor(true, 0))
	must(e)
	info, e := s.publishPack(tierWarm, path, ent)
	must(e)
	t.Logf("actual initial id=%s size=%d records=%d", info.id, info.size, len(ent))
	for i, c := range batch {
		v := originals[c.sum]
		md := md5.Sum(v)
		m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(c.sum[:]), Length: int64(len(v))}}, int64(len(v)), c.sum, hex.EncodeToString(md[:]), "application/octet-stream", nil)
		_, _, e = s.publish(publicationIntent{bucket: "fixture", key: fmt.Sprintf("source/%04d", i), man: m})
		must(e)
	}
	s.sealSegments()
	must(s.Close())
	inspect := func(stage string) []string {
		s, e := OpenStore(root)
		must(e)
		defer s.Close()
		var ids []string
		for _, p := range s.packSnap().packs {
			if p.tier != tierWarm || p.open {
				continue
			}
			info, es, e := verifyPackFile(p.path)
			must(e)
			presets, raw, ref := 0, 0, 0
			for _, x := range es {
				if x.codec == packCodecPreset {
					presets++
				}
				if x.codec == packCodecRaw {
					raw++
				}
				if isRelRecord(x.codec) {
					ref++
				}
			}
			ids = append(ids, info.id)
			t.Logf("actual %s warm id=%s stored=%d rows=%d preset=%d raw=%d ref=%d", stage, info.id, info.size, len(es), presets, raw, ref)
		}
		sort.Strings(ids)
		for i, c := range batch {
			_, v, e := s.GetObject("fixture", fmt.Sprintf("source/%04d", i))
			must(e)
			if !bytes.Equal(v, originals[c.sum]) {
				t.Fatal("exact current", i)
			}
		}
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		return ids
	}
	before := inspect("initial")
	for i, keep := range []bool{false, true, false, true} {
		at := time.Now()
		r, e := repackStore(root, repackOptions{Tier: "warm", TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, KeepUnchanged: keep, Layout: layoutLocality})
		must(e)
		if !r.LiveSetOK {
			t.Fatal(r.Issues)
		}
		if keep {
			if r.PacksKeptUnchanged < 1 || r.BytesWritten != 0 || r.PreflightReadBytes <= 0 {
				t.Fatal("identical context pack should be fully proved and kept", r)
			}
		} else if r.BytesWritten == 0 {
			t.Fatal("ordinary explicit reencode control did not stage")
		}
		t.Logf("actual round=%d keep=%v elapsed=%s receipt=%+v", i, keep, time.Since(at), r)
		after := inspect(fmt.Sprintf("round%d", i))
		t.Logf("actual round=%d same warm pack IDs=%v", i, fmt.Sprint(before) == fmt.Sprint(after))
		before = after
	}
	// Changed planned batch cannot be kept solely because the old data were valid.
	changed, e := repackStore(root, repackOptions{Tier: "warm", TargetBytes: 256 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, KeepUnchanged: true, Layout: layoutLocality})
	must(e)
	if !changed.LiveSetOK || changed.BytesWritten == 0 {
		t.Fatal("changed batch must use ordinary native stage", changed)
	}
	after := inspect("changed batch")
	if fmt.Sprint(before) == fmt.Sprint(after) {
		t.Fatal("expected distinct replacement layout")
	}
	t.Logf("actual changed layout writes=%d kept=%d", changed.BytesWritten, changed.PacksKeptUnchanged)
}
