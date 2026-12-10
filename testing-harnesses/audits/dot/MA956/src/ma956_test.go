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

var ma956Mode, ma956BodyCalls, ma956BodyBytes, ma956PackCalls, ma956PackBytes atomic.Int64

type ma956Reads struct {
	r          io.ReaderAt
	calls, ask *atomic.Int64
}

func (r *ma956Reads) ReadAt(p []byte, off int64) (int, error) {
	r.calls.Add(1)
	r.ask.Add(int64(len(p)))
	return r.r.ReadAt(p, off)
}
func ma956CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Stime.Usec
}
func ma956Input(t *testing.T, big int) []byte {
	t.Helper()
	one, e := os.ReadFile("../../ma808/inputs/git.tar.gz")
	mustOK(t, e)
	two, e := os.ReadFile("../../ma808/inputs/libarchive.tar.gz")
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
func TestMA956StoredRange(t *testing.T) {
	for _, target := range []int{64 << 10, 12 << 20} {
		t.Run(fmt.Sprint(target), func(t *testing.T) {
			data := ma956Input(t, target)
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
				t.Logf("MA956 fixture compaction packed=%d looseRemoved=%d", rr.ChunksPacked, rr.LooseRemoved)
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
			cr := Credentials{AccessKeyID: "MA956_LOCAL", SecretAccessKey: "local-fixture-only"}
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
			for _, arm := range []int{0, 1, 2} {
				ma956Mode.Store(int64(arm))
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

				for round := range 5 {
					for j := range 3 {
						arm := (round + j) % 3
						ma956Mode.Store(int64(arm))
						read()
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						offBytes, calls, routes := ma956BodyBytes.Load(), ma956BodyCalls.Load(), l.s.rep.rangeReads.Load()
						packB, packC := ma956PackBytes.Load(), ma956PackCalls.Load()
						const repeat = 4
						var wall, cost int64
						for range repeat {
							// Exclude the verified-chunk cache, but keep OS pages and typed metadata warm.
							l.s.ccache.purge()
							w, cpu := time.Now(), ma956CPU()
							read()
							wall += time.Since(w).Microseconds()
							cost += ma956CPU() - cpu
						}
						runtime.ReadMemStats(&b)
						if target >= 8<<20 && (lane.name == "stored-early" || lane.name == "stored-middle") && ma956PackCalls.Load() == packC {
							t.Fatal("expected actual packed reads")
						}
						if l.s.rep.rangeReads.Load()-routes != repeat {
							t.Fatal("signed zip did not use native range")
						}
						t.Logf("MA956 target=%d lane=%s round=%d arm=%d bytes=%d calls=%d cpu=%d wall=%d B=%d N=%d packedBytes=%d packedCalls=%d", target, lane.name, round, arm, ma956BodyBytes.Load()-offBytes, ma956BodyCalls.Load()-calls, cost, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, ma956PackBytes.Load()-packB, ma956PackCalls.Load()-packC)
					}
				}
			}
		})
	}
	ma956Mode.Store(0)
}
