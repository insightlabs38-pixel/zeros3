package main

import (
	"bytes"
	"crypto/sha256"
	"net/http/httptest"
	"os"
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
