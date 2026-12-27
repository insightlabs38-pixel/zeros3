package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

func TestBacklogDecodedOnlyZstd2295(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	elf, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
	must(e)
	type sample struct {
		name string
		wire []byte
	}
	var cases []sample
	for _, v := range []struct{ name, file string }{{"OCI", "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.zst"}, {"multiframe", "/tmp/zs-resume/studies/1682/fixtures/multiframe.zst"}} {
		b, e := os.ReadFile(v.file)
		must(e)
		cases = append(cases, sample{v.name, b})
	}
	for _, v := range []struct {
		name string
		p    []byte
	}{{"source", src[:4<<20]}, {"ELF", elf[:4<<20]}, {"short", src[:64<<10]}} {
		c := exec.Command("zstd", "-q", "-5", "-c")
		c.Stdin = bytes.NewReader(v.p)
		b, e := c.Output()
		must(e)
		cases = append(cases, sample{v.name, b})
	}
	for _, v := range cases {
		t.Run(v.name, func(t *testing.T) {
			c := exec.Command("zstd", "-q", "-d", "-c")
			c.Stdin = bytes.NewReader(v.wire)
			want, e := c.Output()
			must(e)
			sha := sha256.Sum256(want)
			var charges [2]int
			for rep := 0; rep < 3; rep++ {
				for j := 0; j < 2; j++ {
					arm := (rep + j) % 2
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					h := sha256.New()
					start := time.Now()
					lim := repZstdLimits()
					lim.MaxIRBytes = 256 << 20
					got, e := repZSParse(bytes.NewReader(v.wire), h, nil, repZSOptions{repZSLimits: lim, NoSeqModel: arm == 1})
					must(e)
					elapsed := time.Since(start)
					runtime.ReadMemStats(&after)
					if got.Stats.PlainBytes != int64(len(want)) || got.Stats.TotalBytes != int64(len(v.wire)) || [32]byte(h.Sum(nil)) != sha {
						t.Fatal("independent full decoded SHA or input count")
					}
					charges[arm] = got.Stats.IRBytes()
					t.Logf("arm=%d rep=%d wire=%d plain=%d exact=%x frames=%d IR=%d alloc=%d live_delta=%d wall=%s", arm, rep, len(v.wire), len(want), sha, got.Stats.Frames, charges[arm], after.TotalAlloc-before.TotalAlloc, int64(after.HeapAlloc)-int64(before.HeapAlloc), elapsed)
				}
			}
			// IR size is a format admission budget, not the exact decoded-byte budget.
			// Charge both modes separately to expose, rather than hide, any difference.
			for _, n := range []int{min(charges[0], charges[1]), max(charges[0], charges[1])} {
				if n <= 0 {
					continue
				}
				for arm := 0; arm < 2; arm++ {
					lim := repZstdLimits()
					lim.MaxIRBytes = int64(n)
					_, e := repZSParse(bytes.NewReader(v.wire), io.Discard, nil, repZSOptions{repZSLimits: lim, NoSeqModel: arm == 1})
					t.Logf("IR limit=%d arm=%d accepted=%t", n, arm, e == nil)
				}
			}
		})
	}
}
