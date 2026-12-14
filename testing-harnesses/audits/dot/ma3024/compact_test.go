package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

var ma3014Observed objectDiffResult

func TestMA3024Math(t *testing.T) {
	var exact int
	for _, lane := range []string{"equal", "repeated", "late", "disjoint", "lengths", "empty", "single", "foil", "phase", "late-phase", "tail-phase"} {
		t.Run(lane, func(t *testing.T) {
			n := 16384
			if lane == "tail-phase" {
				n = 65536
			}
			a, b := syncObjectDescriptor{}, syncObjectDescriptor{}
			for i := range n {
				if lane == "empty" {
					break
				}
				v := i
				if lane == "repeated" || (lane == "phase" && i < n/4) || (lane == "late-phase" && i < n*3/4) || (lane == "tail-phase" && i < n*19/20) {
					v = i % 63
				}
				if lane == "single" || (lane == "foil" && i != n/4) {
					v = 1
				}
				c := syncChunkDescriptor{SHA256: fmt.Sprintf("%064x", v), Length: int64(101 + (i % 17))}
				a.Chunks = append(a.Chunks, c)
				a.Size += c.Length
			}
			b.Chunks = slices.Clone(a.Chunks)
			b.Size = a.Size
			switch lane {
			case "late":
				b.Chunks[n-1].SHA256 = fmt.Sprintf("%064x", n*3)
			case "disjoint":
				for i := range b.Chunks {
					b.Chunks[i].SHA256 = fmt.Sprintf("%064x", n+i)
				}
			case "lengths":
				b.Chunks[n/2].Length++
				b.Chunks[n/2+1].Length--
			}
			b.ContentType = "application/octet-stream"
			a.Metadata = map[string]string{"scope": "exact"}
			want := ma3014StockDiff(a, b)
			for p := range 8 {
				for o := range 3 {
					arm := (p + o) % 3
					ma3014Fused.Store(true)
					ma3022SingleDigest.Store(arm == 1)
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					w, c := time.Now(), df72CPU()
					for range 32 {
						ma3014Observed = buildObjectDiff(a, b)
					}
					elapsed, cpu := time.Since(w), df72CPU()-c
					runtime.ReadMemStats(&after)
					if !reflect.DeepEqual(ma3014Observed, want) {
						t.Fatal(lane, p, arm, "changed diff")
					}
					exact++
					t.Logf("MA3024 lane=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d", lane, p, arm, cpu.Nanoseconds(), elapsed.Nanoseconds(), after.TotalAlloc-before.TotalAlloc)
				}
			}
		})
	}
	ma3014Fused.Store(false)
	t.Logf("MA3024 math exact=%d", exact)
}

func TestMA3024SignedArchives(t *testing.T) {
	defer ma3014Fused.Store(false)
	defer ma3022SingleDigest.Store(false)
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	body := make([][]byte, 3)
	for i := range body {
		body[i], e = os.ReadFile(filepath.Join(os.Getenv("MA2777_ARCHIVES"), fmt.Sprintf("libarchive-3.8.%d.tar.gz", 7+i)))
		mustOK(t, e)
	}
	for i := range 6 {
		mustPutObject(t, s, "b", fmt.Sprintf("p/%d", i), body[i%3], "application/gzip", map[string]string{"id": fmt.Sprint(i)})
	}
	f := df93Server(t, s)
	for i := range 18 {
		ca, cb := f("b", fmt.Sprintf("p/%d", i%6)), f("b", fmt.Sprintf("p/%d", (i*5+3)%6))
		ma3014Fused.Store(true)
		ma3022SingleDigest.Store(false)
		want, e := diffObjects(ca, cb)
		mustOK(t, e)
		ma3014Fused.Store(true)
		ma3022SingleDigest.Store(true)
		got, e := diffObjects(ca, cb)
		mustOK(t, e)
		if !reflect.DeepEqual(want, got) {
			t.Fatal("signed diff changed", i)
		}
	}
	t.Log("MA3024 signed diff pairs exact=18")
}

func TestMA3024Oracle(t *testing.T) {
	ma3014Fused.Store(true)
	defer ma3014Fused.Store(false)
	defer ma3022SingleDigest.Store(false)
	t.Run("independent", TestDF93BuildObjectDiffMatchesOracle)
	t.Run("parallel_remote", TestDF93DiffFetchesConcurrently)
}
