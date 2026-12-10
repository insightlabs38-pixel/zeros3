package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma977PackCalls, ma977PackBytes atomic.Int64

func ma977CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Stime.Usec
}
func ma977Input(t *testing.T, big int) []byte {
	t.Helper()
	one, e := os.ReadFile("../../ma849/archives/curl-8_17_0.tar.gz")
	mustOK(t, e)
	two, e := os.ReadFile("../../ma849/archives/release-1.29.4.tar.gz")
	mustOK(t, e)
	gz, e := gzip.NewReader(bytes.NewReader(one))
	mustOK(t, e)
	plain := make([]byte, 256<<10)
	_, e = io.ReadFull(gz, plain)
	mustOK(t, e)
	mustOK(t, gz.Close())

	var result bytes.Buffer
	z := zip.NewWriter(&result)
	for _, fixture := range []struct {
		name string
		kind uint16
		body []byte
	}{
		{"release-curl", zip.Store, one[:min(big, len(one))]},
		{"release-nginx", zip.Store, two[:min(big, len(two))]},
		{"release-tar-prefix", zip.Deflate, plain},
		{"small-leaf", zip.Store, two[:512]},
	} {
		w, e := z.CreateHeader(&zip.FileHeader{Name: fixture.name, Method: fixture.kind})
		mustOK(t, e)
		_, e = w.Write(fixture.body)
		mustOK(t, e)
	}
	for ix := range 10 {
		w, e := z.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("proof-leaf-%02d", ix), Method: zip.Deflate})
		mustOK(t, e)
		_, e = w.Write(plain[ix*2048 : ix*2048+8192])
		mustOK(t, e)
	}
	mustOK(t, z.Close())
	return result.Bytes()
}
func TestMA977StoredRange(t *testing.T) {
	for _, target := range []int{64 << 10, 12 << 20} {
		t.Run(fmt.Sprint(target), func(t *testing.T) {
			data := ma977Input(t, target)
			l := newAuthLab(t)
			l.put("sample.zip", data)
			root, canon, e := l.s.repConstructCanon(l.man("sample.zip"), nil, 0, nil, false)
			mustOK(t, e)
			defer canon.close()
			source := l.s.newRepSource(root.Descs, nil)
			defer source.close()
			canonical, e := io.ReadAll(io.NewSectionReader(canon.File, 0, canon.Size))
			mustOK(t, e)
			id, e := g1Pin(l.s, canonical)
			mustOK(t, e)
			if id != canon.SHA {
				t.Fatal("wrong canonical body")
			}
			e0 := &repEnv{Src: source, Limits: repProdLimits, Cache: newRepReadCache(repReadCacheBytes), Body: func(k [32]byte, n int64) (io.ReaderAt, error) {
				if k != canon.SHA || n != canon.Size {
					return nil, errRepMissing
				}
				return canon.File, nil
			}}
			mustOK(t, l.s.authPublish(&authRecord{SHA: sha256.Sum256(data), Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Depth: 1, Bases: []xdBaseRef{{SHA: canon.SHA, Size: canon.Size}}, Sketch: make([]uint64, 16)}))
			source.close()
			l.offline(func() {
				opt := repSmallCompact()
				opt.PackSmall = true
				rr, e := compactStore(l.dir, opt)
				mustOK(t, e)
				t.Logf("MA977 fixture compaction packed=%d looseRemoved=%d", rr.ChunksPacked, rr.LooseRemoved)
			})
			pin, e := l.s.authLoad(canon.SHA)
			mustOK(t, e)
			if pin == nil || len(pin.Pieces) == 0 {
				t.Fatal("missing canonical pin fixtures")
			}
			for _, piece := range pin.Pieces {
				if _, ok := l.s.packLookup(piece.SHA); !ok {
					t.Fatal("canonical piece not packed")
				}
			}
			liveSource := l.s.newRepSource(root.Descs, nil)
			defer liveSource.close()
			e0.Src = liveSource
			cr := Credentials{AccessKeyID: "MA977_LOCAL", SecretAccessKey: "local-fixture-only"}
			sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
			defer srv.Close()

			c, e := e0.open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindZip {
				t.Fatal("expected native zip")
			}
			segs, e := zipParse(c)
			mustOK(t, e)
			var stored, deflate []zipSeg
			for _, s := range segs {
				switch s.kind {
				case zipSegStored:
					stored = append(stored, s)
				case zipSegDeflate:
					deflate = append(deflate, s)
				}
			}
			if len(stored) < 3 || len(deflate) == 0 {
				t.Fatalf("missing ZIP shapes %d/%d", len(stored), len(deflate))
			}
			{
				var out bytes.Buffer
				n, d, e := e0.reconstruct(root.Rep, &out)
				mustOK(t, e)
				if n != int64(len(data)) || d != sha256.Sum256(data) || !bytes.Equal(out.Bytes(), data) {
					t.Fatal("native ZIP whole replay differs")
				}
			}
			for _, lane := range []struct {
				name   string
				off, n int64
			}{
				{"stored-early", stored[0].out + 307, 4096}, {"stored-middle", stored[1].out + stored[1].outLen/2, 4096},
				{"header-to-stored", stored[0].out - 23, 4096}, {"deflate", deflate[0].out + 103, 4096},
				{"stored-tail-many", stored[1].out + stored[1].outLen - 4096, deflate[8].out + deflate[8].outLen - (stored[1].out + stored[1].outLen - 4096)},
				{"deflate-first-many", deflate[0].out + 103, deflate[8].out + deflate[8].outLen - (deflate[0].out + 103)},
				{"raw-directory", int64(len(data) - 42), 37}, {"tiny-stored", stored[2].out + 8, 96},
			} {
				end := lane.off + lane.n - 1
				header := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lane.off, end)}
				crange := fmt.Sprintf("bytes %d-%d/%d", lane.off, end, len(data))
				read := func() {
					res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/sample.zip", nil, header)
					out, e := io.ReadAll(res.Body)
					res.Body.Close()
					mustOK(t, e)
					if res.StatusCode != 206 || res.Header.Get("Content-Range") != crange || !bytes.Equal(out, data[lane.off:lane.off+lane.n]) {
						t.Fatal("signed ZIP range differs")
					}
				}

				for round := range 2 {
					{
						arm := os.Getenv("MA977_ARM")
						if arm == "" {
							panic("MA977 arm required")
						}
						read()
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)

						routes := l.s.rep.rangeReads.Load()
						packB, packC := ma977PackBytes.Load(), ma977PackCalls.Load()
						const repeat = 4
						var wall, cost int64
						for range repeat {
							// Exclude the verified-chunk cache, but keep OS pages and typed metadata warm.
							l.s.ccache.purge()
							w, cpu := time.Now(), ma977CPU()
							read()
							wall += time.Since(w).Microseconds()
							cost += ma977CPU() - cpu
						}
						runtime.ReadMemStats(&b)
						if target >= 8<<20 && (lane.name == "stored-early" || lane.name == "stored-middle") && ma977PackCalls.Load() == packC {
							t.Fatal("expected actual packed reads")
						}
						if l.s.rep.rangeReads.Load()-routes != repeat {
							t.Fatal("signed zip did not use native range")
						}
						t.Logf("MA977 target=%d lane=%s round=%d arm=%s cpu=%d wall=%d B=%d N=%d packedBytes=%d packedCalls=%d", target, lane.name, round, arm, cost, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, ma977PackBytes.Load()-packB, ma977PackCalls.Load()-packC)
					}
				}
			}
		})
	}

}

