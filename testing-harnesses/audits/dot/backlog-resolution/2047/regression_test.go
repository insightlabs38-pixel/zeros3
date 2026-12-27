package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"os"
	"sort"
	"testing"
	"time"
)

type bundleKey2047 struct {
	root, key, sha string
	size           int64
}

func flushGrouped2047(p *remotePlan) {
	type group struct {
		b  *remoteBody
		rs [][2]int64
	}
	m := map[bundleKey2047]*group{}
	for b, rs := range p.ranges {
		// Only full object-identical authentic bundle members may share planning.
		if len(b.side.ObjectSHA256) != 64 {
			if st, e := remoteStoreFor(b.root); e == nil {
				st.noteObject(b.side)
				st.prefetchAs(b.side.Key, b.side.ObjectSize, rs, p.demand, p.group)
			}
			continue
		}
		k := bundleKey2047{b.root, b.side.Key, b.side.ObjectSHA256, b.side.ObjectSize}
		g := m[k]
		if g == nil {
			g = &group{b: b}
			m[k] = g
		}
		g.rs = append(g.rs, rs...)
	}
	for _, g := range m {
		if st, e := remoteStoreFor(g.b.root); e == nil {
			st.noteObject(g.b.side)
			// Split distant clusters; the native coalescer still decides pages/slots
			// inside each bounded adjacent cluster. Never merge across remote objects.
			sort.Slice(g.rs, func(i, j int) bool { return g.rs[i][0] < g.rs[j][0] })
			start := 0
			end := int64(-1)
			for i, q := range g.rs {
				if i > start && q[0] > end+remotePageBytes {
					st.prefetchAs(g.b.side.Key, g.b.side.ObjectSize, g.rs[start:i], p.demand, p.group)
					start = i
					end = -1
				}
				end = max(end, q[1])
			}
			if start < len(g.rs) {
				st.prefetchAs(g.b.side.Key, g.b.side.ObjectSize, g.rs[start:], p.demand, p.group)
			}
		}
	}
	clear(p.ranges)
}
func TestBacklogActualBundlePlanning2047(t *testing.T) {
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
	cred := Credentials{AccessKeyID: "LOCAL2047", SecretAccessKey: "OwnedLocalBundleReadReference"}
	server := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer server.Close()
	oldDisk, oldCache := remoteDiskCacheBytes, remoteCacheBytes
	remoteDiskCacheBytes = 0
	defer func() { remoteDiskCacheBytes = oldDisk; remoteCacheBytes = oldCache }()
	t.Setenv("ZEROS3_REMOTE_DISK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	type rec struct {
		sum   [32]byte
		body  []byte
		lo, n int64
	}
	var records []rec
	for pack := 0; pack < 8; pack++ {
		p, e := s.newPackBuilder(tierCold, nil, 2)
		must(e)
		for j := 0; j < 2; j++ {
			lo := (pack*2 + j) * 65536
			b := raw[lo : lo+65536]
			id := sha256.Sum256(b)
			p.Add(id, b)
			off := int64(0)
			if j == 1 {
				off = 65536 - 4096
			}
			records = append(records, rec{id, b, off, 4096})
		}
		path, entries, e := p.Finish()
		must(e)
		_, e = s.publishPack(tierCold, path, entries)
		must(e)
	}
	must(s.Close())
	must(RemoteInit(root, remoteConfig{Endpoint: server.URL, Bucket: "remote-packs", Prefix: "bundle2047", Region: "us-east-1"}))
	s, e = OpenStore(root)
	must(e)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	opt.BundleBelow = 1 << 20
	opt.BundleTarget = 512 << 10
	opt.BundleSpan = time.Hour
	rep, e := s.remoteOffload(opt)
	must(e)
	if rep.Packs < 8 || rep.Bundles < 2 || rep.Objects < 2 || !s.hasRemoteBodies() {
		t.Fatal("actual multiple bundles", rep)
	}
	t.Logf("actual offload packs=%d bundles=%d distinct objects=%d", rep.Packs, rep.Bundles, rep.Objects)
	must(s.Close())
	for _, capBytes := range []int64{8 << 20, 4 * remotePageBytes} {
		for pair := 0; pair < 3; pair++ {
			for j := 0; j < 2; j++ {
				arm := (pair + j) % 2
				remoteCacheBytes = capBytes
				s, e = OpenStore(root)
				must(e)
				rs, e := remoteStoreFor(root)
				must(e)
				before := rs.snapshot()
				st := s.packSnap()
				p := remotePlan{demand: true}
				type want struct {
					rec
					loc packLoc
					b   *remoteBody
				}
				var wants []want
				keys := map[bundleKey2047]bool{}
				pages := map[string]map[int64]bool{}
				for _, r := range records {
					loc, ok := st.lookup(r.sum)
					if !ok {
						t.Fatal("native pack locator")
					}
					b := remoteBodyAt(st.packs[loc.pack].path)
					if b == nil || b.side.ReadIndexBytes == 0 {
						t.Fatal("native remote read index")
					}
					lo, hi := st.remoteNeed(loc, b, r.lo, r.lo+r.n)
					p.add(b, lo, hi)
					k := bundleKey2047{b.root, b.side.Key, b.side.ObjectSHA256, b.side.ObjectSize}
					keys[k] = true
					if pages[k.key] == nil {
						pages[k.key] = map[int64]bool{}
					}
					for page := (b.side.Offset + lo) / remotePageBytes; page <= (b.side.Offset+hi-1)/remotePageBytes; page++ {
						pages[k.key][page] = true
					}
					wants = append(wants, want{r, loc, b})
				}
				if len(keys) < 2 {
					t.Fatal("separate object control")
				}
				start := time.Now()
				if arm == 0 {
					p.flush()
				} else {
					flushGrouped2047(&p)
				}
				for _, w := range wants {
					v, at, e := st.readRemoteSpan(w.sum, w.loc, w.b, w.lo, w.n, nil)
					must(e)
					a := w.lo - at
					if a < 0 || a+w.n > int64(len(v)) || !bytes.Equal(v[a:a+w.n], w.body[w.lo:w.lo+w.n]) {
						t.Fatal("actual exact selected data")
					}
				}
				wall := time.Since(start)
				must(s.Close())
				delta := remoteStatsDelta(rs.snapshot(), before)
				var needed int
				for _, p := range pages {
					needed += len(p)
				}
				t.Logf("actual cache=%d pair=%d arm=%d objects=%d wanted-pages=%d gets=%d bytes=%d misses=%d wall=%v", capBytes, pair, arm, len(keys), needed, delta.Gets, delta.GetBytes, delta.PageMisses, wall)
				if delta.Gets == 0 || delta.GetBytes == 0 {
					t.Fatal("actual cold signed requests")
				}
			}
		}
	}
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	for _, r := range records {
		b, e := s.casRead(r.sum)
		must(e)
		if !bytes.Equal(b, r.body) {
			t.Fatal("whole exact physical record")
		}
	}
}
