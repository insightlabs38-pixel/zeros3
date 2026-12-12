//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma2073CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestMA2075ColdPoolReplayControl(t *testing.T) {
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "off")
	defer ma2073Mode.Store(false)
	for j, family := range []string{"curl", "zstd"} {
		paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), family+"-*.tar.gz"))
		if e != nil || len(paths) != 4 {
			t.Fatal("official releases required")
		}
		var rr [4]map[string][]byte
		for i, p := range paths {
			rr[i] = lr651Tar(t, p)
		}
		var names []string
		for k, v := range rr[3] {
			if len(v) > 64 && len(v) <= 64<<10 && rr[0][k] != nil && rr[1][k] != nil && rr[2][k] != nil && !bytes.Equal(v, rr[2][k]) {
				names = append(names, k)
			}
		}
		slices.SortFunc(names, strings.Compare)
		if len(names) < 20 {
			t.Fatal("history holdout too small", family, len(names))
		}
		runNames := make([]string, min(len(names), 64))
		for i := range runNames {
			runNames[i] = names[i*(len(names)-1)/(len(runNames)-1)]
		}
		for _, lane := range []string{"unique", "burst4", "interleaved"} {
			t.Run(family+"/"+lane, func(t *testing.T) {
				l := newAuthLab(t)
				switch lane {
				case "unique":
					for r := range rr {
						for _, k := range runNames {
							l.put(fmt.Sprintf("r%d/%s", r, k), rr[r][k])
						}
					}
				case "burst4":
					for _, k := range runNames {
						for r := range rr {
							l.put(k, rr[r][k])
						}
					}
				case "interleaved":
					for r := range rr {
						for _, k := range runNames {
							l.put(k, rr[r][k])
						}
					}
				}
				l.close()
				f, e := os.Open(filepath.Join(l.dir, "journal", "visibility.log"))
				if e != nil {
					t.Fatal(e)
				}
				_, _, records, e := replayJournal(f)
				f.Close()
				if e != nil {
					t.Fatal(e)
				}
				used := 0
				for _, r := range records {
					if journalIsBinPut(r.payload) {
						used++
					}
				}
				if used != 4*len(runNames) {
					t.Fatal("need compact replay", used)
				}
				keys := make([]string, 0, len(l.want))
				for k := range l.want {
					keys = append(keys, k)
				}
				slices.Sort(keys)
				var stock [32]byte
				for rep := range 6 {
					for arm := range 2 {
						flag := (rep+arm+j)%2 != 0
						ma2073Mode.Store(flag)
						// Drain both the current and victim sync.Pool generations before
						// measuring a cold replay arm. Warm production behavior is separate.
						runtime.GC()
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						c, now := ma2073CPU(t), time.Now()
						l.open()
						wall, cpu := time.Since(now), ma2073CPU(t)-c
						runtime.ReadMemStats(&b)
						h := sha256.New()
						func() {
							l.s.mu.Lock()
							defer l.s.mu.Unlock()
							for _, k := range keys {
								old, e := l.s.histFindCK(nsKey("b", k))
								if e != nil {
									t.Fatal(e)
								}
								want := 3
								if lane == "unique" {
									want = 0
								}
								if len(old) != want {
									t.Fatal("retained version roster", k, len(old), want)
								}
								for _, v := range old {
									fmt.Fprintf(h, "%s %s %s %x %d %s %s %s %d %d\n", k, v.versionID, v.manifestUUID, v.manifestSHA256, v.size, v.etag, v.contentType, v.reason, v.seq, v.archivedAt.UnixNano())
								}
							}
						}()
						sum := [32]byte(h.Sum(nil))
						if rep == 0 && arm == 0 {
							stock = sum
						} else if sum != stock {
							t.Fatal("history contents changed", sum, stock)
						}
						if rep == 0 {
							l.exact("compact current bytes")
						}
						l.close()
						t.Logf("MA2075 row family=%s lane=%s pair=%d memo=%t puts=%d cpu=%d wall=%d alloc=%d history=%x", family, lane, rep, flag, used, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, sum)
					}
				}
			})
		}
	}
}
