package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type blockRangeInput1302 struct {
	name   string
	body   []byte
	sums   [][32]byte
	pieces map[[32]byte][]byte
}

func blockRangeSource1302(t *testing.T, path string) blockRangeInput1302 {
	t.Helper()
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	in := blockRangeInput1302{filepath.Base(path), raw, nil, map[[32]byte][]byte{}}
	c := newCDCChunker(bytes.NewReader(raw))
	defer c.release()
	for {
		b, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		sum := sha256.Sum256(b)
		in.sums = append(in.sums, sum)
		in.pieces[sum] = bytes.Clone(b)
	}
	t.Logf("range1302 source=%s bytes=%d sha256=%x chunks=%d unique=%d", in.name, len(raw), sha256.Sum256(raw), len(in.sums), len(in.pieces))
	return in
}
func TestBacklogNativeBlockRange1302(t *testing.T) {
	paths := strings.Split(os.Getenv("ZS_1302_INPUTS"), ":")
	if len(paths) < 3 {
		t.Fatal("three exact source files required")
	}
	var inputs []blockRangeInput1302
	for _, p := range paths {
		inputs = append(inputs, blockRangeSource1302(t, p))
	}
	creds := Credentials{AccessKeyID: "LOCAL1302REMOTE", SecretAccessKey: "OwnedRangeResearchOnly"}
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	oldDisk, oldMem, oldNative, oldLocal, oldSeg := remoteDiskCacheBytes, remoteCacheBytes, nativeColdRecords, nativeColdLocal, smallObjectSegments
	defer func() {
		remoteDiskCacheBytes, remoteCacheBytes, nativeColdRecords, nativeColdLocal, smallObjectSegments = oldDisk, oldMem, oldNative, oldLocal, oldSeg
	}()
	smallObjectSegments = false
	for _, native := range []bool{true, false} {
		for _, log := range []uint8{16, 14, 12} {
			name := fmt.Sprintf("native=%t/log=%d", native, log)
			t.Run(name, func(t *testing.T) {
				nativeColdRecords, nativeColdLocal = native, native
				remoteDiskCacheBytes, remoteCacheBytes = 0, 0
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				var packBytes int64
				for _, in := range inputs {
					batch := make([]compactCandidate, 0, len(in.pieces))
					seen := map[[32]byte]bool{}
					for _, k := range in.sums {
						if seen[k] {
							continue
						}
						seen[k] = true
						batch = append(batch, compactCandidate{sum: k, size: int64(len(in.pieces[k]))})
					}
					comp := newBlockCompressor(true, log)
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					at := time.Now()
					file, es, e := s.stagePack(tierCold, batch, func(k [32]byte) ([]byte, error) {
						p := in.pieces[k]
						if p == nil || sha256.Sum256(p) != k {
							return nil, fmt.Errorf("source mismatch %x", k)
						}
						return p, nil
					}, func(_ compactCandidate, e error) error { return e }, comp)
					if e != nil {
						t.Fatal(e)
					}
					info, e := s.publishPack(tierCold, file, es)
					if e != nil {
						t.Fatal(e)
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&b)
					var dictionaries, stored int64
					codecs := map[byte]int{}
					for _, ent := range es {
						codecs[ent.codec]++
						stored += int64(ent.stored)
						if ent.codec == packCodecNativeDict || ent.codec == packCodecPresetDict || ent.codec == 3 {
							dictionaries += int64(ent.logical)
						}
					}
					packBytes += info.size
					t.Logf("range1302 %s file=%s pack_bytes=%d stored=%d dict_logical=%d codecs=%v publish_ms=%.3f alloc=%d", name, in.name, info.size, stored, dictionaries, codecs, float64(elapsed)/float64(time.Millisecond), b.TotalAlloc-a.TotalAlloc)
					end := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(in.body), true, ingestOptions{size: int64(len(in.body))})
					if e == nil {
						if len(ing.chunks) != len(in.sums) {
							e = fmt.Errorf("native chunk count %d != %d", len(ing.chunks), len(in.sums))
						} else {
							for i, k := range in.sums {
								if ing.chunks[i].SHA256 != fmt.Sprintf("%x", k) {
									e = fmt.Errorf("native chunk %d differs", i)
									break
								}
							}
						}
					}
					if e == nil {
						_, e = s.commitIngested("b", in.name, ing, "application/octet-stream", nil, putCondition{})
					}
					if e != nil {
						ing.finishIngest()
						end()
						t.Fatal(e)
					}
					end()
					for k := range in.pieces {
						v, ok := s.packLookup(k)
						if !ok || v.tier != tierCold {
							t.Fatal("actual native cold placement", in.name, k, v, ok)
						}
					}
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatal("local native deep", e, v.Issues)
				}
				run := func(s *Store, mode string, remote bool) {
					t.Helper()
					// Native trace attributes selected record bytes and inflated logical bytes.
					var stored, decoded, records, runStored, runDecoded, runRecords atomic.Int64
					s.packTrace = &packTrace{OnRun: func(n, st, lo int) { runRecords.Add(int64(n)); runStored.Add(int64(st)); runDecoded.Add(int64(lo)) }, OnRecord: func(_ *[32]byte, _ int32, _ int64, st, lo uint32, _ byte, _, _ int64) {
						stored.Add(int64(st))
						decoded.Add(int64(lo))
						records.Add(1)
					}}
					defer func() { s.packTrace = nil }()
					srv := httptest.NewServer(NewServer(s, creds, "us-east-1"))
					defer srv.Close()
					cfg := syncClientConfig{Endpoint: srv.URL, Creds: creds, Region: "us-east-1"}
					var rs *remoteStore
					if remote {
						rs, e = remoteStoreFor(s.root)
						if e != nil {
							t.Fatal(e)
						}
					}
					for _, in := range inputs {
						for _, job := range []struct {
							label   string
							n       int
							size    int64
							aligned bool
						}{{"uniform4k", 12, 4096, false}, {"aligned4k", 12, 4096, true}, {"uniform64k", 8, 65536, false}, {"whole", 1, int64(len(in.body)), false}} {
							var before RemoteStatsSnapshot
							if remote {
								before = rs.snapshot()
							}
							sb, db, rb := stored.Load(), decoded.Load(), records.Load()
							rsb, rdb, rrb := runStored.Load(), runDecoded.Load(), runRecords.Load()
							var a, b runtime.MemStats
							runtime.GC()
							runtime.ReadMemStats(&a)
							at := time.Now()
							rng := rand.New(rand.NewPCG(1302, uint64(job.size)))
							for i := 0; i < job.n; i++ {
								off := int64(0)
								if job.size < int64(len(in.body)) {
									off = rng.Int64N(int64(len(in.body)) - job.size + 1)
									if job.aligned {
										off = off / 4096 * 4096
									}
								}
								var hdr map[string]string
								status := http.StatusOK
								if job.label != "whole" {
									hdr = map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+job.size-1)}
									status = http.StatusPartialContent
								}
								resp, body, e := cfg.signAndDo(context.Background(), http.MethodGet, "/b/"+in.name, nil, hdr)
								if e != nil || resp.StatusCode != status || !bytes.Equal(body, in.body[off:off+job.size]) {
									t.Fatal("signed exact body", mode, in.name, job.label, off, e, resp)
								}
							}
							dur := time.Since(at)
							runtime.ReadMemStats(&b)
							var gets, origin int64
							if remote {
								after := rs.snapshot()
								gets = after.Gets - before.Gets
								origin = after.GetBytes - before.GetBytes
							}
							t.Logf("range1302 %s mode=%s file=%s trace=%s req=%d requested=%d selected=%d decoded=%d records=%d run_stored=%d run_decoded=%d run_records=%d origin_gets=%d origin_bytes=%d wall_ms=%.3f alloc=%d", name, mode, in.name, job.label, job.n, int64(job.n)*job.size, stored.Load()-sb, decoded.Load()-db, records.Load()-rb, runStored.Load()-rsb, runDecoded.Load()-rdb, runRecords.Load()-rrb, gets, origin, float64(dur)/float64(time.Millisecond), b.TotalAlloc-a.TotalAlloc)
						}
					}
				}
				run(s, "local", false)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				origin, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer origin.Close()
				if e = origin.CreateBucket("remote-packs"); e != nil {
					t.Fatal(e)
				}
				base := NewServer(origin, creds, "us-east-1")
				var shaped atomic.Bool
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if shaped.Load() && r.Method == http.MethodGet {
						time.Sleep(5 * time.Millisecond)
					}
					base.ServeHTTP(w, r)
				}))
				defer srv.Close()
				if e = RemoteInit(dir, remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Region: "us-east-1"}); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				opt := DefaultRemoteOffloadOptions()
				opt.Apply = true
				rep, e := s.remoteOffload(opt)
				if e != nil || rep.Packs < 1 {
					t.Fatal("actual offload", e, rep)
				}
				t.Logf("range1302 %s packed=%d remote_packs=%d objects=%d origin_object_bytes=%d stub_alloc=%d", name, packBytes, rep.Packs, rep.Objects, rep.ObjectBytes, rep.StubBytes)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				packDicts.Lock()
				clear(packDicts.m)
				packDicts.order = nil
				packDicts.Unlock()
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				shaped.Store(true)
				run(s, "remote-cold-nocache-5ms", true)
				shaped.Store(false)
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatal("remote native deep", e, v.Issues)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				remoteCacheBytes = oldMem
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				run(s, "remote-default-cache-first", true)
				run(s, "remote-default-cache-repeat", true)
			})
		}
	}
}
