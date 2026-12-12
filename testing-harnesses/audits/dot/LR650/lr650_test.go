package main

import (
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func lr650PublishHotCopy(t *testing.T, s *Store, m manifestV1) int64 {
	t.Helper()
	seen := map[[32]byte]bool{}
	var sums [][32]byte
	for _, c := range m.Chunks {
		sum, e := decodeHexSHA256(c.SHA256)
		if e != nil {
			t.Fatal(e)
		}
		if seen[sum] {
			continue
		}
		seen[sum] = true
		if loc, ok := s.packLookup(sum); ok && loc.tier == tierHot {
			continue
		}
		sums = append(sums, sum)
	}
	if len(sums) == 0 {
		return 0
	}
	makePack, e := s.newPackBuilder(tierHot, nil, len(sums))
	if e != nil {
		t.Fatal(e)
	}
	defer makePack.Abort()
	var bytes int64
	for _, sum := range sums {
		b, e := s.casRead(sum)
		if e != nil || sha256.Sum256(b) != sum {
			t.Fatal("verified archive payload", e)
		}
		bytes += int64(len(b))
		if bytes > 1<<20 {
			t.Fatal("small shadow copy budget exceeded")
		}
		makePack.Add(sum, b)
	}
	f, entries, e := makePack.Finish()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.publishPack(tierHot, f, entries); e != nil {
		t.Fatal(e)
	}
	return bytes
}
func TestLR650CurrentRepeatHistoricalPromotionLifecycle(t *testing.T) {
	oldAhead := remoteReadahead
	defer func() { remoteReadahead = oldAhead }()
	remote := newDF22Remote(t)
	for _, lane := range []string{"curl", "zstd"} {
		tarballs, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), lane+"-*.tar.gz"))
		if e != nil || len(tarballs) != 4 {
			t.Fatal("fixture inputs not present", len(tarballs), e)
		}
		var wantOld [][]byte
		for _, name := range tarballs[:3] {
			b, e := os.ReadFile(name)
			if e != nil || len(b) < 685073 {
				t.Fatal(e, len(b))
			}
			wantOld = append(wantOld, b[:685073])
		}
		for _, mode := range []string{"stock", "stock-shadow", "copy-no-ahead", "maintenance-no-ahead"} {
			shadow := mode != "stock"
			name := lane + "-" + mode
			t.Run(name, func(t *testing.T) {
				// LR642_EXT4 also names this lane's disposable workspace.
				dir, want, _ := lr642Seed(t, lane)
				df22Init(t, dir, remote, "repeat-history-"+name)
				var reads, writes atomic.Int64
				proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
					body := strings.Contains(q.URL.Path, "/packs/") || strings.Contains(q.URL.Path, "/bundles/")
					if body && q.Method == http.MethodGet {
						w = &lr642CountResponse{ResponseWriter: w, n: &reads}
					}
					if body && q.Method == http.MethodPut && q.Body != nil {
						q.Body = &lr642CountReadCloser{q.Body, &writes}
					}
					df38Forward(w, q, remote.url)
				}))
				defer proxy.Close()
				df38Repoint(t, dir, proxy.URL)
				opt := rebalanceOptions{Apply: true, TargetBytes: defaultPackTargetBytes, Compress: true, Offload: true}
				initial, e := tierRebalance(dir, opt)
				if e != nil || initial.Offload == nil || initial.Offload.Packs == 0 {
					t.Fatalf("initial history placement %v", e)
				}
				const k = "part-000"
				start := lr642FileBlocks(t, dir)
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				h := historyFor(t, s, "b", k)
				if len(h) != 3 {
					t.Fatalf("four release versions required, old %d", len(h))
				}
				ids := []string{h[0].versionID, h[1].versionID, h[2].versionID}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				var totalGet, totalPut int64
				for i, version := range ids {
					closeRemoteStore(dir)
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					r0, w0 := reads.Load(), writes.Load()
					_, m, e := s.RestoreObjectVersion("b", k, version)
					if e != nil {
						t.Fatal(e)
					}
					var copied, copyGET int64
					if shadow {
						rs, err := remoteStoreFor(dir)
						if err != nil {
							t.Fatal(err)
						}
						df80Idle(t, rs)
						rcopy := reads.Load()
						remoteReadahead = mode == "stock-shadow"
						copied = lr650PublishHotCopy(t, s, m)
						if duplicate := lr650PublishHotCopy(t, s, m); duplicate != 0 {
							t.Fatal("repeating same warm copy was not a no-op")
						}
						df80Idle(t, rs)
						copyGET = reads.Load() - rcopy
					}
					remoteReadahead = mode != "maintenance-no-ahead"
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					res, e := tierRebalance(dir, opt)
					if e != nil || !res.LiveSetOK || res.Offload == nil {
						t.Fatalf("existing placement policy: %v", e)
					}
					remoteReadahead = true
					wireGET, wirePUT := reads.Load()-r0, writes.Load()-w0
					totalGet += wireGET
					totalPut += wirePUT
					after := lr642FileBlocks(t, dir)
					closeRemoteStore(dir)
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					check := reads.Load()
					lr642SignedCurrent(t, s, k, wantOld[i])
					if reads.Load() != check {
						t.Fatal("promoted part not local after ordinary placement")
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					objects := len(df38PayloadKeys(t, dir))
					t.Logf("LR650 row %s round=%d copied=%d copy_get=%d maintenance_get=%d maintenance_put=%d cumulative_get=%d cumulative_put=%d local_delta=%d payload_objects=%d actual_new_packs=%d",
						name, i, copied, copyGET, wireGET, wirePUT, totalGet, totalPut, after-start, objects, res.Offload.Packs)
				}
				want[k] = wantOld[2]
				artDir, e := os.MkdirTemp(os.Getenv("LR642_EXT4"), "repeat-history-audit-")
				if e != nil {
					t.Fatal(e)
				}
				defer os.RemoveAll(artDir)
				art, dst := filepath.Join(artDir, "backup"), filepath.Join(artDir, "local")
				df38Backup(t, dir, art)
				if _, e = RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: dst, Mode: "local"}); e != nil {
					t.Fatal(e)
				}
				df38Read(t, dst, want)
			})
		}
	}
}
