package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"
)

func (s *Store) restoreRepresentationInputs2305(ctx context.Context, peer syncClientConfig, record *authRecord, out *scopedAuthorityRepair) error {
	src := s.newRepSource(record.Root.Descs, nil)
	defer src.close()
	var scratch bytes.Buffer
	var mu sync.Mutex
	src.missing = func(sum [32]byte, n int64) ([]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		remaining := scopedRepairMaxPeerBytes - out.PeerBytes
		limit := min(int64(maxPackedChunkBytes), remaining-1)
		if n >= 0 {
			limit = min(limit, n)
		}
		if out.Requests >= scopedRepairMaxFetches || limit <= 0 {
			return nil, errAuthLimit
		}
		out.DigestRequests++
		out.Requests++
		resp, err := peer.signAndDoStream(ctx, http.MethodGet, zeros3SyncChunksPrefix+hex.EncodeToString(sum[:]), nil, nil)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("exact dependency fetch: status %d", resp.StatusCode)
		}
		var data []byte
		if n >= 0 && n <= 1<<20 {
			scratch.Reset()
			if cap(scratch.Bytes()) < int(n)+1 {
				scratch.Grow(int(n) + 1)
			}
			_, err = io.Copy(&scratch, io.LimitReader(resp.Body, limit+1))
			data = scratch.Bytes()
			defer func() {
				if cap(scratch.Bytes()) > 2<<20 {
					scratch = bytes.Buffer{}
				}
			}()
		} else {
			data, err = io.ReadAll(io.LimitReader(resp.Body, limit+1))
		}
		out.PeerBytes += int64(len(data))
		if err != nil {
			return nil, err
		}
		if int64(len(data)) > limit || len(data) == 0 || n >= 0 && int64(len(data)) != n || sha256.Sum256(data) != sum {
			return nil, errAuthMismatch
		}
		if err := s.casRepairPublish(sum, data); err != nil {
			return nil, err
		}
		verified, err := s.casRead(sum)
		if err != nil {
			return nil, err
		}
		out.RecoveredDigests++
		// Lazy reader sees independent verified CAS-owned data, never the
		// reusable transport response scratch.
		return verified, nil
	}
	closure, err := repClosureFromSource(record.Root, src)
	if err != nil {
		return err
	}
	if err := authRepBasesMatch(record, closure); err != nil {
		return err
	}
	// The discovery walk may only stat some leaves. Verify each exact chunk
	// before asking the ordinary reader to prove the full reconstructed body.
	for _, c := range closure.chunks {
		sum, err := decodeHexSHA256(c.SHA256)
		if err != nil {
			return err
		}
		if _, err := src.chunk(sum, c.Length); err != nil {
			return err
		}
	}
	return nil
}
func TestBacklogLazyRepresentationTransport2305(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := OpenStore(t.TempDir())
	must(e)
	defer src.Close()
	must(src.CreateBucket("repair"))
	cred := Credentials{AccessKeyID: "LOCAL2305", SecretAccessKey: "ExactNativePrivateRestore"}
	srv := httptest.NewServer(NewServer(src, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
	for _, path := range []string{"/tmp/zs-resume/studies/2229/layer.tar.gz", "/tmp/zs-resume/studies/1682/fixtures/multiframe.zst"} {
		raw, e := os.ReadFile(path)
		must(e)
		sum := sha256.Sum256(raw)
		en, e := src.PutObject("repair", fmt.Sprintf("%x", sum), raw, "application/octet-stream", nil)
		must(e)
		man, e := src.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
		must(e)
		root, _, e := src.repConstructAt(man, nil, nil, 0, true)
		must(e)
		rec := &authRecord{SHA: sum, Size: int64(len(raw)), Gen: 1, Form: authFormRep, Root: root}
		ps := src.newAuthProofSet()
		_, _, e = ps.prove(t.Context(), rec, nil, 2, nil)
		must(e)
		ps.close()
		must(src.authPublish(rec))
		cl, e := src.repClosureOf(root)
		must(e)
		t.Logf("actual source=%s full native physical components=%d", path, len(cl.chunks))
		var old scopedAuthorityRepair
		for rep := 0; rep < 3; rep++ {
			for j := 0; j < 2; j++ {
				arm := (rep + j) % 2
				dst, e := OpenStore(t.TempDir())
				must(e)
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				start := time.Now()
				var rr scopedAuthorityRepair
				if arm == 0 {
					e = dst.restoreRepresentationInputs(context.Background(), cfg, rec, &rr)
				} else {
					e = dst.restoreRepresentationInputs2305(context.Background(), cfg, rec, &rr)
				}
				must(e)
				elapsed := time.Since(start)
				runtime.ReadMemStats(&after)
				source := dst.newRepSource(root.Descs, nil)
				env := &repEnv{Src: source, Limits: repProdLimits}
				var rebuilt bytes.Buffer
				n, got, e := env.reconstruct(root.Rep, &rebuilt)
				must(e)
				source.close()
				if n != int64(len(raw)) || got != sum || !bytes.Equal(rebuilt.Bytes(), raw) {
					t.Fatal("native exact lazy result")
				}
				if rr.DigestRequests <= 0 || rr.RecoveredDigests <= 0 {
					t.Fatal("actual peer fetch not exercised", rr)
				}
				if rep == 0 && arm == 0 {
					old = rr
				} else if old.PeerBytes != rr.PeerBytes || old.DigestRequests != rr.DigestRequests || old.RecoveredDigests != rr.RecoveredDigests || old.Requests != rr.Requests {
					t.Fatal("exact physical transfer receipt changed", old, rr)
				}
				t.Logf("arm=%d rep=%d requests=%d peer_bytes=%d recovered=%d alloc=%d live_delta=%d wall=%s", arm, rep, rr.Requests, rr.PeerBytes, rr.RecoveredDigests, after.TotalAlloc-before.TotalAlloc, int64(after.HeapAlloc)-int64(before.HeapAlloc), elapsed)
				must(dst.Close())
			}
		}
	}
}
