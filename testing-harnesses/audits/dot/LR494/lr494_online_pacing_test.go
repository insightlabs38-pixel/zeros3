package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"os"
	"path/filepath"

	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

type lr494Sample struct {
	latency, begun, tick, service time.Duration
	burst                         bool
}

func TestLR494OnlinePacing(t *testing.T) {
	g1CDCSpecific(t, "layout")
	const period = 400 * time.Millisecond
	const burstWidth = 190 * time.Millisecond
	const horizon = 3200 * time.Millisecond
	for _, mixed := range []bool{false, true} {
		t.Run(fmt.Sprintf("mixed=%t", mixed), func(t *testing.T) {
			root := t.TempDir()

			want := lr494Corpus(t, mixed)
			keys := len(want)
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i, data := range want {
				_, e = s.PutObject("b", fmt.Sprintf("k-%06d", i), data, "application/octet-stream", nil)
				mustOK(t, e)
				if (i+1)%30 == 0 {
					s.sealSegments()
				}
			}
			s.sealSegments()
			mustOK(t, s.Close())
			type arm struct {
				label      string
				workers    string
				duty       int
				procs      int
				background string
			}
			arms := []arm{
				{"baseline2", "2", -1, 2, ""}, {"unpaced2", "2", 0, 2, ""}, {"serial2", "1", 0, 2, ""},
				{"adaptive2", "2", 0, 2, "adaptive"}, {"fixed2", "2", 0, 2, "fixed"},
				{"baseline4", "2", -1, 4, ""}, {"unpaced4", "2", 0, 4, ""}, {"serial4", "1", 0, 4, ""},
			}
			q := func(x []time.Duration, p int) time.Duration {
				if len(x) == 0 {
					return 0
				}
				slices.Sort(x)
				return x[(len(x)*p+99)/100-1]
			}
			for pair := range 4 {
				for slot := range arms {
					idx := (slot + 2*pair) % len(arms)
					if pair%2 == 1 {
						idx = (len(arms) - 1 - idx)
					}
					a := arms[idx]
					t.Run(fmt.Sprintf("%d/%s", pair, a.label), func(t *testing.T) {
						t.Setenv("ZEROS3_MAINT_WORKERS", a.workers)
						oldProcs := runtime.GOMAXPROCS(a.procs)
						defer runtime.GOMAXPROCS(oldProcs)
						dir := t.TempDir()
						copyTreeT(t, root, dir)
						s := b4OpenMaint(t, dir)
						defer s.Close()
						s.backgroundYield = a.background
						creds := Credentials{AccessKeyID: "AKIALR494LOCAL001", SecretAccessKey: "LR494FixtureOnly012340123401234"}
						signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
						server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
						defer server.Close()
						client := server.Client()
						client.Timeout = 3 * time.Second
						probe := func(k, off int) {
							off %= len(want[k]) - 4096 + 1
							res := doSignedRequest(t, client, server.URL, signer, http.MethodGet, fmt.Sprintf("/b/k-%06d", k), nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+4095)})
							data, e := io.ReadAll(res.Body)
							ce := res.Body.Close()
							if e != nil || ce != nil || res.StatusCode != http.StatusPartialContent || !bytes.Equal(data, want[k][off:off+4096]) {
								t.Errorf("signed range mismatch %d/%d status=%d read=%v close=%v bytes=%d", k, off, res.StatusCode, e, ce, len(data))
							}
						}
						for i := range 24 {
							probe(i*47%keys, i*171)
						}
						start := time.Now().Add(55 * time.Millisecond)
						var wg sync.WaitGroup
						samples := make([][]lr494Sample, 4)
						for w := range samples {
							wg.Go(func() {
								for n := 0; ; n++ {
									tick := time.Duration(n) * 4 * time.Millisecond
									if w == 0 {
										tick = time.Duration(n) * 8 * time.Millisecond
									}
									if tick >= horizon {
										break
									}
									burst := tick%period < burstWidth
									if w != 0 && !burst {
										continue
									}
									time.Sleep(time.Until(start.Add(tick)))
									began := time.Since(start)
									probe((n*37+173*w+13)%keys, (n*171 + w*59))
									ended := time.Since(start)
									samples[w] = append(samples[w], lr494Sample{ended - tick, began, tick, ended - began, burst})
								}
							})
						}
						var rep MaintReport
						var maintainDone time.Duration
						var runErr error
						time.Sleep(time.Until(start))
						if a.duty >= 0 {
							ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
							opt := defaultMaintOptions()
							opt.MaxSourcePacks = 16
							opt.TargetBytes = 2 << 20
							opt.DutyPercent = a.duty
							rep, runErr = s.maintainOnline(ctx, opt)
							maintainDone = time.Since(start)
							cancel()
						}
						wg.Wait()
						mustOK(t, runErr)
						if a.duty >= 0 && (rep.PacksWritten < 1 || rep.PacksRetired < 1 || rep.Deferred != "" || rep.Canceled) {
							t.Fatalf("no actual completed rewrite: %+v", rep)
						}
						var bursts, quiet, firstBurst, firstService, firstLag, allService, allLag, overlap []time.Duration
						var late int
						for _, ss := range samples {
							for _, x := range ss {
								if x.burst {
									bursts = append(bursts, x.latency)
								} else {
									quiet = append(quiet, x.latency)
								}
								allService = append(allService, x.service)
								allLag = append(allLag, x.begun-x.tick)
								if x.tick < burstWidth {
									firstBurst = append(firstBurst, x.latency)
									firstService = append(firstService, x.service)
									firstLag = append(firstLag, x.begun-x.tick)
								}
								if a.duty >= 0 && x.begun < min(maintainDone, horizon) {
									overlap = append(overlap, x.latency)
								}
								if x.latency > 15*time.Millisecond {
									late++
								}
							}
						}
						v, e := s.Verify(true)
						mustOK(t, e)
						if !v.OK() {
							t.Fatalf("verify failed: %+v", v)
						}
						t.Logf("LR494 mixed=%t arm=%s pair=%d workers=%s procs=%d duty=%d burst_n=%d quiet_n=%d burst_p99_us=%d quiet_p99_us=%d first_n=%d first_p99_us=%d first_service_p99_us=%d first_send_lag_p99_us=%d all_service_p99_us=%d all_send_lag_p99_us=%d overlap_n=%d overlap_p99_us=%d miss15ms=%d maint_us=%d pace_us=%d yield_us=%d packs_written=%d packs_retired=%d bytes_written=%d net_reclaimed=%d",
							mixed, a.label, pair, a.workers, a.procs, a.duty, len(bursts), len(quiet), q(bursts, 99).Microseconds(), q(quiet, 99).Microseconds(), len(firstBurst), q(firstBurst, 99).Microseconds(), q(firstService, 99).Microseconds(), q(firstLag, 99).Microseconds(), q(allService, 99).Microseconds(), q(allLag, 99).Microseconds(), len(overlap), q(overlap, 99).Microseconds(), late, maintainDone.Microseconds(), rep.PaceMicros, rep.YieldMicros, rep.PacksWritten, rep.PacksRetired, rep.BytesWritten, rep.NetBytesReclaimed)
					})
				}
			}
		})
	}
}

