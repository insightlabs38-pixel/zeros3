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

var ma968Mode, ma968BodyCalls, ma968BodyBytes, ma968PackCalls, ma968PackBytes atomic.Int64

type ma968Reads struct {
	r          io.ReaderAt
	calls, ask *atomic.Int64
}

func (r *ma968Reads) ReadAt(p []byte, off int64) (int, error) {
	r.calls.Add(1)
	r.ask.Add(int64(len(p)))
	return r.r.ReadAt(p, off)
}
func ma968CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Stime.Usec
}
func ma968Input(t *testing.T, big int) []byte {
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

	inflate := func(in []byte) []byte {
		g, e := gzip.NewReader(bytes.NewReader(in))
		mustOK(t, e)
		defer g.Close()
		b, e := io.ReadAll(io.LimitReader(g, int64(big)))
		mustOK(t, e)
		if len(b) < big {
			t.Fatal("short source tar", len(b), big)
		}
		return b
	}
	one = inflate(one)
	two = inflate(two)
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
	mustOK(t, z.Close())
	return result.Bytes()
}
func TestMA968StoredRange(t *testing.T) {
	useLooseLayout(t, "make compaction determine the actual canonical pack codec")
	for _, blockLog := range []uint8{0, 12} {
		target := 8 << 20
		t.Run(fmt.Sprint(blockLog), func(t *testing.T) {
			data := ma968Input(t, target)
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
				opt.BlockLog = blockLog
				rr, e := compactStore(l.dir, opt)
				mustOK(t, e)
				t.Logf("MA968 fixture compaction packed=%d looseRemoved=%d", rr.ChunksPacked, rr.LooseRemoved)
			})
			pin, e := l.s.authLoad(canon.SHA)
			mustOK(t, e)
			if pin == nil || len(pin.Pieces) == 0 {
				t.Fatal("missing canonical pin fixtures")
			}
			codecs := map[byte]int{}
			blocked := 0
			for _, piece := range pin.Pieces {
				loc, ok := l.s.packLookup(piece.SHA)
				if !ok {
					t.Fatal("canonical piece not packed")
				}
				codecs[loc.codec]++
				if isBlockedCodec(loc.codec) {
					blocked++
				}
			}
			if (blockLog != 0) != (blocked != 0) {
				t.Fatal("expected exact packed codec mode", blockLog, codecs)
			}
			t.Logf("MA968 layout=%d codecs=%v blocked=%d", blockLog, codecs, blocked)
			liveSource := l.s.newRepSource(root.Descs, nil)
			defer liveSource.close()
			e0.Src = liveSource
			cr := Credentials{AccessKeyID: "MA968_LOCAL", SecretAccessKey: "local-fixture-only"}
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
			// Pick the same request geometry from the canonical recipe in both layouts.
			candidates := make([]int64, 0, 4)
			var canonicalOff int64
			for _, piece := range pin.Pieces {
				// Only anchors deep enough for the same range in both codecs.
				if canonicalOff >= 2<<20 && canonicalOff < 6<<20 && piece.Len >= 16<<10 {
					loc, ok := l.s.packLookup(piece.SHA)
					if !ok {
						t.Fatal("candidate piece absent")
					}
					if blockLog == 0 && loc.codec == packCodecDeflate || blockLog != 0 && isBlockedCodec(loc.codec) {
						candidates = append(candidates, canonicalOff+409)
					}
				}
				canonicalOff += piece.Len
			}
			if len(candidates) == 0 {
				t.Fatal("no active compressed candidate inside stored entry", codecs)
			}
			// Report chosen SHA/offset: if they differ across layouts, compare each
			// capped/uncapped arm locally and do not price between the two layouts.
			t.Logf("MA968 chosen-canonical=%d layout=%d", candidates[0], blockLog)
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
			for _, arm := range []int{0, 2} {
				ma968Mode.Store(int64(arm))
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
				{"stored-compressed-anchor", stored[0].out + candidates[0], 4096}, {"stored-middle", stored[1].out + stored[1].outLen/2, 4096},
				{"header-to-stored", stored[0].out - 23, 4096}, {"deflate", deflate[0].out + 103, 4096},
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
					for j := range 2 {
						arm := 2 * ((round + j) % 2)
						ma968Mode.Store(int64(arm))
						read()
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						offBytes, calls, routes := ma968BodyBytes.Load(), ma968BodyCalls.Load(), l.s.rep.rangeReads.Load()
						packB, packC := ma968PackBytes.Load(), ma968PackCalls.Load()
						const repeat = 4
						var wall, cost int64
						for range repeat {
							// Exclude the verified-chunk cache, but keep OS pages and typed metadata warm.
							l.s.ccache.purge()
							w, cpu := time.Now(), ma968CPU()
							read()
							wall += time.Since(w).Microseconds()
							cost += ma968CPU() - cpu
						}
						runtime.ReadMemStats(&b)
						if target >= 8<<20 && (lane.name == "stored-compressed-anchor" || lane.name == "stored-middle") && ma968PackCalls.Load() == packC {
							t.Fatal("expected actual packed reads")
						}
						if l.s.rep.rangeReads.Load()-routes != repeat {
							t.Fatal("signed zip did not use native range")
						}
						t.Logf("MA968 layout=%d target=%d lane=%s round=%d arm=%d bytes=%d calls=%d cpu=%d wall=%d B=%d N=%d packedBytes=%d packedCalls=%d", blockLog, target, lane.name, round, arm, ma968BodyBytes.Load()-offBytes, ma968BodyCalls.Load()-calls, cost, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, ma968PackBytes.Load()-packB, ma968PackCalls.Load()-packC)
					}
				}
			}
		})
	}
	ma968Mode.Store(0)
}
