package main

import (
	"bytes"
	"math/rand"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestBacklogRemote265NativeRange(t *testing.T) {
	oldDisk := remoteDiskCacheBytes
	remoteDiskCacheBytes = 0
	defer func() { remoteDiskCacheBytes = oldDisk }()
	// Keep a genuinely local, owned endpoint; no external services.
	dst, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer dst.Close()
	if e = dst.CreateBucket("remote-packs"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "AKIAZEROLOCAL265TEST", SecretAccessKey: "ZeroS3LocalOnly265FixtureTesting"}
	ts := httptest.NewServer(NewServer(dst, creds, "us-east-1"))
	defer ts.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	bodies := map[string][]byte{}
	for i := 0; i < 4; i++ {
		start := i * 333333
		body := bytes.Clone(raw[start : start+1200000])
		key := string(rune('a' + i))
		bodies[key] = body
		if _, e = seal199Put(s, "b", key, body, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
		t.Fatal(e)
	}
	if e = RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Region: "us-east-1"}); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	if _, e = s.remoteOffload(opt); e != nil {
		t.Fatal(e)
	}
	indexed, compact := 0, 0
	var expectedCharge int64
	remoteReadIndexes.Lock()
	oldM, oldOrder, oldUsed := remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used
	remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0
	remoteReadIndexes.Unlock()
	defer func() {
		remoteReadIndexes.Lock()
		defer remoteReadIndexes.Unlock()
		remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = oldM, oldOrder, oldUsed
	}()
	for _, p := range s.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil && b.side.ReadIndexBytes > 0 {
			x := b.readIndex(p.path)
			if x == nil {
				t.Fatal("actual compact native index")
			}
			indexed++
			if x.compact != nil {
				compact++
			}
			expectedCharge += x.cacheBytes()
		}
	}
	if indexed == 0 || compact == 0 {
		t.Fatal("no actual native offloaded index")
	}
	remoteReadIndexes.Lock()
	charge := remoteReadIndexes.used
	remoteReadIndexes.Unlock()
	if charge != expectedCharge {
		t.Fatal("actual cache charge", charge, expectedCharge)
	}
	var wg sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := rand.New(rand.NewSource(int64(265 + worker)))
			for key, body := range bodies {
				for i := range 8 {
					_ = i
					off := r.Int63n(int64(len(body)) - 4096)
					_, sm, e := s.headServed("b", key)
					if e != nil {
						t.Error(e)
						return
					}
					got, e := s.readServedRange(sm, off, off+4096)
					if e != nil || !bytes.Equal(got, body[off:off+4096]) {
						t.Errorf("native remote source range %v", e)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	for key, body := range bodies {
		ent, sm, e := s.headServed("b", key)
		if e != nil {
			t.Fatal(e)
		}
		got, e := s.readServedRange(sm, 0, ent.size)
		if e != nil || !bytes.Equal(got, body) {
			t.Fatal("whole native", e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
	t.Logf("actual native indexed=%d compact=%d cache_bytes=%d", indexed, compact, charge)
}