func ma977Archive(t *testing.T, filename string, mixed bool) []byte {
	t.Helper()
	f, e := os.Open(filename)
	mustOK(t, e)
	defer f.Close()
	r, e := gzip.NewReader(f)
	mustOK(t, e)
	defer r.Close()
	plain := make([]byte, 2<<20)
	_, e = io.ReadFull(r, plain)
	mustOK(t, e)
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	start := 0
	for j := range 72 {
		size := 16<<10 + (j%11)*2048
		end := min(len(plain), start+size)
		mode := uint16(zip.Store)
		if mixed && j%7 == 1 {
			mode = zip.Deflate
		}
		w, e := zw.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("entry/%03d", j), Method: mode})
		mustOK(t, e)
		_, e = w.Write(plain[start:end])
		mustOK(t, e)
		start = end
	}
	mustOK(t, zw.Close())
	return out.Bytes()
}

func TestMA977StoredFanoutPeer(t *testing.T) {
	arm := os.Getenv("MA977_ARM")
	if arm == "" {
		t.Fatal("MA977 arm required")
	}
	l := newAuthLab(t)
	raw := ma977Archive(t, "../../ma849/archives/curl-8_17_0.tar.gz", false)
	l.put("fanout.zip", raw)
	root, can, e := l.s.repConstructCanon(l.man("fanout.zip"), nil, 0, nil, false)
	mustOK(t, e)
	body, e := io.ReadAll(io.NewSectionReader(can.File, 0, can.Size))
	mustOK(t, e)
	id, e := g1Pin(l.s, body)
	mustOK(t, e)
	if id != can.SHA {
		t.Fatal("canonical digest mismatch")
	}
	mustOK(t, l.s.authPublish(&authRecord{SHA: sha256.Sum256(raw), Size: int64(len(raw)), Gen: 1, Form: authFormRep, Root: root, Depth: 1, Bases: []xdBaseRef{{SHA: id, Size: can.Size}}, Sketch: make([]uint64, 16)}))
	can.close()
	l.offline(func() { o := repSmallCompact(); o.PackSmall = true; _, e := compactStore(l.dir, o); mustOK(t, e) })
	cr := Credentials{AccessKeyID: "MA977_PEER", SecretAccessKey: "local-fixture-only"}
	sig := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
	srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
	defer srv.Close()
	for round := range 2 {
		for _, lane := range []struct {
			name string
			n    int
		}{{"stored-full", 0}, {"stored-fragment", 384 << 10}} {
			get := func() {
				h := map[string]string{}
				want := raw
				status := 200
				if lane.n != 0 {
					h["Range"] = fmt.Sprintf("bytes=0-%d", lane.n-1)
					want = raw[:lane.n]
					status = 206
				}
				res := doSignedRequest(t, srv.Client(), srv.URL, sig, http.MethodGet, "/b/fanout.zip", nil, h)
				got, e := io.ReadAll(res.Body)
				res.Body.Close()
				mustOK(t, e)
				if res.StatusCode != status || !bytes.Equal(got, want) {
					t.Fatal("raw-only signed peer response changed")
				}
			}
			get()
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			bb, cc := ma977PackBytes.Load(), ma977PackCalls.Load()
			routes := l.s.rep.rangeReads.Load()
			start, c := time.Now(), ma977CPU()
			for range 4 {
				get()
			}
			w, cpu := time.Since(start).Microseconds(), ma977CPU()-c
			runtime.ReadMemStats(&z)
			if lane.n > 0 && l.s.rep.rangeReads.Load()-routes != 4 {
				t.Fatal("wrong native range")
			}
			t.Logf("MA977 target=0 lane=%s round=%d arm=%s cpu=%d wall=%d B=%d N=%d packedBytes=%d packedCalls=%d", lane.name, round, arm, cpu, w, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, ma977PackBytes.Load()-bb, ma977PackCalls.Load()-cc)
		}
	}
}
