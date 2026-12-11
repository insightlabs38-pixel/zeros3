package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA1510LargeArchiveIndependentHoldout(t *testing.T) {
	dir := os.Getenv("MA1510_CORPUS")
	for _, x := range []struct {
		name, file, kind string
		limit            int
		choose           bool
	}{
		{"git-large", "git-2.51.3.tar.xz", "large", 0, true},
		{"ffmpeg-large", "ffmpeg-7.1.6.tar.xz", "large", 0, true},
		{"ffmpeg-short", "ffmpeg-7.1.6.tar.xz", "large", 2 << 20, false},
		{"git-tiny", "git-2.51.3.tar.xz", "tiny", 0, false},
	} {
		in, e := os.ReadFile(filepath.Join(dir, x.file))
		mustOK(t, e)
		if x.limit > 0 {
			in = in[:x.limit]
		}
		f, size, id := ma1506Pack(t, in, x.kind)
		ma1506Enable = false
		want, e := buildRemoteReadIndex(f, size, id, 61116)
		mustOK(t, e)
		for p := 0; p < 7; p++ {
			for j := 0; j < 2; j++ {
				arm := (p + j) % 2
				ma1506Enable = arm == 1
				ma1506Selections = 0
				_, e := io.Copy(io.Discard, io.NewSectionReader(f, 0, size))
				mustOK(t, e)
				runtime.GC()
				r := ma1502Meter{from: f}
				c := ma1504CPU(t)
				st := time.Now()
				got, e := buildRemoteReadIndex(&r, size, id, 61116)
				elapsed, cpu := time.Since(st).Nanoseconds(), ma1504CPU(t)-c
				if e != nil || !bytes.Equal(got, want) || (ma1506Selections > 0) != (arm == 1 && x.choose) {
					t.Fatal("exact output or threshold mismatch", x, arm, e, ma1506Selections)
				}
				t.Logf("MA1510 exact fixture=%s inputsha=%x pair=%d arm=%d selected=%d pack=%d wall_ns=%d cpu_ns=%d bytes=%d calls=%d wire=%d", x.name, sha256.Sum256(in), p, arm, ma1506Selections, size, elapsed, cpu, r.bytes, r.calls, len(got))
			}
		}
		mustOK(t, f.Close())
	}
	ma1506Enable = false
}
