//go:build linux

package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLR715NarrowSpanBudgetHoldout(t *testing.T) {
	g1CDCSpecific(t, "layout")
	defer lr715Hold.Store(false)
	oldNative, oldSeg, oldDisk := nativeColdRecords, smallObjectSegments, remoteDiskCacheBytes
	smallObjectSegments, remoteDiskCacheBytes = false, 0
	defer func() { nativeColdRecords, smallObjectSegments, remoteDiskCacheBytes = oldNative, oldSeg, oldDisk }()
	creds := Credentials{AccessKeyID: "AKIALR715TESTONLY000", SecretAccessKey: "LR715SyntheticLoopbackSigningKeyOnly012345"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	for _, tarPath := range []string{"nginx-1.28.3.tar.gz", "curl-8.17.0.tar.gz", "zstd-1.5.7.tar.gz"} {
		t.Run(tarPath, func(t *testing.T) {
			f, e := os.Open(filepath.Join(os.Getenv("LR631_CORPUS"), tarPath))
			mustOK(t, e)
			gz, e := gzip.NewReader(f)
			mustOK(t, e)
			whole, e := io.ReadAll(gz)
			mustOK(t, e)
			mustOK(t, gz.Close())
			mustOK(t, f.Close())
			base := t.TempDir()
			s, e := OpenStore(base)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			type object struct {
				key  string
				body []byte
			}
			objs := make([]object,0,32)
			for i:=range 32 {
				p := i * (len(whole) - (260 << 10)) / 31
				q := whole[p : p+(260<<10)]
				k := fmt.Sprintf("k%02d", i)
				objs = append(objs, object{k, q})
				_, e := s.PutObject("b", k, q, "application/octet-stream", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			s.Close()
			_, e = tierMove(base, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			mustOK(t, e)
			for rep:=range 4 {
				for _, native := range []bool{true} {
					t.Run(fmt.Sprintf("rep-%d-native-%t", rep, native), func(t *testing.T) {
						nativeColdRecords = native
						dir := filepath.Join(t.TempDir(), "store")
						df83Copy(t, base, dir)
						opt := repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, Tier: "cold"}
						result, e := repackStore(dir, opt)
						mustOK(t, e)
						if result.PacksRewritten == 0 {
							t.Fatal("no real cold repack")
						}
						before, e := OpenStore(dir)
						mustOK(t, e)
						codes := df23Codecs(before)
						var oneBlock, largeRecord int
						var logicalSpan int64
						for _, pack := range before.packSnap().packs {
							if pack.open {
								continue
							}
							_, entries, e := loadPackFile(pack.path)
							mustOK(t, e)
							for _, record := range entries {
								if isPackDict(record.codec) {
									continue
								}
								if record.logical <= 1<<nativeBlockLog {
									oneBlock++
								}
								if record.logical > 128<<10 {
									largeRecord++
								}
								logicalSpan += int64(record.logical)
							}
						}
						before.Close()
						if native && codes[packCodecNative] == 0 || !native && (codes[packCodecNative] != 0 || codes[packCodecDeflate] == 0) {
							t.Fatal("cold codec contrast is absent", codes)
						}
						r := newDF22Remote(t)
						proxy := newDF22Net(r.url)
						remote := httptest.NewServer(proxy)
						defer remote.Close()
						defer proxy.client.CloseIdleConnections()
						temp := df23Offload(t, dir, r, remote.URL)
						temp.Close()
						lr715DropRemote(dir)
						for arm:=range 4{
 mode:=(rep+arm)%4
 budget:=int64(0)
 if mode==1{budget=128<<10}
 if mode==2{budget=256<<10}
 held:=budget>0
 lr715Budget.Store(budget)
 lr715Hold.Store(held)
							lr715SpanReset()
							for _, rate := range []int{100} {
								proxy.set(time.Millisecond, rate)
								for _, workers := range []int{8} {
									for _, kind := range []string{"4k","rotated-4k","bursty"} {

										// The experimental cache is global only in this probe. Clear it for
										// every new serving Store/trace, not just for each policy arm, so the
										// cold first wave cannot inherit identical keys from a prior trace.
										lr715SpanReset()
										if lr715SpanBytes() != 0 {
											t.Fatal("range-cache reset is not empty")
										}
										ss, e := OpenStore(dir)
										mustOK(t, e)
										lr715Purge(ss)
										lr715DropRemote(dir)
										rs, e := remoteStoreFor(dir)
										mustOK(t, e)
										ts := httptest.NewServer(NewServer(ss, creds, "us-east-1"))
										c := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 16}, Timeout: 20 * time.Second}
										for seq := range 5 {
											warm := seq > 0
											var index atomic.Uint32
											var wg sync.WaitGroup
											const count = 48
											latency := make([]int64, count)
											errs := make([]error, count)
											old := rs.snapshot()
											oldDemand, oldBackground := rs.lr715Demand.Load(), rs.lr715Background.Load()
											oldPromoted, oldHits, oldSpans := lr715RepeatPromoted.Load(), lr715AlreadyDecoded.Load(), lr715Spans.Load()
											oldSliceHits := lr715SliceHits.Load()
											start, cpu := time.Now(), df72CPU()
											for range workers {
												wg.Go(func() {
													for {
														i := int(index.Add(1)) - 1
														if i >= count {
															return
														}
														chosen := objs[(i*13)%len(objs)]
														want := chosen.body
														req := mustSignedRequest(t, signer, http.MethodGet, ts.URL+"/b/"+chosen.key, nil)
														wantCode := http.StatusOK
														if kind != "whole" {
															a := (i * 19661) % (len(want) - 4096)
															if kind=="rotated-4k" || kind=="bursty"&&i%2==1 {
																a = (a + seq*40973) % (len(want) - 4096)
															}
															req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", a, a+4095))
															want = want[a : a+4096]
															wantCode = http.StatusPartialContent
														}
														t0 := time.Now()
														resp, e := c.Do(req)
														if e != nil {
															errs[i] = e
															continue
														}
														body, e := io.ReadAll(resp.Body)
														resp.Body.Close()
														latency[i] = time.Since(t0).Nanoseconds()
														if e != nil || resp.StatusCode != wantCode || !bytes.Equal(body, want) {
															errs[i] = fmt.Errorf("response %d expected %d length %d/%d err %v", resp.StatusCode, wantCode, len(body), len(want), e)
														}
													}
												})
											}
											wg.Wait()
											cpu, wall := df72CPU()-cpu, time.Since(start)
											for _, e := range errs {
												mustOK(t, e)
											}
											pendingAtEnd := rs.ahead.Load()
											deadline := time.Now().Add(time.Second)
											for rs.ahead.Load() > 0 && time.Now().Before(deadline) {
												time.Sleep(time.Millisecond)
											}
											if rs.ahead.Load() != 0 {
												t.Fatal("background work did not settle")
											}
											delta := remoteStatsDelta(rs.snapshot(), old)
											demand, bg := rs.lr715Demand.Load()-oldDemand, rs.lr715Background.Load()-oldBackground
											if demand+bg > delta.Gets {
												t.Fatal("GET attribution exceeded completed requests")
											}

											slices.Sort(latency)
											if !warm && delta.Gets == 0 {
												t.Fatal("cold wave performed no remote I/O", kind)
											}
											t.Logf("LR715 row source=%s rep=%d native=%t cache=%t mode=%d budget=%d seq=%d dicts=%d native_records=%d deflate_records=%d raw_records=%d one_block=%d over_128k=%d logical=%d mbit=%d workers=%d kind=%s warm=%t requests=%d gets=%d bytes=%d demand=%d background=%d invalidated=%d evictions=%d retries=%d pending_at_end=%d repeat_to_whole=%d slice_hits=%d slice_cache_bytes=%d already_decoded=%d served_spans=%d cpu=%d wall=%d p50=%d p95=%d", tarPath, rep, native, held, mode,budget,seq, codes[packCodecNativeDict], codes[packCodecNative], codes[packCodecDeflate], codes[packCodecRaw], oneBlock, largeRecord, logicalSpan, rate, workers, kind, warm, count, delta.Gets, delta.GetBytes, demand, bg, delta.Invalidated, delta.Evictions, delta.Retries, pendingAtEnd, lr715RepeatPromoted.Load()-oldPromoted, lr715SliceHits.Load()-oldSliceHits, lr715SpanBytes(), lr715AlreadyDecoded.Load()-oldHits, lr715Spans.Load()-oldSpans, cpu, wall, latency[count/2], latency[(count*95+99)/100-1])
										}
										c.CloseIdleConnections()
										ts.Close()
										ss.Close()
										lr715DropRemote(dir)
									}
								}
							}
						}
					})
				}
			}
		})
	}
}

func lr715DropRemote(dir string) {
	if v, ok := remoteStores.LoadAndDelete(filepath.Clean(dir)); ok {
		v.(*remoteStore).http.CloseIdleConnections()
	}
}
func lr715Purge(s *Store) {
	s.purgeReadCaches()
	s.authInvalidate()
	if rc := s.repCache(); rc != nil {
		rc.purge()
	}
	df23ResetCachesMem()
}
