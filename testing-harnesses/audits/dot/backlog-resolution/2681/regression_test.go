package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogMultiDictionaryCold2681(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	goRaw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	var py bytes.Buffer
	must(filepath.WalkDir("/opt/codex/runtimes/codex-primary-runtime/dependencies/python/lib/python3.12", func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if py.Len() > 3<<20 {
			return filepath.SkipAll
		}
		if d.Type().IsRegular() && filepath.Ext(p) == ".py" {
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			py.Write(b)
		}
		return nil
	}))
	if py.Len() < 2<<20 {
		t.Fatal("actual Python corpus")
	}
	raws := [][]byte{goRaw, py.Bytes()}
	const n = 12
	const size = 128 << 10
	type item struct {
		k    string
		data []byte
		sum  [32]byte
	}
	var families [][]item
	var dicts []*packDict
	for f, raw := range raws {
		var items []item
		var candidates []compactCandidate
		for j := 0; j < n; j++ {
			at := j * size
			v := raw[at : at+size]
			sum := sha256.Sum256(v)
			items = append(items, item{fmt.Sprintf("family%d/%02d", f, j), v, sum})
			candidates = append(candidates, compactCandidate{sum: sum})
		}
		d := newNativeDict(raw[:32<<10], candidates)
		if d == nil {
			t.Fatal("actual explicit dictionary absent", f)
		}
		dicts = append(dicts, d)
		families = append(families, items)
	}
	if dicts[0].sha == dicts[1].sha {
		t.Fatal("dictionary identities equal")
	}
	publish := func(s *Store, items []item) {
		for _, it := range items {
			md := md5.Sum(it.data)
			m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(it.sum[:]), Length: int64(len(it.data))}}, int64(len(it.data)), it.sum, hex.EncodeToString(md[:]), "application/octet-stream", nil)
			_, _, e := s.publish(publicationIntent{bucket: "fixture", key: it.k, man: m})
			must(e)
		}
	}
	type nativeRecord struct {
		entry   packEntry
		payload []byte
	}
	var records []nativeRecord
	var separateBytes, sepAlloc int64
	sepRoot := t.TempDir()
	s, e := OpenStore(sepRoot)
	must(e)
	must(s.CreateBucket("fixture"))
	for i, items := range families {
		d := dicts[i]
		comp := newPackCompressor()
		comp.native, comp.blockLog, comp.blk = true, 16, d
		b, e := s.newPackBuilder(tierCold, nil, len(items)+2)
		must(e)
		b.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
		native := 0
		for _, it := range items {
			payload, ok := comp.encodeNative(it.data)
			if ok {
				b.addEncoded(it.sum, len(it.data), payload, packCodecNative)
				native++
			} else {
				b.addEncoded(it.sum, len(it.data), it.data, packCodecRaw)
			}
		}
		if native == 0 {
			t.Fatal("no actual native context-coded records", i)
		}
		cp := append([]byte(nativeDictCopyMagic), d.stream...)
		b.addEncoded(d.copySHA, len(nativeDictCopyMagic)+len(d.data), cp, packCodecNativeDict)
		path, entries, e := b.Finish()
		must(e)
		_, _, e = verifyPackFile(path)
		must(e)
		f, e := os.Open(path)
		must(e)
		fi, e := f.Stat()
		must(e)
		separateBytes += fi.Size()
		sepAlloc += allocatedBytes(path)
		for _, entry := range entries {
			payload := make([]byte, entry.stored)
			_, e = f.ReadAt(payload, int64(entry.off))
			must(e)
			records = append(records, nativeRecord{entry, payload})
		}
		must(f.Close())
		_, e = s.publishPack(tierCold, path, entries)
		must(e)
		publish(s, items)
		t.Logf("separate actual family=%d dictionary=%x native data records=%d", i, d.sha, native)
	}
	check := func(store *Store, remaining func(item) bool) {
		t.Helper()
		for _, items := range families {
			for _, it := range items {
				if !remaining(it) {
					continue
				}
				_, v, e := store.GetObject("fixture", it.k)
				must(e)
				if !bytes.Equal(v, it.data) {
					t.Fatal("exact actual object", it.k)
				}
			}
		}
		v, e := store.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	all := func(item) bool { return true }
	check(s, all)
	must(s.Close())
	root := t.TempDir()
	s, e = OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	b, e := s.newPackBuilder(tierCold, nil, len(records))
	must(e)
	for _, rec := range records {
		b.addEncoded(rec.entry.sha, int(rec.entry.logical), rec.payload, rec.entry.codec)
	}
	path, entries, e := b.Finish()
	must(e)
	info, verified, e := verifyPackFile(path)
	must(e)
	if info.dicts != 4 || len(verified) != len(records) {
		t.Fatal("existing-format multi-context layout", info.dicts, len(verified))
	}
	liveMap := make(map[string]bool)
	payloads := make(map[[32]byte][]byte)
	for _, items := range families {
		for _, it := range items {
			liveMap[hex.EncodeToString(it.sum[:])] = true
			payloads[it.sum] = it.data
		}
	}
	cc := newColdCarry([]packUsage{{idx: 0, tier: tierCold}}, map[int32][]packEntry{0: entries}, map[int32]string{0: path}, liveSetFromMap(liveMap), nil, true, false)
	defer cc.close()
	classified := 0
	for f, items := range families {
		var group []compactCandidate
		matches := 0
		for _, it := range items {
			r, ok := cc.recs[it.sum]
			if !ok {
				t.Fatal("actual carrier omitted", it.k)
			}
			if r.dict == dicts[f].sha {
				matches++
			}
			group = append(group, compactCandidate{sum: it.sum, size: int64(len(it.data))})
		}
		classified += matches
		chosen, ok := cc.keepDict(group, func(sum [32]byte) ([]byte, error) {
			v, ok := payloads[sum]
			if !ok {
				return nil, fmt.Errorf("missing fixture")
			}
			return v, nil
		})
		kept := ok && chosen != nil && chosen.sha == dicts[f].sha
		transported := 0
		if kept {
			for _, it := range items {
				_, n, codec, ok := cc.transport(it.sum, chosen, 16)
				if ok && n == len(it.data) && codec == packCodecNative {
					transported++
				}
			}
		}
		if !kept || transported != len(items) {
			t.Fatal("exact context transport", f, kept, transported)
		}
		t.Logf("actual family=%d classified=%d/%d keep exact own dictionary=%t transported=%d", f, matches, len(items), kept, transported)
	}
	t.Logf("actual native combined carrier classified=%d/24 contexts=%d", classified, len(cc.dicts))
	if classified != 24 || len(cc.dicts) != 2 {
		t.Fatal("exact native context classification", classified, len(cc.dicts))
	}

	cc.close()
	cc.files = nil
	combinedAlloc := allocatedBytes(path)
	combinedSize := info.size
	_, e = s.publishPack(tierCold, path, entries)
	must(e)
	for _, items := range families {
		publish(s, items)
	}
	check(s, all)
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	check(s, all)
	must(s.Close())
	t.Logf("actual two-dictionary existing native pack separate bytes=%d alloc=%d combined bytes=%d alloc=%d exact all24 records and4 dictionary copies", separateBytes, sepAlloc, combinedSize, combinedAlloc)
	// Test synthetic existing remote stub path; no real external endpoint.
	remote, e := OpenStore(t.TempDir())
	must(e)
	defer remote.Close()
	must(remote.CreateBucket("remote-packs"))
	cred := Credentials{AccessKeyID: "LOCAL2681", SecretAccessKey: "OwnedMultiDictFixture"}
	srv := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer srv.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	must(RemoteInit(root, remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Prefix: "multiple-dicts", Region: "us-east-1"}))
	_, e = RemoteManage(root, RemoteManageOptions{Init: true, Apply: true, ConfirmNoCopies: true})
	must(e)
	s, e = openStoreWith(root, true, nsCheckpointDefault(), true)
	must(e)
	for _, p := range s.packSnap().packs {
		if p.tier == tierCold {
			at := time.Now().Add(-64 * time.Hour)
			must(os.Chtimes(p.path, at, at))
		}
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	opt.online = true
	off, e := s.remoteOffload(opt)
	must(e)
	if off.Packs != 1 {
		t.Fatal(off)
	}
	check(s, all)
	rr, e := s.remoteRecall(nil, true)
	must(e)
	if rr.Packs != 1 {
		t.Fatal(rr)
	}
	check(s, all)
	// Remove selected local current objects and prune only fixture history.
	for _, items := range families {
		for j, it := range items {
			if j%2 == 0 {
				must(s.DeleteObject("fixture", it.k))
			}
		}
	}
	keep := 0
	p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
	must(e)
	must(s.ApplyHistoryPrune(&p))
	s.sealSegments()
	must(s.Close())
	_, e = gcCollect(root, true)
	must(e)
	rp, e := repackStore(root, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 95, Compress: true, KeepUnchanged: true, MinBenefit: .01, Layout: layoutLocality})
	must(e)
	if !rp.LiveSetOK {
		t.Fatal(rp.Issues)
	}
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	retained := map[string]bool{}
	for _, items := range families {
		for j, it := range items {
			retained[it.k] = j%2 == 1
		}
	}
	check(s, func(it item) bool { return retained[it.k] })
	t.Logf("actual native remote pack offloaded/recalled=%d/%d, post-prune maintenance packs rewritten=%d; remaining12 exact and deep", off.Packs, rr.Packs, rp.PacksRewritten)
}
