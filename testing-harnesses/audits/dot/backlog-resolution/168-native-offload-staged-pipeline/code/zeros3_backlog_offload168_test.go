package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

type offload168Proxy struct {
	url                string
	client             *http.Client
	rate, delay        atomic.Int64
	up, down           scan156Bucket
	putBytes, getBytes atomic.Int64
}

func (x *offload168Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var body bytes.Buffer
	buf := make([]byte, 256<<10)
	for {
		n, e := io.ReadFull(r.Body, buf)
		if n > 0 {
			x.up.wait(n, x.rate.Load())
			body.Write(buf[:n])
			x.putBytes.Add(int64(n))
		}
		if e != nil {
			break
		}
	}
	time.Sleep(time.Duration(x.delay.Load()))
	q, e := http.NewRequestWithContext(r.Context(), r.Method, x.url+r.URL.RequestURI(), bytes.NewReader(body.Bytes()))
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	q.Header = r.Header.Clone()
	q.Host = r.Host
	resp, e := x.client.Do(q)
	if e != nil {
		http.Error(w, e.Error(), 502)
		return
	}
	defer resp.Body.Close()
	for k, v := range resp.Header {
		w.Header()[k] = v
	}
	w.WriteHeader(resp.StatusCode)
	for {
		n, e := io.ReadFull(resp.Body, buf)
		if n > 0 {
			x.down.wait(n, x.rate.Load())
			if r.Method == http.MethodGet {
				x.getBytes.Add(int64(n))
			}
			if _, err := w.Write(buf[:n]); err != nil {
				return
			}
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
		if e != nil {
			return
		}
	}
}
func TestBacklogOffload168(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	var rows [][]byte
	seen := map[[32]byte]bool{}
	for _, path := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3"} {
		b, e := os.ReadFile(filepath.Join(root, path))
		if e != nil {
			t.Fatal(e)
		}
		for off := 0; off+64<<10 <= len(b) && len(rows) < 256; off += 64 << 10 {
			q := b[off : off+64<<10]
			h := sha256.Sum256(q)
			if !seen[h] {
				seen[h] = true
				rows = append(rows, q)
			}
		}
	}
	if len(rows) != 256 {
		t.Fatal("fixture rows")
	}
	creds := Credentials{AccessKeyID: "LOCALOFFLOAD168TEST", SecretAccessKey: "OwnedLoopbackOnly168Fixture"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	expected := map[int64][5]int64{}
	for _, mbit := range []int64{100, 1000} {
		for rep := 0; rep < 2; rep++ {
			for k := 0; k < 2; k++ {
				pipelined := (rep+k)%2 == 1
				t.Run(fmt.Sprintf("%d/%d/%t", mbit, rep, pipelined), func(t *testing.T) {
					backend, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					defer backend.Close()
					if e = backend.CreateBucket("remote-packs"); e != nil {
						t.Fatal(e)
					}
					origin := httptest.NewServer(NewServer(backend, creds, "us-east-1"))
					defer origin.Close()
					px := &offload168Proxy{url: origin.URL, client: &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 32}}}
					srv := httptest.NewServer(px)
					defer srv.Close()
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					if e = RemoteInit(dir, remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Prefix: "offload168", Region: "us-east-1"}); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer func() { s.Close() }()
					rs, e := remoteStoreFor(dir)
					if e != nil {
						t.Fatal(e)
					}
					groups := make([][]offloadMember, 4)
					sums := map[string][32]byte{}
					for i := 0; i < 8; i++ {
						p, e := s.newPackBuilder(tierCold, nil, 32)
						if e != nil {
							t.Fatal(e)
						}
						for _, q := range rows[i*32 : (i+1)*32] {
							p.Add(sha256.Sum256(q), q)
						}
						path, entries, e := p.Finish()
						if e != nil {
							t.Fatal(e)
						}
						info, e := s.publishPack(tierCold, path, entries)
						if e != nil {
							t.Fatal(e)
						}
						raw, e := os.ReadFile(info.path)
						if e != nil {
							t.Fatal(e)
						}
						sums[info.path] = sha256.Sum256(raw)
						groups[i/2] = append(groups[i/2], offloadMember{info: info})
					}
					px.rate.Store(mbit * 1000000 / 8)
					px.delay.Store(int64(80 * time.Millisecond))
					before := rs.snapshot()
					at, cpu := time.Now(), heat93CPU()
					var uploaded, verified, stubs int64
					checkLease := func() error {
						l := s.tryReaderLease()
						if l == nil {
							return errOffloadShared
						}
						l.release()
						return nil
					}
					if !pipelined {
						for _, g := range groups {
							if e = checkLease(); e != nil {
								t.Fatal(e)
							}
							n, v, z, e := s.offloadObject(t.Context(), rs, g, true)
							if e != nil {
								t.Fatal(e)
							}
							uploaded += n
							verified += v
							stubs += z
						}
					} else {
						// Bounded two-group staging. Publish exactly in original group order; at most one
						// additional staged group while a prior group commits. Cancel and close all remaining stages on failure.
						ctx, cancel := context.WithCancel(t.Context())
						defer cancel()
						type receipt struct {
							p    *offload168Prepared
							n, v int64
							e    error
						}
						ch := make([]chan receipt, len(groups))
						started := 0
						consumed := 0
						start := func(i int) {
							ch[i] = make(chan receipt, 1)
							started++
							if e := checkLease(); e != nil {
								ch[i] <- receipt{e: e}
								return
							}
							go func() {
								p, n, v, e := s.offload168Stage(ctx, rs, groups[i])
								ch[i] <- receipt{p, n, v, e}
							}()
						}
						defer func() {
							cancel()
							for i := consumed; i < started; i++ {
								if r := <-ch[i]; r.p != nil {
									r.p.close()
								}
							}
						}()
						start(0)
						start(1)
						for i := range groups {
							r := <-ch[i]
							consumed++
							if r.e != nil {
								t.Fatal(r.e)
							}
							n, v, z, e := s.offload168Publish(r.p, true)
							if e != nil {
								t.Fatal(e)
							}
							if n != r.n || v != r.v {
								t.Fatal("receipt counts")
							}
							uploaded += n
							verified += v
							stubs += z
							if i+2 < len(groups) {
								start(i + 2)
							}
						}
					}
					wall, used := time.Since(at), heat93CPU()-cpu
					d := remoteStatsDelta(rs.snapshot(), before)
					t.Logf("mbit=%d rep=%d pipeline=%t wall=%s CPU=%s uploaded=%d verified=%d stub_allocated=%d GETs=%d GETbytes=%d PUTs=%d PUTbytes=%d HEADs=%d proxy_up=%d proxy_down=%d", mbit, rep, pipelined, wall, used, uploaded, verified, stubs, d.Gets, d.GetBytes, d.Puts, d.PutBytes, d.Heads, px.putBytes.Load(), px.getBytes.Load())
					// Readback is complete, and normal stub/index verification legitimately
					// performs additional ranged reads. Preserve the actual full-body proof and
					// account for all those transport bytes separately.
					if verified != uploaded || d.PutBytes != uploaded || d.GetBytes < verified || d.GetBytes != px.getBytes.Load() || d.PutBytes != px.putBytes.Load() {
						t.Fatal("full verification bytes differ")
					}
					v := [5]int64{uploaded, verified, d.GetBytes, d.Puts, d.Gets}
					if old, ok := expected[mbit]; ok && old != v {
						t.Fatalf("transfer geometry differs %v vs %v", old, v)
					}
					expected[mbit] = v
					// Exact checks outside shaped timing; actual native stub read after reopen and one native recall.
					px.rate.Store(0)
					px.delay.Store(0)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					for _, g := range groups {
						for _, m := range g {
							f, e := openPackScan(m.info.path)
							if e != nil {
								t.Fatal(e)
							}
							h := sha256.New()
							n, e := io.Copy(h, struct{ io.Reader }{f})
							f.Close()
							want := sums[m.info.path]
							if e != nil || n != m.info.size || !bytes.Equal(h.Sum(nil), want[:]) {
								t.Fatal("reopen exact pack", e)
							}
						}
					}
					target := groups[0][0].info.path
					found := false
					for _, p := range s.packSnap().packs {
						if p.path == target {
							found = true
							if e = s.recallPack(p); e != nil {
								t.Fatal(e)
							}
							break
						}
					}
					if !found {
						t.Fatal("recall target")
					}
					raw, e := os.ReadFile(target)
					if e != nil || sha256.Sum256(raw) != sums[target] {
						t.Fatal("actual recalled pack differs", e)
					}
				})
			}
		}
	}
}
