package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type report5341 struct {
	Label                       string
	Frames                      int64
	EncodedSHA                  string
	Fixed                       bool
	Reused                      int
	OldRead                     int64
	Inventory                   int
	BaselineNS, ProofNS         []int64
	MedianBaseline, MedianProof int64
}
type frag5341 struct{ r *bytes.Reader }

func (r frag5341) Read(p []byte) (int, error) { return r.r.Read(p[:min(len(p), 4093)]) }

type short5341 struct{}

func (short5341) Write(b []byte) (int, error) {
	if len(b) > 0 {
		return len(b) - 1, nil
	}
	return 0, nil
}
func TestAcceptedWriterReceipt5341(t *testing.T) {
	ctx := context.Background()
	source, out := os.Getenv("ZS_SOURCE5288"), os.Getenv("ZS_OUTPUT5288")
	var report []report5341
	for _, fam := range []string{"owner", "photo"} {
		for _, fixed := range []bool{false, true} {
			var prev *os.File
			var inventory map[[32]byte]frame5341
			for v := 0; v < 3; v++ {
				label := fmt.Sprintf("%s-r%d", fam, v)
				raw, e := os.ReadFile(filepath.Join(source, label+".raw"))
				if e != nil {
					t.Fatal(e)
				}
				opt := ZstdSeekableWriteOptions{Fixed: fixed}
				var expected []byte
				var info ZstdSeekableWriteInfo
				var stats reuse5341
				var next map[[32]byte]frame5341
				var at, bt []int64
				for rep := 0; rep < 4; rep++ {
					for j := 0; j < 2; j++ {
						use := (rep+j)%2 == 1
						var buf bytes.Buffer
						start := time.Now()
						var got ZstdSeekableWriteInfo
						if use {
							next = map[[32]byte]frame5341{}
							stats = reuse5341{}
							var reader io.ReaderAt
							if prev != nil {
								reader = prev
							}
							got, e = proofWriter5341(ctx, frag5341{bytes.NewReader(raw)}, &buf, opt, reader, inventory, next, 4096, &stats)
							bt = append(bt, time.Since(start).Nanoseconds())
						} else {
							got, e = WriteZstdSeekable(ctx, frag5341{bytes.NewReader(raw)}, &buf, opt)
							at = append(at, time.Since(start).Nanoseconds())
						}
						if e != nil {
							t.Fatal(label, fixed, e)
						}
						if expected == nil {
							expected = bytes.Clone(buf.Bytes())
							info = got
						} else if !bytes.Equal(expected, buf.Bytes()) || got != info {
							t.Fatal("exact stock writer identity", label, fixed)
						}
					}
				}
				var capbuf bytes.Buffer
				small := map[[32]byte]frame5341{}
				var capstats reuse5341
				if got, e := proofWriter5341(ctx, bytes.NewReader(raw), &capbuf, opt, nil, nil, small, 1, &capstats); e != nil || got != info || !bytes.Equal(capbuf.Bytes(), expected) || len(small) != 1 {
					t.Fatal("bounded receipt fallback", e)
				}
				if got, e := proofWriter5341(ctx, bytes.NewReader(raw), short5341{}, opt, nil, nil, map[[32]byte]frame5341{}, 4096, &capstats); e == nil || got != (ZstdSeekableWriteInfo{}) {
					t.Fatal("short writer receipt")
				}
				if prev != nil {
					old, e := os.ReadFile(prev.Name())
					if e != nil {
						t.Fatal(e)
					}
					if stats.reused > 0 {
						found := false
						for off := 0; off < len(raw); {
							n := min(len(raw)-off, cdcMaxChunkSize)
							if fixed {
								n = min(len(raw)-off, cdcTargetChunkSize)
							} else {
								n = findCDCBoundary(raw[off : off+n])
							}
							h := sha256.Sum256(raw[off : off+n])
							off += n
							if f, ok := inventory[h]; ok {
								found = true
								if _, e := proofWriter5341(ctx, bytes.NewReader(raw), io.Discard, opt, bytes.NewReader(old[:f.off+int64(f.size)-1]), inventory, map[[32]byte]frame5341{}, 4096, &capstats); e == nil {
									t.Fatal("truncated old frame")
								}
								old[f.off] ^= 1
								if _, e := proofWriter5341(ctx, bytes.NewReader(raw), io.Discard, opt, bytes.NewReader(old), inventory, map[[32]byte]frame5341{}, 4096, &capstats); e == nil {
									t.Fatal("corrupt old frame")
								}
								break
							}
						}
						if !found {
							t.Fatal("missing reused frame control")
						}
					}
					prev.Close()
				}
				archiveLabel := label
				if fixed {
					archiveLabel += "-fixed"
				}
				path := filepath.Join(out, archiveLabel+"-file-reuse.zst")
				if e = os.WriteFile(path, expected, 0600); e != nil {
					t.Fatal(e)
				}
				prev, e = os.Open(path)
				if e != nil {
					t.Fatal(e)
				}
				inventory = next
				// The external verifier uses a raw source filename matching every output.
				if fixed {
					if e = os.WriteFile(filepath.Join(source, archiveLabel+".raw"), raw, 0600); e != nil {
						t.Fatal(e)
					}
				}
				med := func(v []int64) int64 {
					x := append([]int64(nil), v...)
					sort.Slice(x, func(i, j int) bool { return x[i] < x[j] })
					return (x[1] + x[2]) / 2
				}
				r := report5341{archiveLabel, info.Frames, info.EncodedSHA256, fixed, stats.reused, stats.oldRead, len(next) * 84, at, bt, med(at), med(bt)}
				report = append(report, r)
				t.Logf("%s frames%d reused%d oldRead%d inventory%d native stock %.2fms proof %.2fms", archiveLabel, r.Frames, r.Reused, r.OldRead, r.Inventory, float64(r.MedianBaseline)/1e6, float64(r.MedianProof)/1e6)
			}
			if prev != nil {
				prev.Close()
			}
		}
	}
	b, e := json.MarshalIndent(report, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(out, "reuse.json"), append(b, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}
