package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"
)

func TestBacklogCurrentRemoteRawCarry2055(t *testing.T) {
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
	cred := Credentials{AccessKeyID: "LOCAL2055", SecretAccessKey: "OwnedRawCarryReference"}
	server := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer server.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	t.Setenv("ZEROS3_REMOTE_DISK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_REMOTE_CACHE_MIB", "0")
	oldDisk, oldCache := remoteDiskCacheBytes, remoteCacheBytes
	remoteDiskCacheBytes = 0
	remoteCacheBytes = 0
	defer func() { remoteDiskCacheBytes = oldDisk; remoteCacheBytes = oldCache }()
	raw, e := os.ReadFile("/tmp/zs-base215/zeros3.go")
	must(e)
	for _, width := range []int{6144, 49152} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			must(e)
			must(s.CreateBucket("actual"))
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			var ids [][32]byte
			var bodies [][]byte
			p, e := s.newPackBuilder(tierCold, nil, 32)
			must(e)
			for i := 0; i < 32; i++ {
				b := raw[i*width : (i+1)*width]
				id := sha256.Sum256(b)
				p.Add(id, b)
				ids = append(ids, id)
				bodies = append(bodies, b)
			}
			path, entries, e := p.Finish()
			must(e)
			_, e = s.publishPack(tierCold, path, entries)
			must(e)
			for i, id := range ids {
				b := bodies[i]
				md := md5.Sum(b)
				refs := []chunkRef{{SHA256: hex.EncodeToString(id[:]), Length: int64(len(b))}}
				m := buildManifestV1FromRefs(refs, int64(len(b)), id, hex.EncodeToString(md[:]), "application/octet-stream", nil)
				_, _, e = s.publish(publicationIntent{bucket: "actual", key: fmt.Sprintf("k%02d", i), man: m})
				must(e)
			}
			must(s.Close())
			s = nil
			must(RemoteInit(root, remoteConfig{Endpoint: server.URL, Bucket: "remote-packs", Prefix: fmt.Sprintf("carry2055-%d", width), Region: "us-east-1"}))
			reopen := func() { s, e = OpenStore(root); must(e) }
			closeS := func() { must(s.Close()); s = nil }
			reopen()
			opt := DefaultRemoteOffloadOptions()
			opt.Apply = true
			old, e := s.remoteOffload(opt)
			must(e)
			if old.Objects != 1 || old.VerifyBytes != old.ObjectBytes {
				t.Fatal("actual verified old offload", old)
			}
			closeS()
			var expectedID string
			for _, geometry := range []string{"contiguous", "spread"} {
				var batch []compactCandidate
				for i := 0; i < 8; i++ {
					j := i
					if geometry == "spread" {
						j = i * 4
					}
					batch = append(batch, compactCandidate{sum: ids[j], size: int64(width)})
				}
				var stockID string
				for pair := 0; pair < 2; pair++ {
					for j := 0; j < 2; j++ {
						arm := (pair + j) % 2
						reopen()
						rs, e := remoteStoreFor(root)
						must(e)
						before := rs.snapshot()
						read := func(id [32]byte) ([]byte, error) { return s.casReadExcluding(id, nil) }
						if arm == 1 {
							read = s.remoteRawCarryReference2055(batch, read)
						}
						builder, e := s.newPackBuilder(tierCold, nil, len(batch))
						must(e)
						now := time.Now()
						for _, c := range batch {
							b, e := read(c.sum)
							must(e)
							if sha256.Sum256(b) != c.sum || int64(len(b)) != c.size {
								t.Fatal("exact native carried bytes")
							}
							builder.Add(c.sum, b)
						}
						path, entries, e := builder.Finish()
						must(e)
						info, check, e := verifyPackFile(path)
						must(e)
						if len(entries) != len(batch) || len(check) != len(batch) {
							t.Fatal("actual complete replacement")
						}
						must(os.Remove(path))
						if stockID == "" {
							stockID = info.id
						} else if stockID != info.id {
							t.Fatal("exact canonical replacement")
						}
						if geometry == "contiguous" {
							expectedID = info.id
						}
						d := remoteStatsDelta(rs.snapshot(), before)
						t.Logf("actual width=%d geometry=%s pair=%d arm=%d GETs=%d bytes=%d wall=%v replacement=%s", width, geometry, pair, arm, d.Gets, d.GetBytes, time.Since(now), info.id)
						closeS()
					}
				}
			}
			reopen()
			for i := 8; i < 32; i++ {
				must(s.DeleteObject("actual", fmt.Sprintf("k%02d", i)))
			}
			s.maintPruneHistory(0)
			closeS()
			gc, e := gcCollect(root, true)
			must(e)
			if !gc.LiveSetOK {
				t.Fatal("native live set")
			}
			rep, e := repackStore(root, repackOptions{Tier: "cold", TargetBytes: 512 << 10, MaxLivePercent: 100})
			must(e)
			if rep.PacksRewritten != 1 || rep.RecordsCopied != 8 {
				t.Fatal("actual stock repack", rep)
			}
			reopen()
			actualID := ""
			for _, info := range s.packSnap().packs {
				if info.tier == tierCold {
					if actualID != "" {
						t.Fatal("multiple cold replacements")
					}
					actualID = info.id
				}
			}
			if actualID != expectedID {
				t.Fatal("actual stock/native reference exact canonical replacement", actualID, expectedID)
			}
			newOff, e := s.remoteOffload(opt)
			must(e)
			if newOff.Packs != 1 || newOff.VerifyBytes != newOff.ObjectBytes {
				t.Fatal("actual reoffload", newOff)
			}
			for i := 0; i < 8; i++ {
				_, b, e := s.GetObject("actual", fmt.Sprintf("k%02d", i))
				must(e)
				if !bytes.Equal(b, bodies[i]) {
					t.Fatal("exact offloaded survivor")
				}
			}
			rec, e := s.remoteRecall([]string{actualID}, true)
			must(e)
			t.Logf("actual replacement=%s recalled=%+v", actualID, rec)
			for i := 0; i < 8; i++ {
				_, b, e := s.GetObject("actual", fmt.Sprintf("k%02d", i))
				must(e)
				if !bytes.Equal(b, bodies[i]) {
					t.Fatal("exact recalled survivor")
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			closeS()
		})
	}
}
func (s *Store) remoteRawCarryReference2055(batch []compactCandidate, fallback func([32]byte) ([]byte, error)) func([32]byte) ([]byte, error) {
	const maxRange = 128 << 10
	if len(batch) < 2 {
		return fallback
	}
	type item struct {
		entry  packEntry
		lo, hi int64
	}
	st := s.packSnap()
	itemAt := func(c compactCandidate) (item, *remoteBody, bool) {
		var small [4]packLoc
		locs := st.appendLocs(small[:0], c.sum)
		if len(locs) != 1 {
			return item{}, nil, false
		}
		l := locs[0]
		p := st.packs[l.pack]
		if l.tier != tierCold || l.codec != packCodecRaw || p.open || int64(l.stored) != c.size || st.isGone(uint32(l.pack)) {
			return item{}, nil, false
		}
		src := remoteBodyAt(p.path)
		if src == nil || s.chunkRetired(c.sum) {
			return item{}, nil, false
		}
		if _, err := os.Lstat(s.chunkPath(c.sum)); !errors.Is(err, fs.ErrNotExist) {
			return item{}, nil, false // maintain the standard loose-copy priority
		}
		e := st.locEntry(c.sum, l)
		lo, hi := int64(e.off)-e.recHdr(), int64(e.off)+int64(e.stored)
		if lo < packHeaderSize || hi > src.side.IndexOffset || hi-lo > maxRange {
			return item{}, nil, false
		}
		return item{e, src.side.Offset + lo, src.side.Offset + hi}, src, true
	}
	first, body, ok := itemAt(batch[0])
	if !ok {
		return fallback
	}
	want := make([]item, len(batch))
	want[0] = first
	canGroup := false
	for i := 1; i < len(batch); i++ {
		r, src, ok := itemAt(batch[i])
		if !ok || src != body || r.lo != want[i-1].hi {
			return fallback
		}
		if r.hi-want[i-1].lo <= maxRange {
			canGroup = true
		}
		want[i] = r
	}
	if !canGroup {
		return fallback
	}
	var at, end int
	var base int64
	var buf []byte
	return func(sum [32]byte) ([]byte, error) {
		if at >= len(want) || want[at].entry.sha != sum || s.packSnap() != st || s.chunkRetired(sum) {
			at = len(want)
			return fallback(sum)
		}
		if at == end {
			end = at + 1
			base = want[at].lo
			for end < len(want) && want[end].hi-base <= maxRange {
				end++
			}
			n := want[end-1].hi - base
			buf = slices.Grow(buf[:0], int(n))[:n]
			rs, err := remoteStoreFor(body.root)
			if err == nil {
				err = rs.readAt(body.side.Key, body.side.ObjectSize, buf, base, false)
			}
			if err != nil {
				at = len(want)
				return fallback(sum)
			}
			for _, r := range want[at:end] {
				got := buf[r.lo-base : r.hi-base]
				e := r.entry
				if !packRecordHeaderOK(got, e) || sha256.Sum256(got[e.recHdr():]) != e.sha {
					at = len(want)
					return fallback(sum)
				}
			}
		}
		r := want[at]
		at++
		return buf[r.lo+r.entry.recHdr()-base : r.hi-base], nil
	}
}
