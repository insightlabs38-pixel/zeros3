package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

type gitFixture2075 struct {
	Mode, File, SHA256 string
	Bytes, Objects     int
	DeltaObjects       int `json:"delta_objects"`
}

func cpu2075() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogNativeGitLazyLayout2082(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, format := range []struct{ id, trailer int }{{2053, 20}, {2054, 32}} {
		var fixtures, extra []gitFixture2075
		p, e := os.ReadFile(fmt.Sprintf("/tmp/zs-resume/studies/%d/manifest.json", format.id))
		must(e)
		must(json.Unmarshal(p, &fixtures))
		p, e = os.ReadFile(fmt.Sprintf("/tmp/zs-resume/studies/2066/ref-%d.json", format.id))
		must(e)
		must(json.Unmarshal(p, &extra))
		fixtures = append(fixtures, extra...)
		for _, f := range fixtures {
			t.Run(fmt.Sprintf("%d/%s", format.id, f.Mode), func(t *testing.T) {
				body, e := os.ReadFile(f.File)
				must(e)
				sum := sha256.Sum256(body)
				if len(body) != f.Bytes || fmt.Sprintf("%x", sum) != f.SHA256 {
					t.Fatal("actual producer identity")
				}
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				s.SetAuthorityCache(0)
				builder := s.newRepBuilder(int64(len(body)), nil, nil)
				defer builder.close()
				rep, e := builder.encodeGit(bytes.NewReader(body), int64(len(body)))
				must(e)
				rid, e := builder.finishRep(rep)
				must(e)
				must(builder.flush())
				must(builder.proof(rid, int64(len(body)), sum))
				root := &repRoot{ObjSHA: sum, ObjSize: int64(len(body)), Rep: rid, Descs: builder.descs}
				rec := &authRecord{SHA: sum, Size: int64(len(body)), Gen: 1, Form: authFormRep, Root: root}
				makeBody := func(sparse bool) (*authCtx, *authRepBody) {
					c := s.newAuthCtx()
					c.sparse = sparse
					return c, &authRepBody{c: c, rec: rec, depth: 1}
				}
				for _, sparse := range []bool{false, true} {
					c, b := makeBody(sparse)
					out := make([]byte, 4096)
					n, e := b.ReadAt(out, 12)
					must(e)
					if n != len(out) || !bytes.Equal(out, body[12:4108]) {
						t.Fatal("native authority sparse bytes")
					}
					if (b.data == nil) != sparse {
						t.Fatal("native sparse materialization policy")
					}
					n, e = b.ReadAt(out, int64(len(body))-5)
					if n != 5 || e != io.EOF || !bytes.Equal(out[:n], body[len(body)-5:]) || b.data == nil {
						t.Fatal("exact checksum fallback EOF")
					}
					c.close()
				}
				// Optional layout denial must never deny a valid direct range.
				for _, budget := range []int64{0, 1, 4096} {
					c, r := makeBody(true)
					c.pieceCap = budget
					for i := 0; i < 3; i++ {
						v := make([]byte, 4096)
						off := int64(i*12345 + 12)
						n, e := r.ReadAt(v, off)
						must(e)
						if n != len(v) || !bytes.Equal(v, body[off:off+4096]) {
							t.Fatal("budget direct fallback")
						}
					}
					if r.gitLayout != nil || c.gitLayoutBytes != 0 || r.data != nil {
						t.Fatal("tiny budget retained layout or full body")
					}
					c.close()
				}
				c, r := makeBody(true)
				var wg sync.WaitGroup
				startReaders := make(chan struct{})
				for i := range 8 {
					wg.Add(1)
					go func(i int) {
						defer wg.Done()
						<-startReaders
						v := make([]byte, 4096)
						off := int64(i*12345 + 12)
						n, e := r.ReadAt(v, off)
						if e != nil || n != len(v) || !bytes.Equal(v, body[off:off+4096]) {
							t.Error("concurrent actual sparse range", e)
						}
					}(i)
				}
				close(startReaders)
				wg.Wait()
				if r.gitLayout == nil || c.gitLayoutBytes <= 0 || c.gitLayoutBytes > c.pieceCap || r.data != nil {
					t.Fatal("concurrent layout charge")
				}
				c.close()
				for _, count := range []int{1, 4, 16, 64} {
					for pair := 0; pair < 4; pair++ {
						for j := 0; j < 2; j++ {
							sparse := (pair+j)%2 == 1
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start, now := cpu2075(), time.Now()
							c, r := makeBody(sparse)
							var fetched int64
							for i := 0; i < count; i++ {
								off := int64(i*199999+13) % int64(len(body)-format.trailer-4096)
								v := make([]byte, 4096)
								n, e := r.ReadAt(v, off)
								must(e)
								if n != len(v) || !bytes.Equal(v, body[off:off+4096]) {
									t.Fatal("actual reused base range")
								}
							}
							if (r.data == nil) != sparse {
								t.Fatal("reused base policy")
							}
							if sparse && count > 1 {
								if r.gitLayout == nil || c.gitLayoutBytes <= 0 || c.gitLayoutBytes > c.pieceCap {
									t.Fatal("native bounded repeated layout")
								}
							} else if r.gitLayout != nil || c.gitLayoutBytes != 0 {
								t.Fatal("unexpected eager layout")
							}
							t.Logf("actual layout format=%d mode=%s count=%d pair=%d sparse=%v charge=%d spans=%d", format.id, f.Mode, count, pair, sparse, c.gitLayoutBytes, len(r.gitLayout))

							fetched = c.fetched
							c.close()
							runtime.ReadMemStats(&b)
							t.Logf("actual reused format=%d mode=%s count=%d pair=%d sparse=%v cpu=%d wall=%d alloc=%d authority-fetched=%d", format.id, f.Mode, count, pair, sparse, cpu2075()-start, time.Since(now).Nanoseconds(), b.TotalAlloc-a.TotalAlloc, fetched)
						}
					}
				}
				for pair := 0; pair < 4; pair++ {
					for j := 0; j < 2; j++ {
						sparse := (pair+j)%2 == 1
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start, now := cpu2075(), time.Now()
						var fetched int64
						for i := 0; i < 8; i++ {
							c, r := makeBody(sparse)
							off := int64(i*199999+13) % int64(len(body)-format.trailer-4096)
							v := make([]byte, 4096)
							n, e := r.ReadAt(v, off)
							must(e)
							if n != len(v) || !bytes.Equal(v, body[off:off+4096]) {
								t.Fatal("actual cold base range")
							}
							fetched += c.fetched
							c.close()
						}
						runtime.ReadMemStats(&b)
						t.Logf("actual cold format=%d mode=%s pair=%d sparse=%v cpu=%d wall=%d alloc=%d authority-fetched=%d", format.id, f.Mode, pair, sparse, cpu2075()-start, time.Since(now).Nanoseconds(), b.TotalAlloc-a.TotalAlloc, fetched)
					}
				}
			})
		}
	}
}
