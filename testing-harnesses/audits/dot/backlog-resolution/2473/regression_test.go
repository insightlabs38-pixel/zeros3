package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sync"
	"testing"
	"time"
)

type recentPayload2473 struct {
	sum  [32]byte
	body []byte
	at   time.Time
}

func TestBacklogActualRemoteColdStage2473(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	elf, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" || fmt.Sprintf("%x", sha256.Sum256(elf)) != "1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8" {
		t.Fatal("owner")
	}
	remote, e := OpenStore(t.TempDir())
	must(e)
	defer remote.Close()
	must(remote.CreateBucket("remote-packs"))
	cred := Credentials{AccessKeyID: "LOCAL2473", SecretAccessKey: "OwnedRecentColdStaging2473"}
	handler := NewServer(remote, cred, "us-east-1")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			time.Sleep(5 * time.Millisecond)
		}
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	oldDisk := remoteDiskCacheBytes
	remoteDiskCacheBytes = 0
	defer func() { remoteDiskCacheBytes = oldDisk }()
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("actual"))
	must(s.Close())
	must(RemoteInit(root, remoteConfig{Endpoint: server.URL, Bucket: "remote-packs", Prefix: "recent-staging", Region: "us-east-1"}))
	s, e = OpenStore(root)
	must(e)
	var arrivals []recentPayload2473
	var batches [][]compactCandidate
	var sourceIDs []string
	// Each batch is genuinely published as native cold packs + object roots before being eligible for staging.
	for g := range 2 {
		b, e := s.newPackBuilder(tierCold, nil, 16)
		must(e)
		var batch []compactCandidate
		var bodyList [][]byte
		for i := range 16 {
			src := raw
			if (i+g)%2 != 0 {
				src = elf
			}
			at := (g*16 + i) * (64 << 10)
			p := src[at : at+(64<<10)]
			sum := sha256.Sum256(p)
			b.Add(sum, p)
			batch = append(batch, compactCandidate{sum: sum, size: int64(len(p))})
			bodyList = append(bodyList, p)
		}
		path, es, e := b.Finish()
		must(e)
		info, e := s.publishPack(tierCold, path, es)
		must(e)
		sourceIDs = append(sourceIDs, info.id)
		for i, c := range batch {
			p := bodyList[i]
			md := md5.Sum(p)
			m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(c.sum[:]), Length: c.size}}, c.size, c.sum, hex.EncodeToString(md[:]), "application/octet-stream", nil)
			_, _, e = s.publish(publicationIntent{bucket: "actual", key: fmt.Sprintf("batch%d/%d", g, i), man: m})
			must(e)
			arrivals = append(arrivals, recentPayload2473{c.sum, p, time.Now()})
		}
		batches = append(batches, batch)
	}
	// Genuine signed offload of the published source packs, readback proof intact.
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	opt.IDs = sourceIDs
	opt.BundleBelow = 0
	off, e := s.remoteOffload(opt)
	must(e)
	if off.Packs != 2 || off.VerifyBytes != off.ObjectBytes {
		t.Fatal("actual source offload proof", off)
	}
	must(s.Close())
	closeRemoteStore(root)
	t.Logf("sourceOffload packs=%d verifiedBytes=%d", off.Packs, off.VerifyBytes)
	// Test-only bounded admission of owned verified post-publication payloads; using actual remote source fallback is always legal.
	makeCache := func(budget int64) (map[[32]byte][]byte, int64) {
		m := map[[32]byte][]byte{}
		var q [][32]byte
		var n int64
		for _, p := range arrivals {
			if int64(len(p.body)) > budget {
				continue
			}
			if sha256.Sum256(p.body) != p.sum {
				t.Fatal("source admission identity")
			}
			if _, ok := m[p.sum]; ok {
				continue
			}
			for n+int64(len(p.body)) > budget && len(q) > 0 {
				n -= int64(len(m[q[0]]))
				delete(m, q[0])
				q = q[1:]
			}
			m[p.sum] = bytes.Clone(p.body)
			q = append(q, p.sum)
			n += int64(len(p.body))
		}
		return m, n
	}

	for g, batch := range batches {
		var baseBody []byte
		var baseEntries []packEntry
		for _, budget := range []int64{0, 512 << 10, 1 << 20, 2 << 20} {
			s, e = OpenStore(root)
			must(e)
			rs, e := remoteStoreFor(root)
			must(e)
			before := rs.snapshot()
			cache, retained := makeCache(budget)
			if retained > budget {
				t.Fatal("budget")
			}
			var mu sync.Mutex
			var diskBytes, cacheBytes, diskCalls, cacheCalls int64
			read := func(sum [32]byte) ([]byte, error) {
				if p, ok := cache[sum]; ok {
					mu.Lock()
					cacheBytes += int64(len(p))
					cacheCalls++
					mu.Unlock()
					return p, nil
				}
				b, e := s.casRead(sum)
				if e == nil {
					mu.Lock()
					diskBytes += int64(len(b))
					diskCalls++
					mu.Unlock()
				}
				return b, e
			}
			start := time.Now()
			path, es, e := s.stagePack(tierCold, batch, read, func(c compactCandidate, e error) error { return e }, newCompressor(true))
			must(e)
			elapsed := time.Since(start)
			b, e := os.ReadFile(path)
			must(e)
			pi, checked, e := verifyPackFile(path)
			must(e)
			if !slices.Equal(es, checked) {
				t.Fatal("native index")
			}
			if budget == 0 {
				baseBody = bytes.Clone(b)
				baseEntries = slices.Clone(es)
			} else if !bytes.Equal(b, baseBody) || !slices.Equal(es, baseEntries) {
				t.Fatal("retained source changed native encoded output", g, budget)
			}
			if pi.native == 0 {
				t.Fatal("fixture did not exercise native cold codec", pi)
			}
			after := rs.snapshot()
			t.Logf("coldActual batch=%d budget=%d retained=%d fallbackCalls=%d fallbackLogical=%d retainedCalls=%d retainedLogical=%d remoteGET=%d remoteBytes=%d pageHits=%d coldBytes=%d native=%d stageWall=%s", g, budget, retained, diskCalls, diskBytes, cacheCalls, cacheBytes, after.Gets-before.Gets, after.GetBytes-before.GetBytes, after.PageHits-before.PageHits, len(b), pi.native, elapsed)
			if budget == 0 && after.Gets <= before.Gets {
				t.Fatal("actual cold source did not fetch remotely")
			}
			if diskCalls == 0 && after.Gets != before.Gets {
				t.Fatal("unexpected remote read on full retained source")
			}
			must(os.Remove(path))
			must(s.Close())
			closeRemoteStore(root)
		}
	}
	// Persistent warm page-cache control, same actual native source with no retained buffer.
	remoteDiskCacheBytes = 8 << 20
	var warmBytes []byte
	for pass := 0; pass < 2; pass++ {
		s, e = OpenStore(root)
		must(e)
		rs, e := remoteStoreFor(root)
		must(e)
		before := rs.snapshot()
		start := time.Now()
		path, _, e := s.stagePack(tierCold, batches[1], s.casRead, func(c compactCandidate, e error) error { return e }, newCompressor(true))
		must(e)
		elapsed := time.Since(start)
		b, e := os.ReadFile(path)
		must(e)
		_, _, e = verifyPackFile(path)
		must(e)
		if pass == 0 {
			warmBytes = bytes.Clone(b)
		} else if !bytes.Equal(b, warmBytes) {
			t.Fatal("persistent warm encode changed")
		}
		after := rs.snapshot()
		t.Logf("persistentWarm pass=%d actualGET=%d remoteBytes=%d diskHits=%d pageHits=%d stageWall=%s", pass, after.Gets-before.Gets, after.GetBytes-before.GetBytes, after.DiskHits-before.DiskHits, after.PageHits-before.PageHits, elapsed)
		must(os.Remove(path))
		must(s.Close())
		closeRemoteStore(root)
	}
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	for g, batch := range batches {
		for i, c := range batch {
			p, e := s.casRead(c.sum)
			must(e)
			if !bytes.Equal(p, arrivals[g*16+i].body) {
				t.Fatal("actual original remote chunk")
			}
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
