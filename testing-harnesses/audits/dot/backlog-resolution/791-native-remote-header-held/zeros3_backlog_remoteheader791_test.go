package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogNativeRemoteHeader791(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_791_ROOT")
	oldDisk, oldMem := remoteDiskCacheBytes, remoteCacheBytes
	oldHeader := remoteAuthHeaderIndex
	defer func() { remoteAuthHeaderIndex = oldHeader }()
	remoteDiskCacheBytes = 0
	remoteCacheBytes = 8 << 20
	defer func() { remoteDiskCacheBytes, remoteCacheBytes = oldDisk, oldMem }()
	versions := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	for _, family := range []string{"go-xd", "elf-windowed"} {
		t.Run(family, func(t *testing.T) {
			window := family == "elf-windowed"
			remoteAuthHeaderIndex = true
			var raw [][]byte
			for _, v := range versions {
				path := filepath.Join(root, "wholetrace47/corpus", v+".go.txt")
				if window {
					path = filepath.Join(root, "exe71", v, "zeros3")
				}
				b, e := os.ReadFile(path)
				if e != nil {
					t.Fatal(e)
				}
				raw = append(raw, b)
			}
			dst, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer dst.Close()
			if e = dst.CreateBucket("remote-packs"); e != nil {
				t.Fatal(e)
			}
			creds := Credentials{AccessKeyID: "AKIAZEROLOCAL791TEST", SecretAccessKey: "ZeroS3LocalOnly791FixtureTesting"}
			t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
			t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
			var delay atomic.Int64
			h := NewServer(dst, creds, "us-east-1")
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					select {
					case <-time.After(time.Duration(delay.Load())):
					case <-r.Context().Done():
						return
					}
				}
				h.ServeHTTP(w, r)
			}))
			defer remote.Close()
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			sm := put781(t, s, "root", raw[0])
			pin := &authRecord{SHA: sha256.Sum256(raw[0]), Size: int64(len(raw[0])), Gen: 1, Form: authFormPin}
			for i := range sm.chunkCount() {
				pin.Pieces = append(pin.Pieces, authPiece{sm.sum(i), sm.length(i)})
			}
			if e = s.authPublish(pin); e != nil {
				t.Fatal(e)
			}
			put781(t, s, "step-one", raw[1])
			one := delta781(t, s, pin, raw[0], raw[1], window)
			put781(t, s, "step-two", raw[2])
			two := delta781(t, s, one, raw[1], raw[2], window)
			pieces := map[[32]byte]authPiece{}
			for _, rec := range []*authRecord{one, two} {
				for _, p := range rec.Pieces {
					pieces[p.SHA] = p
				}
			}
			seen := map[[32]byte]bool{}
			var mu sync.Mutex
			c := s.newAuthCtx()
			c.cc = nil
			c.probeOnly = true
			c.sparse = true
			c.trace = func(kind byte, id [32]byte, off, n int64) {
				if kind == 'r' {
					mu.Lock()
					seen[id] = true
					mu.Unlock()
				}
			}
			if _, _, e = c.body(two.SHA, two.Size, 0); e != nil {
				c.close()
				t.Fatal(e)
			}
			c.close()
			var candidates []stashed781
			cap := int64(65536)
			if window {
				cap = 4096
			}
			for id := range seen {
				if p, ok := pieces[id]; ok && p.Len <= cap {
					b, e := s.casReadWin(id, nil)
					if e != nil || int64(len(b)) != p.Len || sha256.Sum256(b) != id {
						t.Fatal("prepare full piece", e)
					}
					candidates = append(candidates, stashed781{p, b})
				}
			}
			// This is the supported archive compaction path for small native authority pieces.
			if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, archiveMinBenefit, 0); e != nil {
				t.Fatal("explicit native small-pack placement", e)
			}
			for _, x := range candidates {
				b, e := s.casRead(x.p.SHA)
				if e != nil || !bytes.Equal(b, x.data) {
					t.Fatal("post-placement original piece", e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			if e = RemoteInit(dir, remoteConfig{Endpoint: remote.URL, Bucket: "remote-packs", Region: "us-east-1"}); e != nil {
				t.Fatal(e)
			}
			if _, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
				t.Fatal(e)
			}
			if _, e = repackStore(dir, repackOptions{Tier: "cold", TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, BlockLog: 16}); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			opt := DefaultRemoteOffloadOptions()
			opt.Apply = true
			off, e := s.remoteOffload(opt)
			if e != nil || off.Objects == 0 {
				t.Fatal("actual offload", off, e)
			}
			if e = s.reloadPacks(); e != nil {
				t.Fatal("reload actual offloaded pack registry", e)
			}
			var active []stashed781
			allow := map[[32]byte]int64{}
			st := s.packSnap()
			var local, remoteBytes int64
			for _, x := range candidates {
				loc, ok := s.packLookup(x.p.SHA)
				if !ok {
					b, e := s.casRead(x.p.SHA)
					if e != nil || !bytes.Equal(b, x.data) {
						t.Fatal("header piece neither packed nor readable", e)
					}
					local += x.p.Len
					continue
				}
				path := st.packs[loc.pack].path
				if _, e = os.Stat(remoteSidecarPath(path)); e == nil {
					remoteBytes += x.p.Len
					b := remoteBodyAt(path)
					if b != nil {
						if ri := b.readIndex(path); ri != nil {
							if v, ok := ri.find(loc.off); ok && v.kind == remoteReadRecord && bytes.Equal(v.data, x.data) {
								active = append(active, x)
								allow[x.p.SHA] = x.p.Len
							}
						}
					}
				} else if os.IsNotExist(e) {
					local += x.p.Len
				} else {
					t.Fatal(e)
				}
			}
			carrier := pack781(active) // reference price only; no manual seed
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			t.Logf("remoteheader791 family=%s offload_objects=%d local_header_bytes=%d remote_header_bytes=%d indexed_pieces=%d reference_carrier_bytes=%d", family, off.Objects, local, remoteBytes, len(active), len(carrier))
			if len(active) == 0 {
				t.Skip("actual native index contains no eligible header piece")
			}
			for _, rtt := range []time.Duration{2 * time.Millisecond, 20 * time.Millisecond} {
				delay.Store(int64(rtt))
				reps := 4
				if os.Getenv("ZEROS3_791_RACE_SMALL") == "1" {
					reps = 1
				}
				for rep := 0; rep < reps; rep++ {
					for j := 0; j < 2; j++ {
						mode := (rep + j) % 2
						s, e = OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						rs, e := remoteStoreFor(dir)
						if e != nil {
							t.Fatal(e)
						}
						before := rs.snapshot()
						ctx := s.newAuthCtx()
						ctx.cc = nil
						ctx.probeOnly = true
						ctx.sparse = true
						ctx.topRec = two
						remoteAuthHeaderIndex = mode == 1
						start := time.Now()
						ctx.serve(two.SHA)
						ctx.planOpen(two, false)
						body, _, e := ctx.body(two.SHA, two.Size, 1)
						if e != nil {
							ctx.close()
							s.Close()
							t.Fatal("open", e)
						}
						openWall := time.Since(start)
						off := int64(rep*791919+47) % (two.Size - 4096)
						got := make([]byte, 4096)
						n, e := body.ReadAt(got, off)
						ctx.close()
						wall := time.Since(start)
						if ce := s.Close(); ce != nil {
							t.Fatal("close cold store", ce)
						}
						after := rs.snapshot()
						if e != nil || n != len(got) || !bytes.Equal(got, raw[2][off:off+4096]) {
							t.Fatal("remote exact", e, n)
						}
						t.Logf("remoteheader791 family=%s rtt=%s mode=%d rep=%d wire_gets=%d wire_bytes=%d open=%s wall=%s fetched=%d", family, rtt, mode, rep, after.Gets-before.Gets, after.GetBytes-before.GetBytes, openWall, wall, ctx.fetched)
					}
				}
			}
			delay.Store(0)
			remoteAuthHeaderIndex = true
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			x := active[0]
			st = s.packSnap()
			loc, ok := st.lookup(x.p.SHA)
			if !ok {
				t.Fatal("corruption control locator")
			}
			path := st.packs[loc.pack].path
			body := remoteBodyAt(path)
			if body == nil {
				t.Fatal("corruption control body")
			}
			ri := body.readIndex(path)
			if ri == nil {
				t.Fatal("corruption control index")
			}
			ix := -1
			for i, v := range ri.entries {
				if v.off == loc.off {
					ix = i
					break
				}
			}
			if ix < 0 {
				t.Fatal("corruption control entry")
			}
			original := ri.entries[ix].data
			bad := bytes.Clone(original)
			bad[0] ^= 1
			ri.entries[ix].data = bad
			func() {
				defer func() { ri.entries[ix].data = original }()
				cc := s.newAuthCtx()
				defer cc.close()
				cc.cc = nil
				cc.probeOnly = true
				cc.sparse = true
				cc.seedRemoteAuthHeader(x.p)
				if _, ok := cc.pieces[x.p.SHA]; ok {
					t.Fatal("corrupted logical header must not seed")
				}
				cc.serve(two.SHA)
				cc.planOpen(two, false)
				ab, _, e := cc.body(two.SHA, two.Size, 1)
				if e != nil {
					t.Fatal("ordinary fallback", e)
				}
				got := make([]byte, 4096)
				if _, e = ab.ReadAt(got, 47); e != nil || !bytes.Equal(got, raw[2][47:47+4096]) {
					t.Fatal("fallback exact", e)
				}
			}()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("actual remote deep", e, fmt.Sprint(vr.Issues))
			}
		})
	}
}
func TestBacklogNativeRemoteHeaderIndex791(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_791_ROOT")
	data, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(data) < 64<<10 {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	b, e := s.newPackBuilder(tierCold, nil, 2)
	if e != nil {
		t.Fatal(e)
	}
	a, c := data[:32768], data[32768:32768+1024]
	ha, hc := sha256.Sum256(a), sha256.Sum256(c)
	b.addEncoded(ha, len(a), a, packCodecRaw)
	b.addEncoded(hc, len(c), c, packCodecRaw)
	path, _, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	ents, sum, e := readPackLayout(f, st.Size())
	if e != nil {
		t.Fatal(e)
	}
	id := fmt.Sprintf("%x", sum)
	old, e := buildRemoteReadIndex(f, id, ents, 0)
	if e != nil {
		t.Fatal(e)
	}
	oldIndex, e := parseRemoteReadIndex(old)
	if e != nil {
		t.Fatal(e)
	}
	hints := map[[32]byte]int64{ha: int64(len(a)), hc: int64(len(c))}
	budget := int64(len(old)) + remoteReadIndexEntry + int64(len(c))
	small := addRemoteAuthHeaders(old, f, ents, 0, budget-1, hints)
	if !bytes.Equal(small, old) {
		t.Fatal("budget must preserve stock")
	}
	extended := addRemoteAuthHeaders(old, f, ents, 0, budget, hints)
	ri, e := parseRemoteReadIndex(extended)
	if e != nil || len(ri.entries) != len(oldIndex.entries)+1 {
		t.Fatal("existing format", e)
	}
	for _, v := range oldIndex.entries {
		x, ok := ri.find(v.off)
		if !ok || x.kind != v.kind || !bytes.Equal(x.data, v.data) {
			t.Fatal("existing index differs")
		}
	}
	for _, ent := range ents {
		if ent.sha == hc {
			x, ok := ri.find(ent.off)
			if !ok || x.kind != remoteReadRecord || !bytes.Equal(x.data, c) {
				t.Fatal("valid full logical record")
			}
		}
	}
	bad := append([]packEntry(nil), ents...)
	for i := range bad {
		if bad[i].sha == hc {
			bad[i].sha[0] ^= 0xff
			hints[bad[i].sha] = int64(len(c))
		}
	}
	if x := addRemoteAuthHeaders(old, f, bad, 0, budget, hints); !bytes.Equal(x, old) {
		t.Fatal("must not index bad logical hash")
	}
}
