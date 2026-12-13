package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"os/exec"
	"reflect"
	"syscall"
	"testing"
	"time"
)

func ma2718Corpus(t *testing.T, lane string) string {
	t.Helper()
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	write := func(k string, data []byte) {
		if _, e = s.PutObject("b", k, data, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	switch lane {
	case "cmake-member-mix":
		f, e := os.Open(os.Getenv("MA2718_CMAKE"))
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		z, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		defer z.Close()
		rd := tar.NewReader(z)
		small, wide := 0, 0
		for small < 1000 || wide < 12 {
			h, e := rd.Next()
			if e != nil {
				t.Fatal(e, small, wide)
			}
			if h.Typeflag != tar.TypeReg || h.Size <= 0 || h.Size > 2<<20 {
				continue
			}
			if h.Size < 32<<10 && small < 1000 {
				small++
			} else if h.Size > 128<<10 && wide < 12 {
				wide++
			} else {
				continue
			}
			b, e := io.ReadAll(rd)
			if e != nil {
				t.Fatal(e)
			}
			write(h.Name, b)
		}
	case "curl-version-aliases":
		for i, p := range []string{os.Getenv("MA2718_CURL_A"), os.Getenv("MA2718_CURL_B")} {
			f, e := os.Open(p)
			if e != nil {
				t.Fatal(e)
			}
			z, e := gzip.NewReader(f)
			if e != nil {
				f.Close()
				t.Fatal(e)
			}
			b, e := io.ReadAll(z)
			z.Close()
			f.Close()
			if e != nil {
				t.Fatal(e)
			}
			write(fmt.Sprintf("release/%d", i), b)
			write(fmt.Sprintf("retained/%d", i), b)
		}
	case "unique-objects":
		rng := rand.New(rand.NewSource(2718))
		b := make([]byte, 256<<10)
		for i := range 512 {
			if _, e := rng.Read(b); e != nil {
				t.Fatal(e)
			}
			write(fmt.Sprintf("%06d", i), b)
		}
	default:
		t.Fatal("unexpected fixture", lane)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	return root
}
func TestMA2718PairedVerifyCLI(t *testing.T) {
	var arms = []struct{ name, exe string }{{"before", os.Getenv("MA2718_BEFORE")}, {"after", os.Getenv("MA2718_AFTER")}}
	if arms[0].exe == "" || arms[1].exe == "" {
		t.Skip("candidate binaries not provided")
	}
	for _, lane := range []string{"cmake-member-mix", "curl-version-aliases", "unique-objects"} {
		t.Run(lane, func(t *testing.T) {
			root := ma2718Corpus(t, lane)
			for _, w := range []string{"1", "4"} {
				run := func(i int) ([]byte, int64, int64, int64) {
					ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
					defer cancel()
					cmd := exec.CommandContext(ctx, arms[i].exe, "verify", "-store", root, "-deep", "-json")
					// Preserve test environment and pin maintenance worker count equally.
					cmd.Env = append(os.Environ(), "ZEROS3_MAINT_WORKERS="+w)
					start := time.Now()
					out, e := cmd.Output()
					elapsed := time.Since(start)
					if e != nil {
						if x, ok := e.(*exec.ExitError); ok {
							t.Fatal(e, string(x.Stderr), string(out))
						}
						t.Fatal(e)
					}
					ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage)
					if !ok {
						t.Fatal("missing child resource accounting")
					}
					return out, elapsed.Nanoseconds(), (cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()).Nanoseconds(), ru.Maxrss
				}
				expected, _, _, _ := run(0)
				var report VerifyResult
				if e := json.Unmarshal(expected, &report); e != nil || !report.OK() || !report.Deep {
					t.Fatal("unhealthy reference report", e, string(expected))
				}
				t.Logf("MA2718 layout lane=%s worker=%s chunks=%d manifests=%d checked_packs=%d", lane, w, report.ChunksChecked, report.ManifestsChecked, report.PacksChecked)
				actual, _, _, _ := run(1)
				if !reflect.DeepEqual(expected, actual) {
					t.Fatalf("different warmup report: %s vs %s", expected, actual)
				}
				for pair := 0; pair < 7; pair++ {
					for k := range 2 {
						i := (pair + k) % 2
						raw, wall, cpu, rss := run(i)
						if !bytes.Equal(raw, expected) {
							t.Fatalf("different report: %s vs %s", expected, raw)
						}
						t.Logf("MA2718 lane=%s worker=%s pair=%d arm=%s wall_ns=%d cpu_ns=%d maxrss_kib=%d sha256=%x", lane, w, pair, arms[i].name, wall, cpu, rss, sha256.Sum256(raw))
					}
				}
			}
		})
	}
}
