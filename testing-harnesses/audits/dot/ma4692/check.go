package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestMA4692NativeTinyRepackOffload(t *testing.T) {
	mount := os.Getenv("MA4692_FS")
	if mount == "" {
		t.Fatal("set ext4 scratch fixture root")
	}
	r := newDF22Remote(t)
	for _, unique := range []bool{false, true} {
		for _, target := range []int64{0, 32 << 10, 512 << 10} {
			name := fmt.Sprintf("unique-%t-target-%d", unique, target)
			t.Run(name, func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				root, e := os.MkdirTemp(mount, "zs-live-tiny-")
				must(e)
				defer os.RemoveAll(root)
				defer closeRemoteStore(root)
				var fs syscall.Statfs_t
				must(syscall.Statfs(root, &fs))
				if fs.Type != 0xef53 || fs.Bsize != 4096 {
					t.Fatal("requires ext4/4 KiB", fs.Type, fs.Bsize)
				}
				s, e := OpenStore(root)
				must(e)
				defer func() {
					if s != nil {
						s.Close()
					}
				}()
				must(s.CreateBucket("b"))
				const n = 32
				refs := make([]chunkRef, n)
				sums := make([][32]byte, n)
				bodies := map[string][]byte{}
				var whole []byte
				for i := range n {
					v := df121Rand(uint64(i+1), 6144)
					sum := sha256.Sum256(v)
					sums[i] = sum
					refs[i] = chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(v))}
					b, e := s.newPackBuilder(tierCold, nil, 1)
					must(e)
					b.addEncoded(sum, len(v), v, packCodecRaw)
					p, idx, e := b.Finish()
					must(e)
					if len(idx) != 1 {
						t.Fatal("fixture pack")
					}
					_, e = s.publishPack(tierCold, p, idx)
					must(e)
					if unique {
						bodies[fmt.Sprintf("k%02d", i)] = v
					}
					whole = append(whole, v...)
				}
				if !unique {
					bodies["all"] = whole
				}
				publish := func(key string, contents []byte, links []chunkRef) {
					h := md5.Sum(contents)
					man := buildManifestV1FromRefs(links, int64(len(contents)), sha256.Sum256(contents), hex.EncodeToString(h[:]), "application/octet-stream", nil)
					_, _, e := s.publish(publicationIntent{bucket: "b", key: key, man: man})
					must(e)
				}
				if unique {
					for i := range n {
						k := fmt.Sprintf("k%02d", i)
						publish(k, bodies[k], refs[i:i+1])
					}
				} else {
					publish("all", whole, refs)
				}
				footprint := func(store *Store, remote bool) (int, int64) {
					count := 0
					var physical int64
					for _, p := range store.packSnap().packs {
						if p.tier != tierCold {
							continue
						}
						count++
						physical += allocatedBytes(p.path)
						if remote && remoteBodyAt(p.path) != nil {
							physical += allocatedBytes(remoteSidecarPath(p.path))
						}
					}
					return count, physical
				}
				count, initial := footprint(s, false)
				if count != n || initial <= 0 {
					t.Fatal("expected 32 live cold packs", count, initial)
				}
				s.Close()
				s = nil
				df22Init(t, root, r, "ma4692/"+name)
				var repack RepackResult
				if target > 0 {
					repack, e = repackStore(root, repackOptions{Tier: "cold", TargetBytes: target, MaxLivePercent: 100, ConsolidateBelow: 16 << 10, ConsolidateMin: 4})
					must(e)
					if repack.PacksRewritten < 2 || repack.RecordsSealProven == 0 {
						t.Fatalf("no proven rewrite: %+v", repack)
					}
				}
				s, e = OpenStore(root)
				must(e)
				merged, after := footprint(s, false)
				if target > 0 && merged >= n {
					t.Fatal("consolidation did not reduce pack count", merged)
				}
				o := DefaultRemoteOffloadOptions()
				o.Apply = true
				o.BundleBelow = 64 << 10
				o.BundleTarget = 256 << 10
				o.BundleSpan = time.Hour
				rep, e := s.remoteOffload(o)
				must(e)
				if rep.VerifyBytes <= 0 || rep.VerifyBytes != rep.ObjectBytes || rep.Packs != merged {
					t.Fatalf("incomplete signed offload %+v", rep)
				}
				s.Close()
				s = nil
				s, e = OpenStore(root)
				must(e)
				_, local := footprint(s, true)
				df22ReadAll(t, s, bodies)
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatalf("deep verify %+v %v", v, e)
				}
				// Price the existing immutable object that holds one surviving chunk.
				// This is geometry, not a GC invocation or a promise of reclaim.
				st := s.packSnap()
				loc, ok := st.lookup(sums[0])
				if !ok {
					t.Fatal("missing retained chunk")
				}
				remote := remoteBodyAt(st.packs[loc.pack].path)
				if remote == nil || remote.side.Size == 0 || remote.side.ObjectSize == 0 {
					t.Fatal("missing remote sidecar")
				}
				var keptObjectBytes int64
				for _, p := range st.packs {
					peer := remoteBodyAt(p.path)
					if p.tier == tierCold && peer != nil && peer.side.Key == remote.side.Key {
						if peer.side.ObjectSize != remote.side.ObjectSize {
							t.Fatal("inconsistent remote object sizes")
						}
						keptObjectBytes += peer.side.Size
					}
				}
				if keptObjectBytes == 0 || keptObjectBytes > remote.side.ObjectSize {
					t.Fatal("missing authenticated constituent geometry")
				}
				if unique {
					_, got, e := s.GetObject("b", "k00")
					if e != nil || !bytes.Equal(got, bodies["k00"]) {
						t.Fatal("survivor mismatch", e)
					}
				}
				t.Logf("MA4692 unique=%t target=%d packs_before=%d packs_after=%d initial_blocks=%d repacked_blocks=%d final_stub_sidecar=%d objects=%d proof_bytes=%d same_remote_object_member_bytes=%d retained_remote_object_bytes=%d carry_proven=%d", unique, target, count, merged, initial, after, local, rep.Objects, rep.VerifyBytes, keptObjectBytes, remote.side.ObjectSize, repack.RecordsSealProven)
			})
		}
	}
}
