package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeRecallLifecycle789(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_789_ROOT")
	paths := []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"}
	var bodies [][]byte
	for _, p := range paths {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil || len(b) < 4<<20 {
			t.Fatal(e)
		}
		bodies = append(bodies, b[:4<<20])
	}
	oldMem, oldDisk := remoteCacheBytes, remoteDiskCacheBytes
	remoteCacheBytes = 32 << 20
	remoteDiskCacheBytes = 0
	defer func() { remoteCacheBytes, remoteDiskCacheBytes = oldMem, oldDisk }()
	for _, corrupt := range []bool{false, true} {
		t.Run(fmt.Sprint(corrupt), func(t *testing.T) {
			dst, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer dst.Close()
			if e = dst.CreateBucket("remote-packs"); e != nil {
				t.Fatal(e)
			}
			creds := Credentials{AccessKeyID: "AKIAZEROLOCAL789LIFE", SecretAccessKey: "ZeroS3LocalOnly789LifecycleTest"}
			t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
			t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
			h := NewServer(dst, creds, "us-east-1")
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					time.Sleep(2 * time.Millisecond)
				}
				h.ServeHTTP(w, r)
			}))
			defer ts.Close()
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i, b := range bodies {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprint(i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			if e = RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Region: "us-east-1"}); e != nil {
				t.Fatal(e)
			}
			if rep, e := RemoteManage(dir, RemoteManageOptions{Init: true, Apply: true}); e != nil || rep.Role != remoteRoleOwner {
				t.Fatal("owned fixture", e, rep)
			}
			if _, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
				t.Fatal(e)
			}
			if _, e = repackStore(dir, repackOptions{Tier: "cold", TargetBytes: 4 << 20, MaxLivePercent: 100, Compress: false, Recompress: false}); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			op := DefaultRemoteOffloadOptions()
			op.Apply = true
			if rep, e := s.remoteOffload(op); e != nil || rep.Objects == 0 {
				t.Fatal("actual offload", e, rep)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			rs, e := remoteStoreFor(dir)
			if e != nil {
				t.Fatal(e)
			}
			sides := map[string][]remoteSidecar{}
			for _, p := range s.packSnap().packs {
				if b := remoteBodyAt(p.path); b != nil {
					sides[b.side.Key] = append(sides[b.side.Key], b.side)
				}
			}
			if len(sides) == 0 {
				t.Fatal("no remote sidecar")
			}
			changed := false
			var corruptID string
			var corruptBodyBytes int64
			var seeded int64
			for key, ss := range sides {
				side := ss[0]
				raw := make([]byte, side.ObjectSize)
				if e = rs.getInto(t.Context(), key, side.ObjectSize, 0, [][]byte{raw}, nil); e != nil {
					t.Fatal(e)
				}
				h := sha256.Sum256(raw)
				if hex.EncodeToString(h[:]) != side.ObjectSHA256 {
					t.Fatal("object proof before warm seed")
				}
				if corrupt && !changed {
					for _, m := range ss {
						lo := m.Offset + packHeaderSize
						hi := m.Offset + m.IndexOffset
						for page := (lo + remotePageBytes - 1) / remotePageBytes; page*remotePageBytes < hi; page++ {
							at := page * remotePageBytes
							if page%40 >= 8 && at+remotePageBytes <= hi {
								raw[at+17] ^= 1
								corruptID = m.ID
								corruptBodyBytes = m.IndexOffset - packHeaderSize
								changed = true
								break
							}
						}
						if changed {
							break
						}
					}
				}
				seeded += seed789(rs, key, raw, "islands")
			}
			if corrupt && !changed {
				t.Fatal("expected corrupted cached body page")
			}
			rs.link.mu.Lock()
			rs.link.rtt = .002
			rs.link.bw = 50e6
			rs.link.mu.Unlock()
			before := rs.snapshot()
			now := time.Now()
			var corruptedRecall RemoteRecallReport
			if corrupt {
				corruptedRecall, e = s.remoteRecall([]string{corruptID}, true)
				if e != nil || corruptedRecall.Packs != 1 {
					t.Fatal("corrupt cache recall", e, corruptedRecall)
				}
				used := rs.snapshot().GetBytes - before.GetBytes
				if used <= corruptBodyBytes {
					t.Fatal("expected full-proof retry beyond remote body bytes", used, corruptBodyBytes)
				}
				if e = s.reloadPacks(); e != nil {
					t.Fatal(e)
				}
			}
			rep, e := s.remoteRecall(nil, true)
			rep.Packs += corruptedRecall.Packs
			rep.Bytes += corruptedRecall.Bytes
			elapsed := time.Since(now)
			after := rs.snapshot()
			if e != nil || rep.Packs == 0 {
				t.Fatal("actual verified recall", e, rep)
			}
			if e = s.reloadPacks(); e != nil {
				t.Fatal("reload recalled native pack registry", e)
			}
			if s.remoteStatus().RemotePacks != 0 {
				t.Fatal("expected all local after recall")
			}
			for i, want := range bodies {
				ent, e := s.lookupObject("b", fmt.Sprint(i))
				if e != nil {
					t.Fatal(e)
				}
				m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				rd := s.newAuthObjAt(m)
				h := sha256.New()
				_, e = io.Copy(h, io.NewSectionReader(rd, 0, m.TotalLength))
				rd.close()
				if e != nil || !bytes.Equal(h.Sum(nil), sum789(want)) {
					t.Fatal("recalled exact", e)
				}
			}
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("native recall deep", e, vr.Issues)
			}
			t.Logf("native789 lifecycle corrupt=%t packs=%d size=%d seeded=%d get_bytes=%d gets=%d wall=%s", corrupt, rep.Packs, rep.Bytes, seeded, after.GetBytes-before.GetBytes, after.Gets-before.Gets, elapsed)
		})
	}
}
func sum789(b []byte) []byte { s := sha256.Sum256(b); return s[:] }
