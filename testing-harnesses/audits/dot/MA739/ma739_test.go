package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA739DecodeCapacity(t *testing.T) {
	p := os.Getenv("MA739_NAMES")
	if p == "" {
		t.Skip("set MA739_NAMES")
	}
	raw, e := os.ReadFile(p)
	mustOK(t, e)
	names := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(names) != 2880 {
		t.Fatal("expected real-path names")
	}
	defer func() { ma739Packed = false }()
	for _, depth := range []int{1, 3, 8, 20} {
		t.Run(fmt.Sprint(depth), func(t *testing.T) {
			root := t.TempDir()
			w, e := openStore(root, true, true)
			mustOK(t, e)
			mustOK(t, w.CreateBucket("b"))
			const keys = 360
			for rev := 0; rev <= depth; rev++ {
				for i := range keys {
					_, e = w.PutObject("b", names[i*8], p1cBody(rev*keys+i, 128), "", nil)
					mustOK(t, e)
				}
			}
			w.sealSegments()
			mustOK(t, w.nsConsolidate(true))
			mustOK(t, w.Close())
			digest := func(rows []historyNamespaceObject) [32]byte {
				h := sha256.New()
				for _, r := range rows {
					x := r.entry
					fmt.Fprintf(h, "%q %q %q %q %q %q %q %d %d %s %x\n", r.bucket, r.key, x.versionID, x.manifestUUID, x.etag, x.contentType, x.reason, x.seq, x.size, x.archivedAt.UTC().Format(time.RFC3339Nano), x.manifestSHA256)
				}
				var out [32]byte
				copy(out[:], h.Sum(nil))
				return out
			}
			for _, cp := range []bool{true, false} {
				if !cp && depth != 3 {
					continue
				}
				r, e := openStore(root, false, cp)
				mustOK(t, e)
				if (r.ns.gen != nil) != cp {
					t.Fatal("required native open lane")
				}
				var expected [32]byte
				var hold *historyVersionEntry
				var saved historyVersionEntry
				var suffix [32]byte
				for _, fast := range []bool{false, true} {
					ma739Packed = fast
					q, e := r.snapshotHistory()
					mustOK(t, e)
					if len(q) != keys*depth {
						t.Fatal("history count")
					}
					got := digest(q)
					if !fast {
						expected = got
					} else {
						if got != expected {
							t.Fatal("decoded value mismatch")
						}
						hold = q[len(q)/2].entry
						saved = *hold
					}
					seek := nsKey("b", names[137*8])
					r.mu.Lock()
					v, release, e := r.nsHistoryView(seek)
					r.mu.Unlock()
					mustOK(t, e)
					q, e = r.collectHistory(v)
					release()
					mustOK(t, e)
					if len(q) != (keys-137)*depth {
						t.Fatal("sought count")
					}
					z := digest(q)
					if !fast {
						suffix = z
					} else if z != suffix {
						t.Fatal("sought history mismatch")
					}
				}
				for round := range 7 {
					for slot := range 3 {
						ma739Packed = (round+slot)%2 != 0
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start, c0 := time.Now(), df61CPU()
						for range 32 {
							q, e := r.snapshotHistory()
							if e != nil || len(q) != keys*depth {
								t.Fatal("timed snapshot mismatch")
							}
						}
						wall, cpu := time.Since(start), df61CPU()-c0
						runtime.ReadMemStats(&b)
						if *hold != saved {
							t.Fatal("retained entry changed after another decode")
						}
						t.Logf("MA739 checkpoint=%t depth=%d round=%d slot=%d fast=%t cpu_us=%d wall_us=%d alloc_B=%d mallocs=%d", cp, depth, round, slot, ma739Packed, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}
				}
				mustOK(t, r.Close())
			}
		})
	}
}
