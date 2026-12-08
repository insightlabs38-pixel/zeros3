package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func makeLR319(t *testing.T, caseName string) (string, map[string][]byte) {
	t.Helper()
	root := t.TempDir()
	s, err := OpenStore(root)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	bodies := map[string][]byte{}
	write := func(name string, body []byte) {
		_, e := s.PutObject("b", name, body, "application/octet-stream", nil)
		mustOK(t, e)
		bodies[name] = body
	}
	if caseName == "archives" {
		dir := os.Getenv("LR319_CORPUS")
		if dir == "" {
			t.Fatal("exact release archive directory required")
		}
		for _, name := range []string{"curl-8.22.0.tar.gz", "curl-8.23.0.tar.gz", "nginx-1.26.2.tar.gz", "nginx-1.26.3.tar.gz", "jq-1.8.1.tar.gz", "jq-1.8.2.tar.gz"} {
			data, e := os.ReadFile(filepath.Join(dir, name))
			mustOK(t, e)
			write(name, data)
		}
	} else {
		for i := range 30 {
			n := []int{1_250_000, 470_000, 2_800_000, 850_000, 320_000}[i%5]
			data := genRandomBytes(int64(1900+i), n)
			if i%3 == 0 {
				data = b5Text(uint64(i+1900), n)
			}
			write(fmt.Sprintf("mixed-%03d", i), data)
		}
	}
	s.sealSegments()
	mustOK(t, s.Close())
	_, err = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, err)
	return root, bodies
}
func TestLR319NativeDifferentPackMix(t *testing.T) {
	useProductionLayout(t)
	old := remoteCacheBytes
	remoteCacheBytes = 256 << 10
	defer func() { remoteCacheBytes = old; lr318BypassSeedDisk = false }()
	for _, family := range []string{"archives", "mixed"} {
		for _, disk := range []int64{2 << 20, 4 << 20, 8 << 20, 16 << 20} {
			t.Run(fmt.Sprintf("%s/%d", family, disk>>20), func(t *testing.T) {
				remote := newDF22Remote(t)
				remoteDiskCacheBytes = disk
				root, bodies := makeLR319(t, family)
				s := df23Offload(t, root, remote, "")
				defer func() { s.Close() }()
				keys := slices.Sorted(maps.Keys(bodies))
				keys = []string{keys[0], keys[len(keys)/2], keys[len(keys)-1]}
				var remoteSpan int64
				for _, p := range s.packSnap().packs {
					if b := remoteBodyAt(p.path); b != nil {
						remoteSpan += b.side.Size
					}
				}
				if remoteSpan <= 0 {
					t.Fatal("test needs native offloaded payload")
				}
				demand := func() {
					for _, key := range keys {
						want := bodies[key]
						_, sm, e := s.headServed("b", key)
						mustOK(t, e)
						for _, o := range []int64{1024, int64(len(want) / 3), int64(len(want) - 8192)} {
							rd := s.openServedReader(sm, byteRange{o, o + 4095})
							var got []byte
							for {
								b, e := rd.next()
								if e == io.EOF {
									break
								}
								if e != nil {
									rd.close()
									t.Fatal(e)
								}
								got = append(got, b...)
							}
							rd.close()
							if !bytes.Equal(got, want[o:o+4096]) {
								d := sha256.Sum256(got)
								t.Fatalf("range %s %d differs digest=%x", key, o, d)
							}
						}
					}
				}
				lr318BypassSeedDisk = os.Getenv("LR319_BYPASS") == "1"
				demand()
				s.Close()
				var r *remoteStore
				s, r = df23Restart(t, root)
				a := r.snapshot()
				v, e := s.Verify(true)
				mustOK(t, e)
				if !v.OK() {
					t.Fatalf("native verify failure %+v", v)
				}
				b := r.snapshot()
				if b.GetBytes <= a.GetBytes {
					t.Fatal("no native proof traffic")
				}
				s.Close()
				s, r = df23Restart(t, root)
				demand()
				w := r.snapshot()
				t.Logf("LR319 family=%s disk=%d remoteSpan=%d bypass=%t proofGET=%d proofBytes=%d writes=%d evicts=%d limitUsed=%d warmGET=%d warmBytes=%d hits=%d exact=true", family, disk, remoteSpan, lr318BypassSeedDisk, b.Gets-a.Gets, b.GetBytes-a.GetBytes, b.DiskWrites-a.DiskWrites, b.DiskEvictions-a.DiskEvictions, b.DiskBytes, w.Gets, w.GetBytes, w.DiskHits)
			})
		}
	}
}
