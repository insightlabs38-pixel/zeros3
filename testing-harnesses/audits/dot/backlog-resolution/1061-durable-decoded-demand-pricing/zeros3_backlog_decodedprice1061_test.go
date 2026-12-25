package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogDecodedPrice1061(t *testing.T) {
	base := "/tmp/zs-oci1055-corpus/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	raw, e := os.ReadFile(base + ".zst")
	if e != nil {
		t.Fatal(e)
	}
	plain, e := os.ReadFile(base + ".tar")
	if e != nil {
		t.Fatal(e)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff" || fmt.Sprintf("%x", sha256.Sum256(plain)) != "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4" {
		t.Fatal("public fixture identity")
	}
	bodies := map[string][]byte{"layer/0-original.zst": raw}
	for _, l := range []int{1, 6} {
		var b bytes.Buffer
		z, e := gzip.NewWriterLevel(&b, l)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = z.Write(plain); e != nil {
			t.Fatal(e)
		}
		if e = z.Close(); e != nil {
			t.Fatal(e)
		}
		bodies[fmt.Sprintf("layer/%d-local.gz", l)] = b.Bytes()
	}
	cmd := exec.Command("zstd", "-q", "-T1", "-3", "-c", "-")
	cmd.Stdin = bytes.NewReader(plain)
	b, e := cmd.Output()
	if e != nil {
		t.Fatal(e)
	}
	bodies["layer/3-local.zst"] = b
	for k, v := range bodies {
		t.Logf("decodedprice1061 source=%s bytes=%d sha=%x", k, len(v), sha256.Sum256(v))
	}
	measure := func(dir string) int64 {
		var n int64
		e := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				i, e := d.Info()
				if e != nil {
					return e
				}
				n += i.Size()
			}
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	settle := func(dir string) {
		if _, e := gcCollect(dir, true); e != nil {
			t.Fatal(e)
		}
		if _, e := repackStore(dir, repackOptions{Tier: "all", TargetBytes: 16 << 20, MaxLivePercent: 100, Compress: true}); e != nil {
			t.Fatal(e)
		}
		if _, e := gcCollect(dir, true); e != nil {
			t.Fatal(e)
		}
	}
	for _, mode := range []string{"ordinary", "archive-canonical"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for _, k := range slices.Sorted(maps.Keys(bodies)) {
				if _, e = s.PutObject("b", k, bodies[k], "", nil); e != nil {
					t.Fatal(e)
				}
			}
			s.Close()
			s = nil
			settle(dir)
			before := measure(dir)
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if mode != "ordinary" {
				profile := "archive"
				if mode == "mixed-canonical" {
					profile = "mixed"
				}
				pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, AllowRep: true, Order: "oldest", MaxBases: 2, Candidates: 4, Workers: 1, MaxDepth: 2}, Profile: profile, Locality: []int{0, 32}, FastReencode: true, Canonical: mode != "archive-no-canonical"}
				start := time.Now()
				r, e := s.AuthorityOptimize(t.Context(), pol)
				if e != nil || r.Failed != 0 {
					t.Fatalf("existing optimizer %v failed=%d", e, r.Failed)
				}
				js, e := json.Marshal(r)
				if e != nil {
					t.Fatal(e)
				}
				t.Logf("decodedprice1061 optimize mode=%s ns=%d report=%s", mode, time.Since(start), js)
			}
			s.Close()
			s = nil
			settle(dir)
			after := measure(dir)
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatalf("deep %+v %v", v, e)
			}
			stat, e := s.AuthorityStatus()
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("decodedprice1061 mode=%s before=%d after=%d reduction=%d authority=%v", mode, before, after, before-after, stat.ByForm)
			for rep := 0; rep < 2; rep++ {
				for _, k := range slices.Sorted(maps.Keys(bodies)) {
					want := bodies[k]
					start := time.Now()
					_, got, e := s.GetObject("b", k)
					if e != nil || !bytes.Equal(got, want) {
						t.Fatal("whole", k, e)
					}
					whole := time.Since(start)
					_, m, e := s.HeadObject("b", k)
					if e != nil {
						t.Fatal(e)
					}
					start = time.Now()
					for j := 0; j < 12; j++ {
						off := int64(j) * int64(len(want)-4096) / 11
						got, e = s.readManifestRange(m, byteRange{start: off, end: off + 4095})
						if e != nil || !bytes.Equal(got, want[off:off+4096]) {
							t.Fatal("exact range", k, j, e)
						}
					}
					t.Logf("decodedprice1061 read mode=%s key=%s rep=%d whole_ns=%d range12_ns=%d", mode, k, rep, whole, time.Since(start))
				}
			}
			// Actual native decoded-body demand, using the existing durable canonical body record
			// only after normal full root/identity proof. Not a fresh network view or new API.
			hash := sha256.Sum256(plain)
			ar, e := s.authLoad(hash)
			if e != nil {
				t.Fatal(e)
			}
			if mode == "archive-canonical" {
				if ar == nil || ar.Size != int64(len(plain)) {
					t.Fatal("no durable canonical body")
				}
				for rep := 0; rep < 3; rep++ {
					c := s.newAuthCtx()
					start := time.Now()
					b, _, e := c.body(hash, int64(len(plain)), 0)
					if e != nil {
						c.close()
						t.Fatal(e)
					}
					got := make([]byte, len(plain))
					n, e := b.ReadAt(got, 0)
					whole := time.Since(start)
					c.close()
					if n != len(got) || e != nil && e != io.EOF || !bytes.Equal(got, plain) {
						t.Fatal("whole decoded body", n, e)
					}
					c = s.newAuthCtx()
					start = time.Now()
					b, _, e = c.body(hash, int64(len(plain)), 0)
					if e != nil {
						c.close()
						t.Fatal(e)
					}
					for j := 0; j < 12; j++ {
						off := int64(j) * int64(len(plain)-4096) / 11
						buf := make([]byte, 4096)
						n, e := b.ReadAt(buf, off)
						if n != 4096 || e != nil && e != io.EOF || !bytes.Equal(buf, plain[off:off+4096]) {
							c.close()
							t.Fatal("decoded range", j, e)
						}
					}
					ranges := time.Since(start)
					c.close()
					t.Logf("decodedprice1061 decoded mode=%s rep=%d bytes=%d whole_ns=%d ranges12_ns=%d", mode, rep, len(plain), whole, ranges)
				}
			} else {
				if ar != nil {
					t.Fatal("ordinary unexpectedly canonical")
				}
				// Compare actual complete native parser decode from ordinary stored original
				// and Go gzip inflation from the locally generated variant. Original and DiffID remain exact.
				for rep := 0; rep < 3; rep++ {
					for _, key := range []string{"layer/0-original.zst", "layer/1-local.gz", "layer/6-local.gz"} {
						start := time.Now()
						_, raw, e := s.GetObject("b", key)
						if e != nil || !bytes.Equal(raw, bodies[key]) {
							t.Fatal(e)
						}
						var got bytes.Buffer
						if key == "layer/0-original.zst" {
							_, e = repZSParse(bytes.NewReader(raw), &got, io.Discard, repZSOptions{repZSLimits: repZstdLimits()})
						} else {
							z, er := gzip.NewReader(bytes.NewReader(raw))
							if er != nil {
								t.Fatal(er)
							}
							_, e = io.Copy(&got, z)
							z.Close()
						}
						if e != nil || !bytes.Equal(got.Bytes(), plain) {
							t.Fatal("ordinary decode", key, e)
						}
						t.Logf("decodedprice1061 decoded mode=%s key=%s rep=%d bytes=%d whole_ns=%d", mode, key, rep, len(plain), time.Since(start))
					}
				}
			}
			if e = s.DeleteObject("b", "layer/0-original.zst"); e != nil {
				t.Fatal(e)
			}
			s.Close()
			s = nil
			settle(dir)
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			for k, w := range bodies {
				if k == "layer/0-original.zst" {
					continue
				}
				_, g, e := s.GetObject("b", k)
				if e != nil || !bytes.Equal(g, w) {
					t.Fatal("after source key removal", k, e)
				}
			}
			v, e = s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatalf("after source delete deep %+v %v", v, e)
			}
		})
	}
}
