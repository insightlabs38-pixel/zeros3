package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestMA4742StockRewriteAfterExpiry(t *testing.T) {
	mount := os.Getenv("MA4742_FS")
	if mount == "" {
		t.Fatal("missing fixture filesystem")
	}
	for _, survivors := range []int{1, 8, 24} {
		for _, rewrite := range []bool{false, true} {
			t.Run(fmt.Sprintf("live%d/rewrite%t", survivors, rewrite), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				r := newDF22Remote(t)
				root, e := os.MkdirTemp(mount, "ma4742-")
				must(e)
				defer os.RemoveAll(root)
				defer closeRemoteStore(root)
				s, e := OpenStore(root)
				must(e)
				defer func() {
					if s != nil {
						s.Close()
					}
				}()
				reopen := func() { s, e = OpenStore(root); must(e) }
				closeStore := func() { s.Close(); s = nil }
				must(s.CreateBucket("b"))
				const n = 32
				b, e := s.newPackBuilder(tierCold, nil, n)
				must(e)
				bodies := map[string][]byte{}
				for i := range n {
					p := df121Rand(uint64(i+1), 6144)
					sum := sha256.Sum256(p)
					key := fmt.Sprintf("k%02d", i)
					bodies[key] = p
					b.addEncoded(sum, len(p), p, packCodecRaw)
				}
				path, ent, e := b.Finish()
				must(e)
				if len(ent) != n {
					t.Fatal("missing initial pack rows", len(ent))
				}
				_, e = s.publishPack(tierCold, path, ent)
				must(e)
				for i := range n {
					key := fmt.Sprintf("k%02d", i)
					p := bodies[key]
					sum, md := sha256.Sum256(p), md5.Sum(p)

					refs := []chunkRef{{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(p))}}
					m := buildManifestV1FromRefs(refs, int64(len(p)), sum, hex.EncodeToString(md[:]), "application/octet-stream", nil)
					_, _, e = s.publish(publicationIntent{bucket: "b", key: key, man: m})
					must(e)
				}
				closeStore()
				df22Init(t, root, r, fmt.Sprintf("ma4742/%d/%t", survivors, rewrite))
				reopen()
				opt := DefaultRemoteOffloadOptions()
				opt.Apply = true
				old, e := s.remoteOffload(opt)
				must(e)
				if old.Objects != 1 || old.VerifyBytes != old.ObjectBytes || old.ObjectBytes <= 0 {
					t.Fatalf("invalid initial offload %+v", old)
				}
				for i := survivors; i < n; i++ {
					k := fmt.Sprintf("k%02d", i)
					must(s.DeleteObject("b", k))
					delete(bodies, k)
				}
				s.maintPruneHistory(0)
				closeStore()
				gc, e := gcCollect(root, true)
				must(e)
				if !gc.LiveSetOK {
					t.Fatal("incomplete live set")
				}
				reopen()
				rs, e := remoteStoreFor(root)
				must(e)
				list := func() (int, int64) {
					rows, e := rs.list(context.Background(), "")
					must(e)
					count := 0
					var size int64
					for _, row := range rows {
						if remoteObjectKeyOK(row.Key) {
							count++
							size += row.Size
						}
					}
					return count, size
				}
				beforeCount, before := list()
				if beforeCount != 1 || before != old.ObjectBytes {
					t.Fatal("initial retention differs", beforeCount, before)
				}
				var peak, after, graceBytes, read, upload, writes, proof, afterReopen int64
				if rewrite {
					start := rs.snapshot()
					closeStore()
					ro := repackOptions{Tier: "cold", TargetBytes: 512 << 10, MaxLivePercent: 100}
					rep, e := repackStore(root, ro)
					must(e)
					middle := rs.snapshot()
					read = remoteStatsDelta(middle, start).GetBytes
					writes = rep.BytesWritten
					if read <= 0 || writes <= 0 || rep.PacksRewritten != 1 || rep.RecordsCopied != survivors {
						t.Fatalf("repack did not fetch and copy exactly the live records read=%d report=%+v", read, rep)
					}
					reopen()
					// The new pack must already serve after a restart, even though it is not offloaded yet.
					for k, p := range bodies {
						_, got, e := s.GetObject("b", k)
						must(e)
						if !bytes.Equal(got, p) {
							t.Fatal("repack changed before re-offload", k)
						}
						afterReopen += int64(len(got))
					}
					rep2, e := s.remoteOffload(opt)
					must(e)
					upload = rep2.ObjectBytes
					proof = rep2.VerifyBytes
					count, both := list()
					peak = both
					if count != 2 || both != before+upload || proof != upload || upload >= before {
						t.Fatalf("replacement overlap not observed count=%d total=%d wrote=%d proof=%d", count, both, upload, proof)
					}
					protected, e := s.remoteCollect(time.Hour, true)
					must(e)
					_, graceBytes = list()
					if len(protected.Deleted) != 0 || graceBytes != peak {
						t.Fatalf("grace did not retain old bytes: %+v bytes=%d", protected, graceBytes)
					}
					retired, e := s.remoteCollect(0, true)
					must(e)
					endCount, end := list()
					after = end
					if len(retired.Deleted) != 1 || endCount != 1 || end != upload {
						t.Fatalf("bad retirement %+v count=%d bytes=%d", retired, endCount, end)
					}
				} else {
					kept, e := s.remoteCollect(0, true)
					must(e)
					count, current := list()
					after = current
					peak = current
					graceBytes = current
					if len(kept.Deleted) != 0 || count != 1 || current != before {
						t.Fatalf("control lost remote data %+v", kept)
					}
				}
				closeStore()
				reopen()
				df22ReadAll(t, s, bodies)
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatalf("deep verify %+v", v)
				}
				t.Logf("MA4742 rewrite=%t live=%d old=%d remote_read=%d local_write=%d upload=%d verify=%d overlap=%d grace=%d final=%d pre_offload_reopen=%d", rewrite, survivors, before, read, writes, upload, proof, peak, graceBytes, after, afterReopen)
			})
		}
	}
}
