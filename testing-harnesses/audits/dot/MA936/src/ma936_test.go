package main

import (
	"bytes"
	"crypto/sha256"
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

var ma936Mode atomic.Int64

func ma936CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA936GitWholeNative(t *testing.T) {
	useLooseLayout(t, "MA936 certifies truly loose reads before an explicit compaction")
	for _, name := range []string{"git-ofs", "git-ref", "libarchive-ofs", "libarchive-ref"} {
		t.Run(name, func(t *testing.T) {
			data, e := os.ReadFile("../../ma820/source/testing-harnesses/z3/gitz3/testdata/" + name + ".pack")
			mustOK(t, e)

			l := newAuthLab(t)
			l.put("sample.pack", data)
			root, _, e := l.s.repConstructAt(l.man("sample.pack"), nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindGit {
				t.Fatal("expected native Git")
			}
			_, tab, e := gitTable(c)
			mustOK(t, e)
			src.close()
			digest := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: digest, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			cr := Credentials{AccessKeyID: "MA936_LOCAL", SecretAccessKey: "local-fixture-only"}
			sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			for _, layout := range []string{"loose", "packed"} {
				if layout == "packed" {
					l.offline(func() {
						opts := repSmallCompact()
						opts.TargetBytes = 256 << 10
						_, e := compactStore(l.dir, opts)
						mustOK(t, e)
					})
				}
				tr := &packTrace{}
				var packs atomic.Int64
				repSourceObserver = func(stats repReadStats, _ repCodecTrace) { packs.Add(int64(len(stats.Packs))) }
				l.s.packTrace = tr
				done := make(chan struct{}, 1)
				api := NewServer(l.s, cr, "us-east-1")
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { api.ServeHTTP(w, r); done <- struct{}{} }))
				read := func() {
					res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/sample.pack", nil, nil)
					h := sha256.New()
					n, e := io.Copy(h, res.Body)
					res.Body.Close()
					<-done
					mustOK(t, e)
					if res.StatusCode != 200 || n != int64(len(data)) || !bytes.Equal(h.Sum(nil), digest[:]) {
						t.Fatal("signed whole replay differs")
					}
				}
				for round := range 5 {
					for j := range 4 {
						arm := (round + j) % 4
						ma936Mode.Store(int64(arm))
						read()
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						io0, r0, b0, ch0, p0 := tr.ReadAts.Load(), tr.Runs.Load(), tr.StoredBytes.Load(), tr.Chunks.Load(), packs.Load()
						const repeat = 2
						w, cpu := time.Now(), ma936CPU()
						for range repeat {
							read()
						}
						et, ec := time.Since(w).Microseconds(), ma936CPU()-cpu
						runtime.ReadMemStats(&b)
						ios := tr.ReadAts.Load() - io0
						if layout == "loose" && ios != 0 {
							t.Fatalf("not genuinely loose: %d pack calls", ios)
						}
						if layout == "packed" && ios == 0 {
							t.Fatal("fixture didn't exercise local packed reads")
						}
						t.Logf("MA936 shape=%s layout=%s round=%d arm=%d pieces=%d input=%d digest=%x cpu=%d wall=%d B=%d N=%d reads=%d runs=%d stored=%d chunks=%d touched=%d", name, layout, round, arm, len(tab), len(data), digest, ec, et, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, ios, tr.Runs.Load()-r0, tr.StoredBytes.Load()-b0, tr.Chunks.Load()-ch0, packs.Load()-p0)
					}
				}
				srv.Close()
				l.s.packTrace = nil
				repSourceObserver = nil
			}

		})
	}
	ma936Mode.Store(0)
}
