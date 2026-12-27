package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

type recentPayload2429 struct {
	sum  [32]byte
	body []byte
	at   time.Time
}

func TestBacklogNativeRecentColdStaging2429(t *testing.T) {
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
	cred := Credentials{AccessKeyID: "LOCAL2429", SecretAccessKey: "OwnedRecentColdStaging2429"}
	server := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer server.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("actual"))
	must(s.Close())
	must(RemoteInit(root, remoteConfig{Endpoint: server.URL, Bucket: "remote-packs", Prefix: "recent-staging", Region: "us-east-1"}))
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	var arrivals []recentPayload2429
	var batches [][]compactCandidate
	// Each batch is genuinely published as native hot packs + object roots before being eligible for staging.
	for g := range 2 {
		b, e := s.newPackBuilder(tierHot, nil, 16)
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
		_, e = s.publishPack(tierHot, path, es)
		must(e)
		for i, c := range batch {
			p := bodyList[i]
			md := md5.Sum(p)
			m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(c.sum[:]), Length: c.size}}, c.size, c.sum, hex.EncodeToString(md[:]), "application/octet-stream", nil)
			_, _, e = s.publish(publicationIntent{bucket: "actual", key: fmt.Sprintf("batch%d/%d", g, i), man: m})
			must(e)
			arrivals = append(arrivals, recentPayload2429{c.sum, p, time.Now()})
		}
		batches = append(batches, batch)
	}
	// Test-only bounded admission of owned verified post-publication payloads; using actual disk fallback is always legal.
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
	var finalBody []byte
	var finalID string
	for g, batch := range batches {
		var baseBody []byte
		var baseEntries []packEntry
		for _, budget := range []int64{0, 512 << 10, 1 << 20, 2 << 20} {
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
			t.Logf("batch=%d budget=%d retained_payload=%d admitted_age_us=%d disk_calls=%d disk_logical_bytes=%d cache_calls=%d cache_logical_bytes=%d cold_bytes=%d native=%d dictionary_records=%d dict_bytes=%d stage_us=%d", g, budget, retained, time.Since(arrivals[g*16].at).Microseconds(), diskCalls, diskBytes, cacheCalls, cacheBytes, len(b), pi.native, pi.dicts, pi.dictBytes, elapsed.Microseconds())
			if g == 1 && budget == 2<<20 {
				finalBody = bytes.Clone(b)
				info, e := s.publishPack(tierCold, path, es)
				must(e)
				finalID = info.id
			} else {
				must(os.Remove(path))
			}
		}
	}
	if finalID == "" {
		t.Fatal("no final pack")
	}
	// Ordinary signed remote offload retains full native local proof, upload readback, and sidecar publication.
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	opt.IDs = []string{finalID}
	opt.BundleBelow = 0
	rep, e := s.remoteOffload(opt)
	must(e)
	if rep.Packs != 1 || rep.Objects != 1 || rep.VerifyBytes != rep.ObjectBytes {
		t.Fatal("native readback", rep)
	}
	sides := storeSidecars(root)
	if len(sides) != 1 {
		t.Fatal("native sidecar receipt", sides)
	}
	sc, e := readRemoteSidecar(filepath.Join(root, sides[0]))
	must(e)
	rs, e := remoteStoreFor(root)
	must(e)
	var got bytes.Buffer
	must(rs.stream(context.Background(), sc.Key, sc.ObjectSize, func() io.Writer { got.Reset(); return &got }))
	if !bytes.Equal(got.Bytes(), finalBody) || fmt.Sprintf("%x", sha256.Sum256(got.Bytes())) != sc.ObjectSHA256 {
		t.Fatal("native exact remote readback")
	}
	t.Logf("ordinary_remote_verified=%d exact_remote_bytes=%d pack=%s", rep.VerifyBytes, len(finalBody), finalID)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
