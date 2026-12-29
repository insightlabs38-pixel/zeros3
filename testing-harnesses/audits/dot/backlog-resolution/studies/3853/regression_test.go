package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

type countedMeta3853 struct {
	r            io.ReaderAt
	bytes, calls int64
}

func (r *countedMeta3853) ReadAt(p []byte, o int64) (int, error) {
	n, e := r.r.ReadAt(p, o)
	r.bytes += int64(n)
	r.calls++
	return n, e
}

type failMeta3853 struct {
	r         *bytes.Reader
	calls     int
	fullError bool
}

func (f *failMeta3853) ReadAt(p []byte, o int64) (int, error) {
	f.calls++
	if len(p) > 8 {
		if f.fullError {
			n, _ := f.r.ReadAt(p, o)
			return n, io.EOF
		}
		return 0, io.ErrUnexpectedEOF
	}
	return f.r.ReadAt(p, o)
}
func TestBacklogNativeXZAdaptiveMetadata3853(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, full := range []bool{false, true} {
		raw := bytes.Repeat([]byte{1, 2, 3, 4}, 1024)
		f := &failMeta3853{r: bytes.NewReader(raw), fullError: full}
		w := &xzStreamMetaWindow{ctx: context.Background(), source: f, size: int64(len(raw)), window: 256}
		var q [4]byte
		n, e := w.ReadAt(q[:], 32)
		must(e)
		if n != 4 || !bytes.Equal(q[:], raw[32:36]) || f.calls != 2 || w.valid != 0 {
			t.Fatal("failed speculative range changed requested read")
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		w.ctx = ctx
		if _, e = w.ReadAt(q[:], 32); e == nil || f.calls != 2 {
			t.Fatal("canceled read")
		}
	}
	var rows []struct {
		Name, Path string
		Wire, Raw  int64
		WireSHA    string `json:"wire_sha"`
		Many       int
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3851/out/producers.json")
	must(e)
	must(json.Unmarshal(p, &rows))
	if len(rows) != 15 {
		t.Fatal("actual producer manifest")
	}
	for _, x := range rows {
		if x.Name == "million" || x.Name == "quarter-million-padded" {
			continue
		}
		t.Run(x.Name, func(t *testing.T) {
			f, e := os.Open(x.Path)
			must(e)
			defer f.Close()
			h := sha256.New()
			n, e := io.Copy(h, f)
			must(e)
			if n != x.Wire || fmt.Sprintf("%x", h.Sum(nil)) != x.WireSHA {
				t.Fatal("actual source wire")
			}
			ctx := context.Background()
			stock := &countedMeta3853{r: f}
			var expected []XZStreamExtent
			must(walkXZStreamsReverseStock3853(ctx, stock, x.Wire, x.Raw, 4<<20, 2000000, func(v XZStreamExtent) error { expected = append(expected, v); return nil }))
			if x.Many > 0 && len(expected) != x.Many {
				t.Fatal("actual member count")
			}
			actual := &countedMeta3853{r: f}
			seen := 0
			must(walkXZStreamsReverse(ctx, actual, x.Wire, x.Raw, 4<<20, 2000000, func(v XZStreamExtent) error {
				if seen >= len(expected) || v != expected[seen] {
					return fmt.Errorf("descriptor %d", seen)
				}
				seen++
				return nil
			}))
			if seen != len(expected) {
				t.Fatal("every actual descriptor")
			}
			switch x.Name {
			case "one-trailing", "mixed-no-pad", "mixed-pad-holdout", "empty-interleaved", "actual-small-nonempty", "actual-mixed-nonempty":
				if actual.bytes != stock.bytes || actual.calls != stock.calls {
					t.Fatal("ordinary or nonempty control changed", stock.bytes, actual.bytes, stock.calls, actual.calls)
				}
			case "one-trailing-alternating", "mixed-pad-holdout-alternating":
				if actual.bytes*10 > stock.bytes*11 || actual.calls >= stock.calls {
					t.Fatal("mixed byte overhead or call control", stock.bytes, actual.bytes, stock.calls, actual.calls)
				}
			default:
				if actual.bytes > stock.bytes || actual.calls*10 > stock.calls {
					t.Fatal("dense actual input economy", stock.bytes, actual.bytes, stock.calls, actual.calls)
				}
			}
			t.Logf("actual %s members=%d underlying bytes=%d->%d calls=%d->%d", x.Name, seen, stock.bytes, actual.bytes, stock.calls, actual.calls)
			// Paired in-memory parser diagnostics on the representative medium empty and real nonempty panels;
			// performance is recorded, not a correctness gate. Same exact descriptor sequence each arm.
			if x.Name == "dense-empty" || x.Name == "large-empty" || x.Name == "actual-small-nonempty" || x.Name == "actual-mixed-nonempty" {
				raw, e := os.ReadFile(x.Path)
				must(e)
				for _, memory := range []bool{false, true} {
					for rep := range 3 {
						var old, new time.Duration
						for k := range 2 {
							isNew := (k+rep)%2 == 1
							seen = 0
							fn := walkXZStreamsReverseStock3853
							if isNew {
								fn = walkXZStreamsReverse
							}
							start := time.Now()
							var input io.ReaderAt = f
							if memory {
								input = bytes.NewReader(raw)
							}
							must(fn(ctx, input, x.Wire, x.Raw, 4<<20, 2000000, func(v XZStreamExtent) error {
								if seen >= len(expected) || v != expected[seen] {
									return fmt.Errorf("memory descriptor")
								}
								seen++
								return nil
							}))
							elapsed := time.Since(start)
							if seen != len(expected) {
								t.Fatal("memory extent count")
							}
							if isNew {
								new = elapsed
							} else {
								old = elapsed
							}
						}
						t.Logf("actual %s memory=%t paired rep=%d old=%v new=%v", x.Name, memory, rep, old, new)
					}
				}
			}
		})
	}
}
