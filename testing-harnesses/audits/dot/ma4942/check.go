package main

import (
	"crypto/sha256"
	"fmt"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma4942CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4942PageValidationWithoutCallbackWork(t *testing.T) {
	for _, count := range []int{1, 24, 2048} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			d := newNSDict([]string{"application/a", "type/utf8-β", "deleted", "overwritten"})
			vs := make([]*historyVersionEntry, count)
			total := int64(0)
			for i := range vs {
				id := fmt.Sprintf("01af57d9-2eff-7e33-8656-%012x", i+2)
				etag := "abcdef1234567890abcdef1234567890"
				clock := time.Unix(1653456000+int64(i*17), int64(i%217)).UTC()
				if i%4 == 2 {
					etag = fmt.Sprintf("mpu-%d", i)
					id = fmt.Sprintf("legacy-locator/%02x/日", i)
				}
				size := int64((i*7)%211 + 1)
				vs[i] = &historyVersionEntry{versionID: fmt.Sprintf("version/%d", i), manifestUUID: id, manifestSHA256: sha256.Sum256([]byte(id)), etag: etag, contentType: "type/utf8-β", archivedAt: clock, seq: uint64(i*19 + 3), reason: "overwritten", size: size}
				total += size
			}
			data, e := d.appendHistory(nil, vs)
			mustOK(t, e)
			noop := func([]byte, [32]byte) {}
			var scratch [64]byte
			seed, e := historyRoots(data, scratch[:0], d.strs, noop)
			mustOK(t, e)
			expected := string(seed)
			for r := -1; r < 5; r++ {
				for k := range 4 {
					arm := (r + k + 4) % 4
					loops := 512
					if count == 2048 {
						loops = 32
					}
					var b0, b1 runtime.MemStats
					var out []byte
					runtime.GC()
					runtime.ReadMemStats(&b0)
					cpu, at := ma4942CPU(t), time.Now()
					for range loops {

						switch arm {
						case 0, 3:
							out, e = historyRoots(data, scratch[:0], d.strs, noop)
						case 1:
							out, _, _, e = historyRootsOrTotalsMA4936(data, scratch[:0], d.strs, noop, false)
						case 2:
							var n, b int64
							out, n, b, e = historyRootsOrTotalsMA4936(data, scratch[:0], d.strs, nil, false)
							if n != int64(count) || b != total {
								t.Fatal("root projection differs")
							}
						}
						mustOK(t, e)
					}
					elapsed := time.Since(at).Nanoseconds()
					cpu = ma4942CPU(t) - cpu
					runtime.ReadMemStats(&b1)
					if string(out) != expected {
						t.Fatal("validation cursor changed")
					}
					if r >= 0 {
						t.Logf("MA4942 count=%d r=%d arm=%d alloc=%d cpu_ns=%d ns=%d iters=%d", count, r, arm, b1.TotalAlloc-b0.TotalAlloc, cpu, elapsed, loops)
					}
				}
			}
		})
	}
}
