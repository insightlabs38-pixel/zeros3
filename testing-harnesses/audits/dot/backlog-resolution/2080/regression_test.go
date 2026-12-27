package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeOffloadWitness2061(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	remote, e := OpenStore(t.TempDir())
	must(e)
	defer remote.Close()
	must(remote.CreateBucket("remote-packs"))
	cred := Credentials{AccessKeyID: "LOCAL2050", SecretAccessKey: "OwnedHintRelocationReference"}
	server := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer server.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	t.Setenv("ZEROS3_REMOTE_DISK_CACHE_MIB", "0")
	oldHold, oldDisk := remoteBundleHold, remoteDiskCacheBytes
	remoteBundleHold = 0
	remoteDiskCacheBytes = 0
	defer func() { remoteBundleHold = oldHold; remoteDiskCacheBytes = oldDisk }()
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("actual"))
	raw, e := os.ReadFile("/tmp/zs-base215/zeros3.go")
	must(e)
	body := raw[:2<<20]
	obj, e := s.PutObject("actual", "payload", body, "application/octet-stream", nil)
	must(e)
	man, e := s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
	must(e)
	meta, _, e := s.loadManifestBytesV(obj.manifestUUID, obj.manifestSHA256, nil)
	must(e)
	if sha256.Sum256(meta) != obj.manifestSHA256 {
		t.Fatal("exact native manifest")
	}
	s.sealSegments()
	must(s.Close())
	_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	must(e)
	must(RemoteInit(root, remoteConfig{Endpoint: server.URL, Bucket: "remote-packs", Prefix: "hint2050", Region: "us-east-1"}))
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	st := s.packSnap()
	loc, ok := st.lookup(obj.manifestSHA256)
	if !ok {
		// Native manifest is loose on some current defaults; publish a real mixed
		// verified cold pack containing its exact bytes and one actual live chunk.
		if len(man.Chunks) == 0 {
			t.Fatal("real payload chunks")
		}
		id, e := decodeHexSHA256(man.Chunks[0].SHA256)
		must(e)
		v, e := s.casRead(id)
		must(e)
		p, e := s.newPackBuilder(tierCold, nil, 2)
		must(e)
		p.Add(obj.manifestSHA256, meta)
		p.Add(id, v)
		path, entries, e := p.Finish()
		must(e)
		_, e = s.publishPack(tierCold, path, entries)
		must(e)
		st = s.packSnap()
		loc, ok = st.lookup(obj.manifestSHA256)
	}
	if !ok || loc.tier != tierCold {
		t.Fatal("actual cold packed manifest")
	}
	target := st.packs[loc.pack]
	if target.open {
		t.Fatal("sealed actual target")
	}
	var livePayload int
	for _, c := range man.Chunks {
		id, e := decodeHexSHA256(c.SHA256)
		must(e)
		if l, ok := st.lookup(id); ok && l.pack == loc.pack {
			livePayload++
		}
	}
	t.Logf("actual target=%s manifest=%x live-primary-payloads=%d records=%d", target.id, obj.manifestSHA256[:8], livePayload, target.records)
	opt := DefaultRemoteOffloadOptions()
	opt.online = true
	opt.Apply = false
	opt.IDs = []string{target.id}
	initial, e := s.remoteOffload(opt)
	must(e)
	if initial.KeptMetadata != 1 || !s.offloadKept[target.id] || s.offloadKeptEpoch != s.offloadRootsEpoch.Load() {
		t.Fatal("actual kept metadata hint", initial)
	}
	epoch := s.offloadRootsEpoch.Load()
	if s.offloadKeptWitness[target.id] != obj.manifestSHA256 || !s.offloadHintStillPlaced(s.packSnap(), target.id) {
		t.Fatal("native stable witness")
	}
	// Ordinary unrelated exact hot copy must not invalidate this witness.
	dataID, e := decodeHexSHA256(man.Chunks[0].SHA256)
	must(e)
	payload, e := s.casRead(dataID)
	must(e)
	other, e := s.newPackBuilder(tierHot, nil, 1)
	must(e)
	other.Add(dataID, payload)
	opath, oentries, e := other.Finish()
	must(e)
	_, e = s.publishPack(tierHot, opath, oentries)
	must(e)
	if s.offloadRootsEpoch.Load() != epoch || !s.offloadHintStillPlaced(s.packSnap(), target.id) {
		t.Fatal("ordinary hot publication invalidated unrelated witness")
	}
	begin := time.Now()
	for i := 0; i < 100000; i++ {
		if !s.offloadHintStillPlaced(s.packSnap(), target.id) {
			t.Fatal("stable witness")
		}
	}
	t.Logf("actual stable 100000 witness checks wall=%v", time.Since(begin))
	// No root removal: publish an exact hot copy of only the live manifest.
	p, e := s.newPackBuilder(tierHot, nil, 1)
	must(e)
	p.Add(obj.manifestSHA256, meta)
	path, entries, e := p.Finish()
	must(e)
	hot, e := s.publishPack(tierHot, path, entries)
	must(e)
	st = s.packSnap()
	now, ok := st.lookup(obj.manifestSHA256)
	if !ok || now.tier != tierHot {
		t.Fatal("actual relocated primary")
	}
	same := false
	for _, v := range st.packs {
		if v.id == target.id && v.tier == tierCold && v.path == target.path {
			same = true
		}
	}
	if !same {
		t.Fatal("original cold pack identity changed")
	}
	stale := s.offloadKeptEpoch == s.offloadRootsEpoch.Load() && s.offloadKept[target.id]
	if !stale || s.offloadHintStillPlaced(st, target.id) {
		t.Fatal("relocated witness still suppresses scheduling")
	}
	due, _ := s.offloadCandidates()
	if !due {
		t.Fatal("native full scan not due")
	}
	fresh, e := s.remoteOffload(opt)
	must(e)
	t.Logf("actual old cold=%s exact hot=%s epoch-before=%d epoch-after=%d cached-suppresses=%t fresh-kept=%d fresh-candidates=%d", target.id, hot.id, epoch, s.offloadRootsEpoch.Load(), stale, fresh.KeptMetadata, fresh.Packs)
	if fresh.KeptMetadata != 0 || fresh.Packs != 1 || s.offloadKept[target.id] {
		t.Fatal("fresh verified scan disagrees with actual relocated primary", fresh)
	}
	// Existing authorization remains fully checked, even if advisory scheduling
	// was stale before the fresh scan.
	opt.Apply = true
	opt.online = false
	final, e := s.remoteOffload(opt)
	must(e)
	if final.Packs != 1 {
		t.Fatal("actual verified offload", final)
	}
	_, v, e := s.GetObject("actual", "payload")
	must(e)
	if !bytes.Equal(v, body) {
		t.Fatal("live original exact after actual cold offload")
	}
	vr, e := s.Verify(true)
	must(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}

