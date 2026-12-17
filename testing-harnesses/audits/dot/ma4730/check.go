package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestMA4730PartialExpiryOffload(t *testing.T) {
	mount := os.Getenv("MA4730_FS")
	if mount == "" {
		t.Fatal("set ext4 scratch fixture root")
	}
	r := newDF22Remote(t)
	for _, grouped := range []bool{false, true} {
		const unique = true
		for _, target := range []int64{0, 32 << 10, 512 << 10} {
			name := fmt.Sprintf("grouped-%t-target-%d", grouped, target)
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
				df22Init(t, root, r, "ma4730/"+name)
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
				t.Logf("MA4730 unique=%t target=%d packs_before=%d packs_after=%d initial_blocks=%d repacked_blocks=%d final_stub_sidecar=%d objects=%d proof_bytes=%d same_remote_object_member_bytes=%d retained_remote_object_bytes=%d carry_proven=%d", unique, target, count, merged, initial, after, local, rep.Objects, rep.VerifyBytes, keptObjectBytes, remote.side.ObjectSize, repack.RecordsSealProven)
				catalog := map[string]int64{}
				for _, p := range st.packs {
					if peer := remoteBodyAt(p.path); p.tier == tierCold && peer != nil {
						catalog[peer.side.Key] = peer.side.ObjectSize
					}
				}
				if len(catalog) != rep.Objects {
					t.Fatal("incomplete pre-collection object catalog")
				}
				members := map[string][]int{}
				for i, sum := range sums {
					loc, ok := st.lookup(sum)
					if !ok {
						t.Fatal("missing initial locator", i)
					}
					remote := remoteBodyAt(st.packs[loc.pack].path)
					if remote == nil {
						t.Fatal("missing initial stub", i)
					}
					members[remote.side.Key] = append(members[remote.side.Key], i)
				}
				var units []string
				for key := range members {
					units = append(units, key)
				}
				slices.Sort(units)
				var remove []int
				if grouped {
					for _, key := range units {
						remove = append(remove, members[key]...)
					}
				} else {
					for round := 0; round < n; round++ {
						for _, key := range units {
							if round < len(members[key]) {
								remove = append(remove, members[key][round])
							}
						}
					}
				}
				if len(remove) != n {
					t.Fatal("incomplete expiry order", len(remove))
				}
				removed := 0
				for _, remain := range []int{24, 16, 8, 1, 0} {
					for removed < n-remain {
						k := fmt.Sprintf("k%02d", remove[removed])
						must(s.DeleteObject("b", k))
						delete(bodies, k)
						removed++
					}
					s.maintPruneHistory(0)
					if len(bodies) != remain {
						t.Fatal("remaining roots differ")
					}
					s.Close()
					s = nil
					gc, e := gcCollect(root, true)
					must(e)
					if !gc.LiveSetOK {
						t.Fatalf("GC stopped without liveness proof: %+v", gc)
					}
					s, e = OpenStore(root)
					must(e)
					coll, e := s.remoteCollect(0, true)
					must(e)
					var deleted int64
					for _, k := range coll.Deleted {
						v, ok := catalog[k]
						if !ok {
							t.Fatal("uncatalogued deletion", k)
						}
						deleted += v
						delete(catalog, k)
					}
					rs, e := remoteStoreFor(root)
					must(e)
					all, e := rs.list(context.Background(), "")
					must(e)
					var remoteBytes int64
					seen := 0
					for _, row := range all {
						if !remoteObjectKeyOK(row.Key) {
							continue
						}
						v, ok := catalog[row.Key]
						if !ok || v != row.Size {
							t.Fatal("signed listing changed identity", row.Key)
						}
						remoteBytes += row.Size
						seen++
					}
					if seen != len(catalog) {
						t.Fatal("signed listing missing objects")
					}
					coldDir := tierPackDir(root, tierCold)
					ents, e := os.ReadDir(coldDir)
					must(e)
					var localBytes int64
					for _, f := range ents {
						if !f.IsDir() {
							localBytes += allocatedBytes(filepath.Join(coldDir, f.Name()))
						}
					}
					df22ReadAll(t, s, bodies)
					if v, e := s.Verify(true); e != nil || !v.OK() {
						t.Fatalf("invalid expiry state %+v %v", v, e)
					}
					if remain == 0 && (seen != 0 || remoteBytes != 0) {
						t.Fatal("expired roots still retained remote payload")
					}
					t.Logf("MA4730 expiry grouped=%t target=%d live=%d local=%d remote=%d objects=%d deleted_round=%d", grouped, target, remain, localBytes, remoteBytes, seen, deleted)
				}

			})
		}
	}
}
