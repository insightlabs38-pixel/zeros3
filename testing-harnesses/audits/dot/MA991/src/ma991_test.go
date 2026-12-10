package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma991Fan, ma991PackCalls, ma991PackBytes atomic.Int64

func TestMA991SQLiteFanoutSigned(t *testing.T) {
	g1CDCSpecific(t, "storelevel")
	useLooseLayout(t, "make compaction decide layout for matched SQLite control")
	for _, input := range []struct{ name, path string }{{"current", "../../ma982/data/current-4096.db"}, {"overflow", "../../ma967/data/overflow-4096.db"}} {
		const ps = 4096
		t.Run(input.name, func(t *testing.T) {
			data, e := os.ReadFile(input.path)
			mustOK(t, e)
			sha := sha256.Sum256(data)
			type fixture struct {
				lab              *repLab
				server           *httptest.Server
				root             [32]byte
				nodes, rootBytes int
			}
			points := map[int]fixture{}
			c := Credentials{AccessKeyID: "MA991_LOCAL", SecretAccessKey: "local-fixture-only"}
			sgn := testSigner{accessKey: c.AccessKeyID, secretKey: c.SecretAccessKey, region: "us-east-1"}
			fanouts := []int64{64, 64, 32}
			for arm, fan := range fanouts {
				ma991Fan.Store(fan)
				l := newRepLab(t, repModePrefer)
				l.put("db.sqlite", data)
				ent, man := l.manifest("db.sqlite")
				rr, e := l.s.loadRepRoot(ent.manifestUUID)
				mustOK(t, e)
				src := l.s.newRepSource(rr.Descs, nil)
				env := &repEnv{Src: src, Limits: repProdLimits}
				call, e := env.open(rr.Rep)
				mustOK(t, e)
				rc, e := sqliteOf(call)
				mustOK(t, e)
				if rc.fanout != int(fan) || rc.pageSize != ps {
					t.Fatal("unexpected actual native node fanout", fan, rc.fanout, rc.pageSize)
				}
				nodeCount := len(call.Rep.Members)
				wire, e := call.Rep.marshal()
				mustOK(t, e)
				src.close()
				q, e := l.s.repOpenReader(man, byteRange{0, int64(len(data) - 1)})
				mustOK(t, e)
				if q == nil || sha256.Sum256(repCollectReader(t, q)) != sha {
					t.Fatal("wrong native whole replay", fan)
				}
				l.offline(func() {
					opt := repSmallCompact()
					opt.PackSmall = true
					r, e := compactStore(l.dir, opt)
					mustOK(t, e)
					if r.ChunksPacked == 0 {
						t.Fatal("fixture compaction did not pack records")
					}
				})
				srv := httptest.NewServer(NewServer(l.s, c, "us-east-1"))
				defer srv.Close()
				points[arm] = fixture{l, srv, rr.Rep, nodeCount, len(wire)}
				var apparent, allocated int64
				files := 0
				e = filepath.WalkDir(l.dir, func(_ string, x os.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if x.IsDir() {
						return nil
					}
					info, e := x.Info()
					if e != nil {
						return e
					}
					apparent += info.Size()
					files++
					if st, ok := info.Sys().(*syscall.Stat_t); ok {
						allocated += st.Blocks * 512
					}
					return nil
				})
				mustOK(t, e)
				t.Logf("MA991 types fixture=%s arm=%d fan=%d notes=%d rootBytes=%d apparent=%d allocated=%d files=%d sha=%x rep=%x", input.name, arm, fan, nodeCount, len(wire), apparent, allocated, files, sha, rr.Rep)
			}
			for round := range 5 {
				for ab := range fanouts {
					arm := (round + ab) % 3
					fan := fanouts[arm]
					p := points[arm]
					for _, fresh := range []bool{false, true} {
						for _, lane := range []struct {
							name string
							n    int
						}{{"sparse-4k", 4096}, {"cross-4k", 4096}, {"wide-64k", 64 << 10}} {
							var obs, bytesObs, callsObs []int64
							const count = 24
							if !fresh {
								hdr := map[string]string{"Range": "bytes=117-4212"}
								x := doSignedRequest(t, p.server.Client(), p.server.URL, sgn, http.MethodGet, "/b/db.sqlite", nil, hdr)
								got, e := io.ReadAll(x.Body)
								x.Body.Close()
								mustOK(t, e)
								if x.StatusCode != 206 || !bytes.Equal(got, data[117:4213]) {
									t.Fatal("explicit warm-up failed")
								}
							}
							runtime.GC()
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							route0 := p.lab.s.rep.rangeReads.Load()
							for j := range count {
								off := ((round*613 + j*22637) % (len(data) - lane.n))
								if lane.name == "cross-4k" {
									off = ps*64*(j%((len(data)-lane.n)/(64*ps)-1)+1) - 17
								}
								if off < 0 || off+lane.n > len(data) {
									t.Fatal("lane outside file")
								}
								header := fmt.Sprintf("bytes=%d-%d", off, off+lane.n-1)
								rangeHeader := fmt.Sprintf("bytes %d-%d/%d", off, off+lane.n-1, len(data))
								if fresh {
									p.lab.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
								}
								p.lab.s.ccache.purge()
								b0, c0 := ma991PackBytes.Load(), ma991PackCalls.Load()
								start := time.Now()
								res := doSignedRequest(t, p.server.Client(), p.server.URL, sgn, http.MethodGet, "/b/db.sqlite", nil, map[string]string{"Range": header})
								b, e := io.ReadAll(res.Body)
								res.Body.Close()
								mustOK(t, e)
								if res.StatusCode != 206 || res.Header.Get("Content-Range") != rangeHeader || !bytes.Equal(b, data[off:off+lane.n]) {
									t.Fatal("exact signed SQLite mismatch", ps, fan, lane.name)
								}
								obs = append(obs, time.Since(start).Nanoseconds())
								bytesObs = append(bytesObs, ma991PackBytes.Load()-b0)
								callsObs = append(callsObs, ma991PackCalls.Load()-c0)
							}
							if p.lab.s.rep.rangeReads.Load()-route0 != count {
								t.Fatal("wrong native signed route", ps, fan, lane.name)
							}
							runtime.ReadMemStats(&z)
							q95 := func(x []int64) int64 {
								sort.Slice(x, func(i, j int) bool { return x[i] < x[j] })
								return x[(len(x)*95-1)/100]
							}
							t.Logf("MA991 fixture=%s ps=%d arm=%d fan=%d fresh=%v lane=%s round=%d B=%d latency95=%d local95=%d calls95=%d", input.name, ps, arm, fan, fresh, lane.name, round, z.TotalAlloc-a.TotalAlloc, q95(obs), q95(bytesObs), q95(callsObs))
						}
					}
				}
			}
		})
	}
	ma991Fan.Store(64)
}
