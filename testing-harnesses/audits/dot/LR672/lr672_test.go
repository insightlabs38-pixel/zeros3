//go:build linux

package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func lr672Disk(t *testing.T, dir string) int64 {
	var fsinfo syscall.Statfs_t
	if e := syscall.Statfs(dir, &fsinfo); e != nil || fsinfo.Type != 0xef53 {
		t.Fatal("workspace ext4 required", e)
	}
	var n int64
	e := filepath.WalkDir(dir, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			n += allocatedBytes(path)
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return n
}
func lr672CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestLR672LocalWindowStore(t *testing.T) {
	defer lr668Mode.Store(0)
	for j, family := range []string{"curl", "nginx", "zstd"} {
		paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), family+"-*.tar.gz"))
		if e != nil || len(paths) != 4 {
			t.Fatal("official fixture required")
		}
		var rr [4]map[string][]byte
		for i, path := range paths {
			rr[i] = lr651Tar(t, path)
		}
		var names []string
		for k, to := range rr[3] {
			if len(to) < 16000 || len(to) > 150000 || rr[0][k] == nil || rr[1][k] == nil || rr[2][k] == nil {
				continue
			}
			if bytes.Equal(to, rr[2][k]) {
				continue
			}
			names = append(names, k)
		}
		slices.SortFunc(names, func(a, b string) int {
			if n := len(rr[3][b]) - len(rr[3][a]); n != 0 {
				return n
			}
			return strings.Compare(a, b)
		})
		if len(names) < 12 {
			t.Fatal("need real histories", family, len(names))
		}
		chosen := []string{names[1], names[5], names[len(names)/4], names[len(names)/2], names[len(names)*3/4]}
		for pair := range 2 {
			for arm := range 2 {
				mode := int64(2 * ((pair + j + arm) % 2))
				t.Run(fmt.Sprintf("%s/pair%d/mode%d", family, pair, mode), func(t *testing.T) {
					lr668Mode.Store(mode)
					dir, e := os.MkdirTemp(os.Getenv("LR672_EXT4"), "local-dict-")
					if e != nil {
						t.Fatal(e)
					}
					t.Cleanup(func() { os.RemoveAll(dir) })
					l := &authLab{t: t, dir: dir, want: map[string][]byte{}}
					l.open()
					defer l.close()
					if e = l.s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					for i, k := range chosen {
						key := fmt.Sprintf("case-%02d", i)
						for r := range rr {
							l.put(key, rr[r][k])
						}
					}
					l.reclaim()
					startDisk := lr672Disk(t, dir)
					opt := df24NoCache(df16Policy(false, true, true))
					opt.DeltaDictWindow = true
					opt.FrameSpan = 16 << 10
					opt.FrameProgram = 12 << 10
					opt.FrameAltSpan = 32 << 10
					opt.FrameAltProgram = 24 << 10
					runtime.GC()
					before := lr672CPU(t)
					now := time.Now()
					rep := l.optimize(opt)
					cpu, wall := lr672CPU(t)-before, time.Since(now)
					if rep.Failed != 0 || rep.Encodes == 0 {
						t.Fatal("optimization work required", rep.Failed, rep.Encodes)
					}
					signed := func() {
						service, sig := newTestServerAndSignerFor(t, l.s)
						ts := httptest.NewServer(service)
						defer ts.Close()
						for i := range chosen {
							key := fmt.Sprintf("case-%02d", i)
							want := l.want[key]
							for _, n := range []int{0, 4096} {
								h := map[string]string{}
								data, code := want, http.StatusOK
								if n > 0 {
									off := (len(want) - n) / 2
									h["Range"] = fmt.Sprintf("bytes=%d-%d", off, off+n-1)
									data, code = want[off:off+n], http.StatusPartialContent
								}
								resp := doSignedRequest(t, ts.Client(), ts.URL, sig, http.MethodGet, "/b/"+key, nil, h)
								got, e := io.ReadAll(resp.Body)
								resp.Body.Close()
								if e != nil || resp.StatusCode != code || !bytes.Equal(got, data) {
									t.Fatal("exact signed restore", key, n, resp.StatusCode, e)
								}
							}
						}
					}
					l.reclaim()
					l.close()
					l.open()
					signed()
					beforePrune := lr672Disk(t, dir)
					l.offline(func() {
						_, e := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
						mustOK(t, e)
					})
					l.reclaim()
					l.verifyOK("local window after prune")
					signed()
					t.Logf("LR672 row family=%s pair=%d mode=%d cpu_ns=%d wall_ns=%d encodes=%d applied=%d plan=%d plan_survivor=%d start_ext4=%d keep_ext4=%d expired_ext4=%d", family, pair, mode, cpu, wall.Nanoseconds(), rep.Encodes, rep.Applied, rep.Planned.Bytes, rep.Planned.SurvivorBytes, startDisk, beforePrune, lr672Disk(t, dir))
				})
			}
		}
	}
}
