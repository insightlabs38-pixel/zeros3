package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func allocTree2056(path string) int64 {
	var n int64
	_ = filepath.WalkDir(path, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return nil
		}
		if d.Type().IsRegular() {
			if f, e := d.Info(); e == nil {
				if s, ok := f.Sys().(*syscall.Stat_t); ok {
					n += s.Blocks * 512
				}
			}
		}
		return nil
	})
	return n
}
func TestBacklogActualCohortFiniteWork2056(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base215/zeros3.go")
	must(e)
	remote, e := OpenStore(t.TempDir())
	must(e)
	defer remote.Close()
	must(remote.CreateBucket("remote-packs"))
	cred := Credentials{AccessKeyID: "LOCAL2056", SecretAccessKey: "OwnedFiniteCohortReference"}
	server := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer server.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	t.Setenv("ZEROS3_REMOTE_DISK_CACHE_MIB", "0")
	oldDisk := remoteDiskCacheBytes
	remoteDiskCacheBytes = 0
	defer func() { remoteDiskCacheBytes = oldDisk }()
	for _, capPacks := range []int{2, 4} {
		t.Run(fmt.Sprint(capPacks), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			must(e)
			must(s.CreateBucket("actual"))
			must(s.Close())
			s = nil
			must(RemoteInit(root, remoteConfig{Endpoint: server.URL, Bucket: "remote-packs", Prefix: fmt.Sprintf("cohort2056-%d", capPacks), Region: "us-east-1"}))
			_, e = RemoteManage(root, RemoteManageOptions{Init: true, Apply: true, ConfirmNoCopies: true})
			must(e)
			reopen := func() { s, e = openStoreWith(root, true, nsCheckpointDefault(), true); must(e) }
			closeS := func() { must(s.Close()); s = nil }
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			reopen()
			original := map[string]int64{}
			bodies := map[string][]byte{}
			packWave := map[string]int{}
			makeWave := func(wave int, age time.Duration) {
				for p := 0; p < 4; p++ {
					builder, e := s.newPackBuilder(tierCold, nil, 8)
					must(e)
					var ids [][32]byte
					for j := 0; j < 8; j++ {
						i := (wave*4+p)*8 + j
						v := raw[i*6144 : (i+1)*6144]
						id := sha256.Sum256(v)
						builder.Add(id, v)
						ids = append(ids, id)
						bodies[fmt.Sprintf("g%d/p%d/k%d", wave, p, j)] = v
					}
					path, entries, e := builder.Finish()
					must(e)
					info, e := s.publishPack(tierCold, path, entries)
					must(e)
					packWave[info.id] = wave
					for _, q := range s.packSnap().packs {
						if q.id == info.id && q.tier == tierCold {
							at := time.Now().Add(-age + time.Duration(p)*time.Second)
							must(os.Chtimes(q.path, at, at))
						}
					}
					for j, id := range ids {
						k := fmt.Sprintf("g%d/p%d/k%d", wave, p, j)
						v := bodies[k]
						md := md5.Sum(v)
						m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(id[:]), Length: int64(len(v))}}, int64(len(v)), id, hex.EncodeToString(md[:]), "application/octet-stream", nil)
						_, _, e = s.publish(publicationIntent{bucket: "actual", key: k, man: m})
						must(e)
					}
				}
			}
			markOriginal := func() map[int]string {
				waves := map[int]string{}
				for _, p := range s.packSnap().packs {
					if q, ok := packWave[p.id]; ok {
						b := remoteBodyAt(p.path)
						if b == nil {
							t.Fatal("actual initial remote stub missing", q)
						}
						if old, ok := waves[q]; ok && old != b.side.Key {
							t.Fatal("actual initial wave fragmented")
						}
						waves[q] = b.side.Key
						original[b.side.Key] = b.side.ObjectSize
					}
				}
				return waves
			}
			makeWave(0, 64*time.Hour)
			opt := DefaultRemoteOffloadOptions()
			opt.Apply = true
			opt.online = true
			of, e := s.remoteOffload(opt)
			must(e)
			if of.Packs != 4 || of.Objects != 1 || of.VerifyBytes != of.ObjectBytes {
				t.Fatal("actual first default wave", of)
			}
			wave0 := markOriginal()[0]
			closeS()
			backup := filepath.Join(t.TempDir(), "artifact")
			br, e := RemoteBackupCreate(root, RemoteBackupOptions{Dest: backup})
			must(e)
			if br.Objects != 1 {
				t.Fatal("actual protected first-wave root", br)
			}
			reopen()
			makeWave(1, 64*time.Hour)
			makeWave(2, 29*time.Hour)
			of, e = s.remoteOffload(opt)
			must(e)
			if of.Packs != 8 || of.Objects != 2 || of.VerifyBytes != of.ObjectBytes {
				t.Fatal("actual later default waves", of)
			}
			waves := markOriginal()
			if len(waves) != 3 || waves[0] == waves[1] || waves[0] == waves[2] || waves[1] == waves[2] {
				t.Fatal("three actual distinct object cohorts")
			}
			for w := 0; w < 3; w++ {
				for p := 0; p < 4; p++ {
					keep := 1 + (w+p)%3
					for j := keep; j < 8; j++ {
						k := fmt.Sprintf("g%d/p%d/k%d", w, p, j)
						must(s.DeleteObject("actual", k))
						delete(bodies, k)
					}
				}
			}
			s.maintPruneHistory(0)
			var retainedEpochs int64
			var totalGet, totalBytes int64
			for epoch := 0; epoch < 9; epoch++ {
				if epoch == 3 {
					closeS()
					_, e = RemoteBackupVerify(backup, true)
					must(e)
					_, e = RemoteBackupRelease(root, br.Backup, true)
					must(e)
					reopen()
				}
				rs, e := remoteStoreFor(root)
				must(e)
				before := rs.snapshot()
				var stagePeak atomic.Int64
				oldHook := testHook
				testHook = func(point string) {
					if oldHook != nil {
						oldHook(point)
					}
					if point == hookPackBeforePublish {
						v := allocTree2056(tierTmpDir(root, tierCold))
						for {
							old := stagePeak.Load()
							if v <= old || stagePeak.CompareAndSwap(old, v) {
								break
							}
						}
					}
				}
				opt := MaintOptions{GC: true, Repack: true, MaxSourcePacks: capPacks, MaxLivePercent: 85, TargetBytes: 512 << 10, Wait: time.Second}
				mr, err := s.maintainOnline(context.Background(), opt)
				testHook = oldHook
				must(err)
				if !mr.LiveSetOK {
					t.Fatal("actual complete mark")
				}
				cr, e := s.remoteCollect(0, true)
				must(e)
				rows, e := rs.list(context.Background(), "")
				must(e)
				remain := map[string]bool{}
				var oldBytes, total int64
				for _, r := range rows {
					if remoteObjectKeyOK(r.Key) {
						total += r.Size
						if n, ok := original[r.Key]; ok {
							remain[r.Key] = true
							oldBytes += n
						}
					}
				}
				if epoch < 3 && !remain[wave0] {
					t.Fatal("real protected owner backup lost its object")
				}
				retainedEpochs += oldBytes
				d := remoteStatsDelta(rs.snapshot(), before)
				totalGet += d.Gets
				totalBytes += d.GetBytes
				t.Logf("actual cap=%d epoch=%d pinned=%t candidates=%d source-deferred=%d retired=%d written=%d stage-publish-blocks=%d original-objects=%d original-bytes=%d provider-bytes=%d deleted=%d GETs=%d GETbytes=%d pin-blocks=%d", capPacks, epoch, epoch < 3, mr.CandidatePacks, mr.PacksDeferred, mr.PacksRetired, mr.BytesWritten, stagePeak.Load(), len(remain), oldBytes, total, len(cr.Deleted), d.Gets, d.GetBytes, mr.RemoteCleanPinned)
				for k, want := range bodies {
					_, b, e := s.GetObject("actual", k)
					must(e)
					if !bytes.Equal(b, want) {
						t.Fatal("exact actual surviving root", k)
					}
				}
				if epoch >= 3 && len(remain) == 0 {
					break
				}
			}
			opt = DefaultRemoteOffloadOptions()
			opt.Apply = true
			finished, e := s.remoteOffload(opt)
			must(e)
			if finished.VerifyBytes != finished.ObjectBytes {
				t.Fatal("actual final replacement verification", finished)
			}
			for k, want := range bodies {
				_, b, e := s.GetObject("actual", k)
				must(e)
				if !bytes.Equal(b, want) {
					t.Fatal("exact final signed root", k)
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual cap=%d retained-original-byte-epochs=%d maintenance-GETs=%d maintenance-GETbytes=%d", capPacks, retainedEpochs, totalGet, totalBytes)
			closeS()
		})
	}
}
