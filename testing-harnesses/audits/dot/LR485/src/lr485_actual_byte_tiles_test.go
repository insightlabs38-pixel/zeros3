package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestLR485ActualByteTiles(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "1")
	t.Setenv("ZEROS3_PACK_FDS", "256")
	const n = 2400
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	raw := make([][]byte, n)
	paths := make([]string, n)
	for i := range n {
		paths[i] = fmt.Sprintf("tenant-%d/item-%06d", i%4, i/4)
		width := 1024
		if i%3 == 0 {
			width = 4096
		}
		raw[i] = df72Text(10000+i, width)
		_, e = s.PutObject("b", paths[i], raw[i], "text/plain", map[string]string{"note": "point get holdout"})
		mustOK(t, e)
		if (i+1)%800 == 0 {
			s.sealSegments()
		}
	}
	mustOK(t, s.Close())
	var store [3]*Store
	var server [3]*httptest.Server
	defer lr473ClusterMetadata.Store(false)
	creds := Credentials{AccessKeyID: "AKIALR485LOCAL001", SecretAccessKey: "LR485FixtureOnlyNeverReal012345"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	var baseBytes int64
	type fingerprint struct {
		stored, logical uint32
		codec           byte
	}
	baseRecords := map[[32]byte]fingerprint{}

	for mode := range 3 {
		dir := t.TempDir()
		copyTreeT(t, root, dir)
		lr473ClusterMetadata.Store(mode > 0)
		lr484Tile.Store(0)
		if mode == 2 {
			lr484Tile.Store(4)
			lr485ByteTiles.Store(true)
		}
		startWrite := time.Now()
		var wa, wb runtime.MemStats
		runtime.ReadMemStats(&wa)
		report, e := repackStore(dir, repackOptions{MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, TargetBytes: 2 << 20, Compress: true})
		mustOK(t, e)
		lr484Tile.Store(0)
		lr485ByteTiles.Store(false)
		writeElapsed := time.Since(startWrite)
		runtime.ReadMemStats(&wb)
		t.Logf("LR485-write mode=%d ns=%d alloc=%d", mode, writeElapsed.Nanoseconds(), wb.TotalAlloc-wa.TotalAlloc)
		if report.PacksWritten == 0 {
			t.Fatal("real writer did not run")
		}
		s, e := OpenStore(dir)
		mustOK(t, e)
		defer s.Close()
		v, e := s.Verify(true)
		mustOK(t, e)
		if !v.OK() {
			t.Fatal("verify")
		}
		store[mode] = s
		tmp := httptest.NewServer(NewServer(s, creds, "us-east-1"))
		defer tmp.Close()
		server[mode] = tmp
		st := s.packSnap()
		var size int64
		for _, p := range st.packs {
			size += p.size
			_, entries, e := loadPackFile(p.path)
			mustOK(t, e)
			for _, entry := range entries {
				z := fingerprint{entry.stored, entry.logical, entry.codec}
				if mode == 0 {
					baseRecords[entry.sha] = z
				} else if baseRecords[entry.sha] != z {
					t.Fatal("layout changed per-digest physical codec or length", entry.sha, z, baseRecords[entry.sha])
				}
			}
		}
		if mode == 0 {
			baseBytes = size
		} else if size != baseBytes {
			t.Fatal("tile layout changed pack bytes", size, baseBytes)
		}

		okCount, samePack, samePage := 0, 0, 0
		distances := []int64{}
		h := &packHandles{fds: &s.fds}
		for i, k := range paths {
			if i%3 != 0 {
				continue
			}
			obj, e := s.lookupObject("b", k)
			mustOK(t, e)
			m, e := s.readVerifiedManifestH(obj.manifestUUID, obj.manifestSHA256, h, true)
			mustOK(t, e)
			if len(m.Chunks) != 1 {
				continue
			}
			bodySHA, ok := hexDigest(m.Chunks[0].SHA256)
			if !ok {
				t.Fatal("fixture digest")
			}
			x, ok := st.lookup(obj.manifestSHA256)
			y, ok2 := st.lookup(bodySHA)
			if !ok || !ok2 {
				t.Fatal("fixture has loose data")
			}
			okCount++
			if x.pack == y.pack {
				samePack++
				if x.off>>12 == y.off>>12 {
					samePage++
				}
				d := int64(x.off) - int64(y.off)
				if d < 0 {
					d = -d
				}
				distances = append(distances, d)
			}
		}
		h.close()
		if samePack == 0 || okCount < 600 {
			t.Fatal("insufficient colocated roots", okCount, samePack)
		}
		slices.Sort(distances)
		t.Logf("LR485-place mode=%d single=%d same_pack=%d same_file_4k_page=%d median_file_offset_distance=%d", mode, okCount, samePack, samePage, distances[len(distances)/2])
	}
	defer ma1391ReadWindows.Store(false)
	ma1391ReadWindows.Store(true)
	var compare []byte
	for pair := range 9 {
		for slot := range 3 {
			mode := (pair + slot) % 3
			s, srv := store[mode], server[mode]
			s.purgeReadCaches()
			s.fds.purge()
			a0, w0 := ma1391Accepted.Load(), ma1391Reads.Load()
			t0 := time.Now()
			r := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, "/b?list-type=2&max-keys=1000", nil, nil)
			data, e := io.ReadAll(r.Body)
			mustOK(t, e)
			mustOK(t, r.Body.Close())
			dt := time.Since(t0)
			if r.StatusCode != 200 {
				t.Fatal("LIST status", r.StatusCode)
			}
			if pair == 0 && slot == 0 {
				compare = data
			} else if !bytes.Equal(compare, data) {
				t.Fatal("LIST output changed")
			}
			t.Logf("LR485-list mode=%d pair=%d accept=%d windows=%d ns=%d", mode, pair, ma1391Accepted.Load()-a0, ma1391Reads.Load()-w0, dt.Nanoseconds())
		}
	}
	ma1391ReadWindows.Store(false)
	for _, seq := range []bool{false, true} {
		for _, ranged := range []bool{false, true} {
			for pair := range 7 {
				for slot := range 3 {
					mode := (pair + slot) % 3
					s, srv := store[mode], server[mode]
					s.purgeReadCaches()
					s.fds.purge()
					const count = 64
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					elapsed := make([]time.Duration, count)
					hdr := map[string]string(nil)
					if ranged {
						hdr = map[string]string{"Range": "bytes=200-711"}
					}
					start := time.Now()
					for j := range count {
						i := (j*149 + pair*23) % n
						if seq {
							i = 4 * (j + pair*20)
						}
						t0 := time.Now()
						resp := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, "/b/"+paths[i], nil, hdr)
						data, e := io.ReadAll(resp.Body)
						mustOK(t, e)
						mustOK(t, resp.Body.Close())
						elapsed[j] = time.Since(t0)
						expected := raw[i]
						status := 200
						if ranged {
							expected = expected[200:712]
							status = 206
						}
						if resp.StatusCode != status || !bytes.Equal(data, expected) {
							t.Fatal("GET data mismatch", mode, seq, ranged, i, resp.StatusCode)
						}
					}
					dt := time.Since(start)
					runtime.ReadMemStats(&b)
					slices.Sort(elapsed)
					t.Logf("LR485-get sequential=%t ranged=%t mode=%d pair=%d mean=%d p95=%d alloc=%d", seq, ranged, mode, pair, dt.Nanoseconds()/count, elapsed[(95*count+99)/100-1].Nanoseconds(), (b.TotalAlloc-a.TotalAlloc)/count)
				}
			}
		}
	}
}
