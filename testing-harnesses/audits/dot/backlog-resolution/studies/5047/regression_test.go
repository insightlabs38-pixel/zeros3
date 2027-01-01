package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPuffinDeletionVector5047(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_PUFFIN5045")
	f, e := os.Open(os.Getenv("ZS_PUFFIN5045_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	type ref struct {
		Kind, File, Label, Reference string
		Off, Length                  int64
		Cardinality                  uint64
		PositionSHA                  string `json:"position_sha"`
		FileSHA                      string `json:"file_sha"`
		Blobs                        int
	}
	sc := bufio.NewScanner(f)
	var refs []ref
	for sc.Scan() {
		var x ref
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		refs = append(refs, x)
	}
	if sc.Err() != nil || len(refs) != 29 {
		t.Fatal(sc.Err(), len(refs))
	}
	lim := PuffinDVLimits{MaxBlobBytes: 16 << 20, MaxFooterBytes: 4 << 20, MaxContainers: 100000, MaxPositions: 200000, MaxBlobs: 1000}
	for _, x := range refs {
		t.Run(x.Kind+"/"+x.Label+x.File, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(root, x.File))
			if e != nil {
				t.Fatal(e)
			}
			sum := sha256.Sum256(b)
			if hex.EncodeToString(sum[:]) != x.FileSHA {
				t.Fatal("artifact pin")
			}
			r := bytes.NewReader(b)
			if x.Kind == "upstream_non_dv" {
				if _, e = OpenPuffinDeletionVector(r, int64(len(b)), PuffinDVReference{DataFile: "none", Offset: 4, Length: 20}, lim); e == nil {
					t.Fatal("non-DV envelope treated as DV")
				}
				return
			}
			rr := io.NewSectionReader(r, x.Off, x.Length)
			d, e := OpenPuffinDeletionVectorBlob(rr, x.Length, lim)
			if e != nil {
				t.Fatal(e)
			}
			if d.Cardinality() != x.Cardinality {
				t.Fatal(d.Cardinality(), x.Cardinality)
			}
			if x.Reference != "" {
				bound := PuffinDVReference{DataFile: x.Reference, Offset: x.Off, Length: x.Length, Cardinality: x.Cardinality}
				a, e := OpenPuffinDeletionVector(r, int64(len(b)), bound, lim)
				if e != nil || a.Cardinality() != d.Cardinality() {
					t.Fatal("directory", e)
				}
				wrong := bound
				wrong.DataFile += ".other"
				if _, e = OpenPuffinDeletionVector(r, int64(len(b)), wrong, lim); e == nil {
					t.Fatal("different file binding accepted")
				}
				wrong = bound
				wrong.Cardinality++
				if _, e = OpenPuffinDeletionVector(r, int64(len(b)), wrong, lim); e == nil {
					t.Fatal("different cardinality accepted")
				}
				wrong = bound
				wrong.Offset++
				if _, e = OpenPuffinDeletionVector(r, int64(len(b)), wrong, lim); e == nil {
					t.Fatal("different offset accepted")
				}
			}
			var positions []uint64
			h := sha256.New()
			e = d.VisitRange(ctx, 0, uint64(math.MaxInt64)+1, x.Cardinality, func(v uint64) error {
				if len(positions) > 0 && v <= positions[len(positions)-1] {
					t.Fatal("position order")
				}
				if !d.Contains(v) {
					t.Fatal("contains mismatch", v)
				}
				positions = append(positions, v)
				h.Write(binary.LittleEndian.AppendUint64(nil, v))
				return nil
			})
			if e != nil || uint64(len(positions)) != x.Cardinality || hex.EncodeToString(h.Sum(nil)) != x.PositionSHA {
				t.Fatal(e, len(positions), hex.EncodeToString(h.Sum(nil)))
			}
			if d.Contains(math.MaxUint64) {
				t.Fatal("negative signed64 space accepted")
			}
			for _, q := range [][2]uint64{{0, 1}, {0, 65536}, {65535, 65538}, {1<<32 - 1, 1<<32 + 8}, {1 << 48, 1<<48 + 20}, {math.MaxInt64 - 8, uint64(math.MaxInt64) + 1}} {
				var want, got []uint64
				for _, v := range positions {
					if v >= q[0] && v < q[1] {
						want = append(want, v)
					}
				}
				e := d.VisitRange(ctx, q[0], q[1], uint64(len(want)), func(v uint64) error { got = append(got, v); return nil })
				if e != nil || !slices.Equal(want, got) {
					t.Fatal("range", q, e, len(want), len(got))
				}
			}
			if x.Cardinality > 0 {
				small := lim
				small.MaxPositions = x.Cardinality - 1
				if _, e = OpenPuffinDeletionVectorBlob(rr, x.Length, small); e == nil {
					t.Fatal("cardinality budget")
				}
				if e = d.VisitRange(ctx, 0, uint64(math.MaxInt64)+1, x.Cardinality-1, func(uint64) error { return nil }); e == nil {
					t.Fatal("visit budget")
				}
			}
			small := lim
			small.MaxBlobBytes = x.Length - 1
			if _, e = OpenPuffinDeletionVectorBlob(rr, x.Length, small); e == nil {
				t.Fatal("bytes budget")
			}
			bad := bytes.Clone(b[x.Off : x.Off+x.Length])
			bad[len(bad)-1] ^= 1
			if _, e = OpenPuffinDeletionVectorBlob(bytes.NewReader(bad), x.Length, lim); e == nil {
				t.Fatal("checksum mismatch accepted")
			}
			t.Logf("kind=%s label=%s cardinality=%d bytes=%d source_sha=%s exact_range_and_membership=true", x.Kind, x.Label, x.Cardinality, x.Length, x.PositionSHA)
		})
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if e = (&PuffinDeletionVector{}).VisitRange(cancelCtx, 0, 1, 0, func(uint64) error { return nil }); e == nil {
		t.Fatal("cancellation")
	}
	if e = puffinDVJSONUnique([]byte(`{"blobs":[],"blobs":[]}`)); e == nil {
		t.Fatal("duplicate directory key")
	}
}