type file2068 struct{ File, Path, Blob, SHA256 string }

func cpu2068() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogMetadataWitnessScale2068(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	paths, e := filepath.Glob("/tmp/zs-resume/studies/2042/data/*/manifest.json")
	must(e)
	sort.Strings(paths)
	var fs []file2068
	for _, path := range paths {
		b, e := os.ReadFile(path)
		must(e)
		var m struct{ Parent, Target struct{ Files []file2068 } }
		must(json.Unmarshal(b, &m))
		fs = append(fs, m.Parent.Files...)
		fs = append(fs, m.Target.Files...)
	}
	if len(fs) != 1070 {
		t.Fatal("actual pinned original file inventory", len(fs))
	}
	for _, count := range []int{512, 1070} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			rootDir := t.TempDir()
			s, e := OpenStore(rootDir)
			must(e)
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			must(s.CreateBucket("actual"))
			metas := map[[32]byte][]byte{}
			var order [][32]byte
			for i, f := range fs[:count] {
				body, e := os.ReadFile(f.File)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(body)) != f.SHA256 {
					t.Fatal("actual original file")
				}
				o, e := s.PutObject("actual", fmt.Sprintf("source-%04d", i), body, "application/octet-stream", nil)
				must(e)
				m, _, e := s.loadManifestBytesV(o.manifestUUID, o.manifestSHA256, nil)
				must(e)
				if sha256.Sum256(m) != o.manifestSHA256 {
					t.Fatal("actual native metadata")
				}
				if _, ok := metas[o.manifestSHA256]; !ok {
					order = append(order, o.manifestSHA256)
					metas[o.manifestSHA256] = bytes.Clone(m)
				}
			}
			// Native ordinary PutObject may already pack metadata hot.
			// Move actual sealed source packs to cold first, as in 2061;
			// only add exact cold copies for metadata not yet located.
			s.sealSegments()
			must(s.Close())
			s = nil
			_, e = tierMove(rootDir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			must(e)
			s, e = OpenStore(rootDir)
			must(e)
			var absent [][32]byte
			for _, id := range order {
				if _, ok := s.packSnap().lookup(id); !ok {
					absent = append(absent, id)
				}
			}
			for start := 0; start < len(absent); start += 64 {
				end := min(start+64, len(absent))
				p, e := s.newPackBuilder(tierCold, nil, end-start)
				must(e)
				for _, id := range absent[start:end] {
					p.Add(id, metas[id])
				}
				path, entries, e := p.Finish()
				must(e)
				_, e = s.publishPack(tierCold, path, entries)
				must(e)
			}
			st := s.packSnap()
			cold := 0
			for _, id := range order {
				loc, ok := st.lookup(id)
				if ok && loc.tier == tierCold {
					cold++
				}
			}
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			if !rr.OK() {
				t.Fatal("actual native live scan")
			}
			live := rr.liveSet()
			stock := packUsagesForState(st, live)
			witnesses := func() ([]packUsage, map[string][32]byte) {
				m := map[string][32]byte{}
				got := packUsagesForStateObserved(st, live, func(p packInfo, id [32]byte) {
					if p.tier == tierCold {
						if _, ok := m[p.id]; !ok {
							m[p.id] = id
						}
					}
				})
				return got, m
			}
			got, w := witnesses()
			if !reflect.DeepEqual(stock, got) {
				t.Fatal("exact pack totals")
			}
			var kept, metadata int
			chosen := ""
			for _, u := range stock {
				if u.tier == tierCold && u.LiveManifestRecords > 0 {
					kept++
					metadata += u.LiveManifestRecords
					if _, ok := w[u.ID]; !ok {
						t.Fatal("missing witness")
					}
					if u.LiveManifestRecords >= 2 {
						chosen = u.ID
					}
				}
			}
			if cold == 0 || kept != len(w) || metadata != cold || chosen == "" {
				t.Fatal("actual witness geometry", kept, len(w), metadata, cold)
			}
			t.Logf("actual roots=%d unique-cold-metadata=%d kept-packs=%d", count, cold, kept)
			for pair := 0; pair < 6; pair++ {
				for k := 0; k < 2; k++ {
					arm := (pair + k) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, now := cpu2068(), time.Now()
					for j := 0; j < 8; j++ {
						if arm == 0 {
							if v := packUsagesForState(st, live); len(v) != len(stock) {
								t.Fatal("stock count")
							}
						} else {
							v, m := witnesses()
							if len(v) != len(stock) || len(m) != len(w) {
								t.Fatal("observed count")
							}
						}
					}
					runtime.ReadMemStats(&b)
					t.Logf("actual roots=%d pair=%d arm=%d cpu=%d wall=%d alloc=%d", count, pair, arm, cpu2068()-cpu, time.Since(now).Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
			s.offloadKeptWitness = w
			id := w[chosen]
			if !s.offloadHintStillPlaced(st, chosen) {
				t.Fatal("stable cold witness")
			}
			p, e := s.newPackBuilder(tierHot, nil, 1)
			must(e)
			p.Add(id, metas[id])
			path, entries, e := p.Finish()
			must(e)
			_, e = s.publishPack(tierHot, path, entries)
			must(e)
			st = s.packSnap()
			if s.offloadHintStillPlaced(st, chosen) {
				t.Fatal("old witness still kept")
			}
			got, newW := witnesses()
			if newW[chosen] == id || newW[chosen] == ([32]byte{}) {
				t.Fatal("fresh alternate witness missing")
			}
			left := 0
			for _, u := range got {
				if u.ID == chosen {
					left = u.LiveManifestRecords
				}
			}
			if left == 0 {
				t.Fatal("fresh metadata keep lost")
			}
			s.offloadKeptWitness = newW
			if !s.offloadHintStillPlaced(st, chosen) {
				t.Fatal("alternate native witness not kept")
			}
			for _, i := range []int{0, count / 2, count - 1} {
				_, body, e := s.GetObject("actual", fmt.Sprintf("source-%04d", i))
				must(e)
				want, e := os.ReadFile(fs[i].File)
				must(e)
				if !bytes.Equal(body, want) {
					t.Fatal("actual native original body")
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual roots=%d old-witness-moved=true remaining-metadata=%d alternate-kept=true", count, left)
		})
	}
}
