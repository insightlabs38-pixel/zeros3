package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestMA2733IdenticalBinaryControls(t *testing.T) {
	stock, diag := os.Getenv("MA2733_STOCK"), os.Getenv("MA2733_DIAG")
	if stock == "" || diag == "" {
		t.Skip("diagnostic binaries required")
	}
	for _, lane := range []string{"libarchive-members", "unique-objects"} {
		t.Run(lane, func(t *testing.T) {
			var root string
			if lane == "libarchive-members" {
				root = ma2731Libarchive(t)
			} else {
				root = ma2718Corpus(t, lane)
			}
			for _, workers := range []string{"1", "4"} {
				run := func(bin, on, trace string) ([]byte, int64, int64, int) {
					ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
					defer cancel()
					c := exec.CommandContext(ctx, bin, "verify", "-store", root, "-deep", "-json")
					c.Env = append(os.Environ(), "GOGC=100", "ZEROS3_MAINT_WORKERS="+workers, "MA2733_RING="+on, "MA2733_TRACE="+trace)
					var stderr bytes.Buffer
					c.Stderr = &stderr
					start := time.Now()
					raw, e := c.Output()
					wall := time.Since(start)
					if e != nil {
						t.Fatal(e, stderr.String())
					}
					return raw, wall.Nanoseconds(), (c.ProcessState.UserTime() + c.ProcessState.SystemTime()).Nanoseconds(), strings.Count(stderr.String(), "MA2733: ring window")
				}
				want, _, _, _ := run(stock, "0", "0")
				for _, flag := range []string{"0", "1"} {
					d, _, _, hits := run(diag, flag, "1")
					if !bytes.Equal(want, d) || ((workers == "1" || flag == "0") && hits != 0) {
						t.Fatal("bad diagnostic profile", flag, workers, hits)
					}
					if lane == "unique-objects" && workers == "4" && flag == "1" && hits == 0 {
						t.Fatal("no ring windows")
					}
					t.Logf("MA2733 coverage lane=%s worker=%s toggle=%s ring_windows=%d", lane, workers, flag, hits)
				}
				for pair := 0; pair < 8; pair++ {
					// Interleave placebo and toggle without aligning either with a fixed
					// temporal order. Placebo runs literally the same executable/env.
					order := [4][4]int{{0, 1, 3, 2}, {1, 2, 0, 3}, {2, 3, 1, 0}, {3, 0, 2, 1}}
					for _, k := range order[pair%4] {
						bin, flag, method, arm := stock, "0", "placebo", "a"
						if k == 1 {
							arm = "b"
						}
						if k >= 2 {
							bin, method, arm = diag, "toggle", "a"
						}
						if k == 3 {
							flag, arm = "1", "b"
						}
						raw, wall, cpu, _ := run(bin, flag, "0")
						if !bytes.Equal(raw, want) {
							t.Fatal("healthy report differs", method, arm, pair)
						}
						t.Logf("MA2733 lane=%s worker=%s method=%s pair=%d arm=%s wall_ns=%d cpu_ns=%d sha256=%x", lane, workers, method, pair, arm, wall, cpu, sha256.Sum256(raw))
					}
				}
			}
		})
	}
}
