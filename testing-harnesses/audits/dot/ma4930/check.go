package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma4930CPU(t *testing.T) int64 {
	var r syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func ma4930Encoded(t *testing.T, n int) (*nsGen, []byte, int64) {
	d := newNSDict([]string{"application/json", "deleted"})
	rows := make([]*historyVersionEntry, n)
	var total int64
	for i := range rows {
		last := fmt.Sprintf("%012x", i+1)
		stamp := time.Unix(1700000000+int64(i), int64(i%129)).UTC()
		version := "version/" + fmt.Sprint(i)
		manifest := "0190a1b2-c3d4-7e5f-8a9b-" + last
		etag := "0123456789abcdef0123456789abcdef"
		if i%2 == 0 {
			stamp = stamp.In(time.FixedZone("offset", 5400))
			version = manifest
		}
		if i%3 == 0 {
			manifest = "legacy/" + fmt.Sprint(i)
			etag = fmt.Sprintf("%d-2", i)
		}
		hz := sha256.Sum256([]byte(last))
		rows[i] = &historyVersionEntry{versionID: version, manifestUUID: manifest, manifestSHA256: hz, etag: etag, contentType: "application/json", archivedAt: stamp, reason: "deleted", seq: uint64(i*3 + 5), size: int64(i + 11)}
		total += rows[i].size
	}
	p, e := d.appendHistory(nil, rows)
	mustOK(t, e)
	return &nsGen{strs: d.strs}, p, total
}
func TestMA4930ExactSharedDecoderErrors(t *testing.T) {
	g, p, want := ma4930Encoded(t, 64)
	check := func(b []byte) {
		a, x := g.decodeHistory(b)
		c, y := g.decodeHistorySharedMA4926(b)
		n, z, e := g.countHistorySharedMA4926(b)
		if fmt.Sprint(x) != fmt.Sprint(y) || fmt.Sprint(x) != fmt.Sprint(e) || !reflect.DeepEqual(a, c) {
			t.Fatal("decoder result or error differs")
		}
		if x == nil && (int64(len(a)) != n || z != want) {
			t.Fatal("projection differs on accepted row")
		}
		for _, fn := range []func([]byte, bool) ([]*historyVersionEntry, int64, int64, error){
			g.decodeHistoryLoopPointerMA4930, g.decodeHistoryLoopStackMA4930,
		} {
			list, _, _, r := fn(b, true)
			_, n, z, e := fn(b, false)
			if fmt.Sprint(x) != fmt.Sprint(r) || fmt.Sprint(x) != fmt.Sprint(e) || !reflect.DeepEqual(a, list) {
				t.Fatal("shared loop shifted checked output or first error")
			}
			if x == nil && (int64(len(a)) != n || z != want) {
				t.Fatal("shared loop reducer differs")
			}
		}

	}
	check(p)
	for i := 0; i < len(p); i += 11 {
		check(p[:i])
	}
	check(append(bytes.Clone(p), 0))
}
func TestMA4930SharedParserAllocations(t *testing.T) {
	for _, n := range []int{1, 64, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			d, p, total := ma4930Encoded(t, n)
			want, e := d.decodeHistory(p)
			mustOK(t, e)
			iters := 128
			if n == 4096 {
				iters = 6
			}
			for r := -1; r < 5; r++ {
				for j := range 7 {
					arm := (r + j + 7) % 7
					runtime.GC()
					var a, b runtime.MemStats
					var got []*historyVersionEntry
					var nn, bb int64
					runtime.ReadMemStats(&a)
					cpu, start := ma4930CPU(t), time.Now()
					for range iters {
						switch arm {
						case 0, 6:
							got, e = d.decodeHistory(p)
						case 1:
							got, e = d.decodeHistorySharedMA4926(p)
						case 2:
							got, _, _, e = d.decodeHistoryLoopPointerMA4930(p, true)
						case 3:
							got, _, _, e = d.decodeHistoryLoopStackMA4930(p, true)
						case 4:
							_, nn, bb, e = d.decodeHistoryLoopPointerMA4930(p, false)
						case 5:
							_, nn, bb, e = d.decodeHistoryLoopStackMA4930(p, false)
						}
						mustOK(t, e)
					}
					ns := time.Since(start).Nanoseconds()
					cpu = ma4930CPU(t) - cpu
					runtime.ReadMemStats(&b)
					if (!(arm == 4 || arm == 5) && !reflect.DeepEqual(got, want)) || ((arm == 4 || arm == 5) && (nn != int64(n) || bb != total)) {
						t.Fatal("decoded output differs")
					}
					if r >= 0 {
						t.Logf("MA4930 count=%d r=%d arm=%d alloc=%d cpu_ns=%d ns=%d rows=%d iters=%d", n, r, arm, b.TotalAlloc-a.TotalAlloc, cpu, ns, n, iters)
					}
				}
			}
		})
	}
}
