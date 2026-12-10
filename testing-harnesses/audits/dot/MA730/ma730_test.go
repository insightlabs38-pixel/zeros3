package main

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMA730HistoryKeyReuse(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("MA730_NAMES"))
	mustOK(t, e)
	var names []string
	for i, k := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if i%4 == 0 {
			names = append(names, k)
		}
	}
	if len(names) != 720 {
		t.Fatal("real-name fixture size")
	}
	for _, suite := range []string{"short_empty", "real_three", "real_skew"} {
		t.Run(suite, func(t *testing.T) {
			defer func() { ma730Mode = 0 }()
			root := t.TempDir()
			w, e := openStore(root, true, true)
			mustOK(t, e)
			mustOK(t, w.CreateBucket("b"))
			count := 0
			keys := slices.Clone(names)
			if suite == "short_empty" {
				for i := range keys {
					keys[i] = fmt.Sprintf("k/%04d", i)
				}
			}
			for i, k := range keys {
				older := 0
				switch suite {
				case "real_three":
					older = 3
				case "real_skew":
					if i%16 == 0 {
						older = 48
					} else if i%3 == 0 {
						older = 1
					}
				}
				for rev := 0; rev <= older; rev++ {
					_, e = w.PutObject("b", k, p1cBody(i*49+rev, 170), "", nil)
					mustOK(t, e)
				}
				count += older
			}
			w.sealSegments()
			mustOK(t, w.nsConsolidate(true))
			mustOK(t, w.Close())
			var flat []string
			for _, cp := range []bool{false, true} {
				r, e := openStore(root, false, cp)
				mustOK(t, e)
				mustOK(t, r.Degraded())
				if (r.ns.gen != nil) != cp {
					t.Fatal("open lane")
				}
				identify := func(rows []historyNamespaceObject) []string {
					q := make([]string, len(rows))
					for i, x := range rows {
						q[i] = fmt.Sprintf("%s/%s %s %s %d", x.bucket, x.key, x.entry.versionID, x.entry.manifestUUID, x.entry.seq)
					}
					return q
				}
				ma730Mode = 0
				x, e := r.snapshotHistory()
				mustOK(t, e)
				if len(x) != count {
					t.Fatalf("history count=%d expected=%d", len(x), count)
				}
				q := identify(x)
				if !cp {
					flat = q
				} else if !slices.Equal(flat, q) {
					t.Fatal("checkpoint differs")
				}
				for mode := 1; mode <= 2; mode++ {
					ma730Mode = mode
					h, e := r.snapshotHistory()
					mustOK(t, e)
					if !slices.Equal(identify(h), flat) {
						t.Fatal("full history differs")
					}
					for _, i := range []int{0, 29, 371, 719} {
						get := func(mode int) []historyNamespaceObject {
							ma730Mode = mode
							r.mu.Lock()
							v, release, e := r.nsHistoryView(nsKey("b", keys[i]))
							r.mu.Unlock()
							mustOK(t, e)
							defer release()
							got, e := r.collectHistory(v)
							mustOK(t, e)
							if v.next() {
								t.Fatal("cursor not consumed")
							}
							return got
						}
						if !reflect.DeepEqual(identify(get(0)), identify(get(mode))) {
							t.Fatal("cursor suffix differs")
						}
					}
				}
				if !cp {
					reps := 48
					if count == 0 {
						reps = 4096
					}
					for round := range 7 {
						for slot := range 3 {
							mode := (round + slot) % 3
							ma730Mode = mode
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start, c0 := time.Now(), df61CPU()
							for range reps {
								rows, e := r.snapshotHistory()
								if e != nil || len(rows) != count {
									t.Fatal("timed history count")
								}
							}
							wall, cpu := time.Since(start), df61CPU()-c0
							runtime.ReadMemStats(&b)
							t.Logf("MA730 profile suite=%s mode=%d round=%d slot=%d count=%d reps=%d cpu_us=%d wall_us=%d alloc_B=%d", suite, mode, round, slot, count, reps, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc)
						}
					}
				}
				mustOK(t, r.Close())
			}
		})
	}
}
