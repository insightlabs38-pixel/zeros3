package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

type gitFixture2079 struct {
	Mode, File, SHA256 string
	Bytes, Objects     int
	DeltaObjects       int `json:"delta_objects"`
}

func cpu2079() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogGitLazyLayout2079(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, format := range []struct{ id, trailer int }{{2053, 20}, {2054, 32}} {
		var fixtures, extra []gitFixture2079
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
					t.Fatal("actual input")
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
				for _, count := range []int{1, 4, 16, 64} {
					for pair := 0; pair < 6; pair++ {
						for j := 0; j < 3; j++ {
							arm := (pair + j) % 3
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start, now := cpu2079(), time.Now()
							ctx := s.newAuthCtx()
							ctx.sparse = arm != 0
							rb := &authRepBody{c: ctx, rec: rec, depth: 1}
							var layout []gitPhysicalReadSpan
							var retained int64
							for i := 0; i < count; i++ {
								off := int64(i*199999+13) % int64(len(body)-format.trailer-4096)
								got := make([]byte, 4096)
								if arm != 2 || i == 0 {
									n, e := rb.ReadAt(got, off)
									must(e)
									if n != len(got) {
										t.Fatal("native base range")
									}
								} else {
									src := s.newRepSource(root.Descs, nil)
									en := rb.env(src, s.repCache())
									call, e := en.open(rid)
									must(e)
									if layout == nil {
										var ok bool
										layout, ok, e = gitPhysicalRangePlan(call, 0, int64(len(body)-format.trailer))
										must(e)
										if !ok || len(layout) == 0 {
											t.Fatal("actual complete pretrailer layout")
										}
										retained = int64(cap(layout)) * int64(unsafe.Sizeof(gitPhysicalReadSpan{}))
										for _, sp := range layout {
											retained += int64(cap(sp.literal))
										}
									}
									first := sort.Search(len(layout), func(k int) bool { return layout[k].off+layout[k].n > off })
									last := sort.Search(len(layout), func(k int) bool { return layout[k].off >= off+4096 })
									if first >= last {
										t.Fatal("actual layout selection")
									}
									out := got[:0]
									must(gitPhysicalReadRange(call, layout[first:last], off, 4096, repAppendWriter{&out}))
									if len(out) != 4096 {
										t.Fatal("exact selected layout length")
									}
									src.close()
								}
								if !bytes.Equal(got, body[off:off+4096]) {
									t.Fatal("actual base body bytes")
								}
							}
							if (rb.data == nil) != (arm != 0) {
								t.Fatal("materialization policy")
							}
							ctx.close()
							runtime.ReadMemStats(&b)
							t.Logf("actual format=%d mode=%s count=%d pair=%d arm=%d cpu=%d wall=%d alloc=%d retained-layout=%d spans=%d", format.id, f.Mode, count, pair, arm, cpu2079()-start, time.Since(now).Nanoseconds(), b.TotalAlloc-a.TotalAlloc, retained, len(layout))
						}
					}
				}
			})
		}
	}
}
