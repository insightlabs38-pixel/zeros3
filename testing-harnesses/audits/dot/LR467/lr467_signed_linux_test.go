package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func lr467Sources(t *testing.T, arc string) []byte {
	f, e := os.Open(arc)
	mustOK(t, e)
	defer f.Close()
	z, e := gzip.NewReader(f)
	mustOK(t, e)
	defer z.Close()
	a := tar.NewReader(z)
	var b bytes.Buffer
	for b.Len() < 1536<<10 {
		h, e := a.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		if h.Typeflag == tar.TypeReg && (strings.HasSuffix(h.Name, ".c") || strings.HasSuffix(h.Name, ".h") || strings.HasSuffix(h.Name, ".jq")) {
			_, e := io.Copy(&b, a)
			mustOK(t, e)
		}
	}
	if b.Len() < 256<<10 {
		t.Fatal("holdout lacks source bytes", b.Len())
	}
	return b.Bytes()
}
func TestLR467SignedCodecHoldout(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, lane := range []struct{ name, archive string }{
		{"curl", "../../lr464/corpus/curl-8.23.0.tar.gz"},
		{"jq", "../../lr464/corpus/jq-1.8.2.tar.gz"},
	} {
		t.Run(lane.name, func(t *testing.T) {
			src := lr467Sources(t, lane.archive)
			const width = 128 << 10
			size := min(12, len(src)/width)
			objs := map[string][]byte{}
			keys := make([]string, size)
			for i := range keys {
				keys[i] = fmt.Sprintf("k-%02d", i)
				objs[keys[i]] = src[i*width : (i+1)*width]
			}
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			b5PutAll(t, s, objs)
			s.sealSegments()
			mustOK(t, s.Close())
			creds := Credentials{AccessKeyID: "AKIALR467LOCALTEST001", SecretAccessKey: "LR467FixtureOnlyNotARealCredential0123456"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
			names := []string{"raw", "deflate", "block32"}
			models := make([]*Store, len(names))
			servers := make([]*httptest.Server, len(names))
			clients := make([]*http.Client, len(names))
			for mode, name := range names {
				dir := t.TempDir()
				copyTreeT(t, root, dir)
				if mode > 0 {
					opt := repackOptions{TargetBytes: 2 << 20}
					if mode == 2 {
						opt.BlockLog = 15
					}
					b5Repack(t, dir, opt)
				}
				r, e := OpenStore(dir)
				mustOK(t, e)
				models[mode] = r
				defer r.Close()
				v, e := r.Verify(true)
				mustOK(t, e)
				if !v.OK() {
					t.Fatal("verify", name)
				}
				var packbytes int64
				var blocks, coded int
				for _, p := range r.packSnap().packs {
					packbytes += p.size
					coded += p.deflated
				}
				for _, loc := range r.packSnap().primaries() {
					if loc.codec == packCodecBlocked {
						blocks++
					}
				}
				if (mode == 1 && coded == 0) || (mode == 2 && blocks == 0) {
					t.Fatal("missing actual codec", name)
				}
				server := httptest.NewServer(NewServer(r, creds, "us-east-1"))
				servers[mode] = server
				defer server.Close()
				clients[mode] = server.Client()
				t.Logf("LR467-store lane=%s mode=%s objects=%d packed=%d coded=%d blocked=%d", lane.name, name, size, packbytes, coded, blocks)
			}
			type probe struct {
				key    string
				off, n int
				full   bool
			}
			rng := rand.New(rand.NewPCG(19, 467))
			for _, mix := range []string{"range-heavy", "whole-control"} {
				arr := make([]probe, 96)
				for i := range arr {
					k := keys[rng.IntN(len(keys))]
					if mix == "whole-control" || i%10 == 0 {
						arr[i] = probe{k, 0, width, true}
					} else {
						ln := 4096
						if i%10 == 1 {
							ln = 65536
						}
						arr[i] = probe{k, rng.IntN(width - ln + 1), ln, false}
					}
				}
				for round := range 6 {
					for arm := range names {
						mode := (round + arm) % len(names)
						models[mode].purgeReadCaches()
						runtime.GC()
						var lat []int64
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						for _, q := range arr {
							var headers map[string]string
							code := http.StatusOK
							if !q.full {
								headers = map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", q.off, q.off+q.n-1)}
								code = http.StatusPartialContent
							}
							start := time.Now()
							resp := doSignedRequest(t, clients[mode], servers[mode].URL, signer, http.MethodGet, "/b/"+q.key, nil, headers)
							got, e := io.ReadAll(resp.Body)
							mustOK(t, e)
							mustOK(t, resp.Body.Close())
							lat = append(lat, time.Since(start).Nanoseconds())
							if resp.StatusCode != code || !bytes.Equal(got, objs[q.key][q.off:q.off+q.n]) {
								t.Fatal("signed response differs", lane.name, names[mode], q, resp.StatusCode)
							}
						}
						runtime.ReadMemStats(&b)
						slices.Sort(lat)
						t.Logf("LR467-read lane=%s mix=%s mode=%s round=%d n=%d p50=%d p95=%d alloc=%d", lane.name, mix, names[mode], round, len(lat), lat[len(lat)/2], lat[(95*len(lat)-1)/100], b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		})
	}
}