// Read only regular archive members, never extract paths onto disk.
func lr494Corpus(t *testing.T, mixed bool) [][]byte {
	t.Helper()
	dir := os.Getenv("LR494_INPUT")
	expected := map[string]string{
		"curl-8.23.0.tar.gz":  "e3de77cfa6367083c776a26647fc9f633b538c06c3baa73d931a252ac8f72b49",
		"nginx-1.26.3.tar.gz": "69ee2b237744036e61d24b836668aad3040dda461fe6f570f1787eab570c75aa",
		"jq-1.8.2.tar.gz":     "188d03d029e8242a366d2286f07638924afe997120f6057e606f3c7a33984312",
	}
	names := []string{"curl-8.23.0.tar.gz"}
	count := 801
	if mixed {
		names = []string{"nginx-1.26.3.tar.gz", "jq-1.8.2.tar.gz"}
		count = 326
	}
	var result [][]byte
	for _, n := range names {
		b, e := os.ReadFile(filepath.Join(dir, n))
		mustOK(t, e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != expected[n] {
			t.Fatalf("wrong input archive %s", n)
		}
		zr, e := gzip.NewReader(bytes.NewReader(b))
		mustOK(t, e)
		tr := tar.NewReader(zr)
		for {
			m, e := tr.Next()
			if e == io.EOF {
				break
			}
			mustOK(t, e)
			if !m.FileInfo().Mode().IsRegular() || m.Size < 4096 || m.Size > 131072 {
				continue
			}
			v, e := io.ReadAll(tr)
			mustOK(t, e)
			if int64(len(v)) != m.Size {
				t.Fatal("short regular member")
			}
			result = append(result, v)
		}
		mustOK(t, zr.Close())
	}
	if len(result) != count {
		t.Fatalf("unexpected regular member count %d vs %d", len(result), count)
	}
	return result
}
