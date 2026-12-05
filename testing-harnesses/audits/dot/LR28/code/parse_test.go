package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

var lr28Families = []string{"lua", "nginx", "lua-next", "zstd-src-fragment", "synthetic-repeat", "synthetic-unique"}

func lr28Read(t testing.TB, name string) []byte {
	t.Helper()
	dir := os.Getenv("LR28_FIXTURES")
	if dir == "" {
		t.Skip("set LR28_FIXTURES")
	}
	b, e := os.ReadFile(filepath.Join(dir, name))
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func TestLR28ExactZstd(t *testing.T) {
	for _, name := range lr28Families {
		raw, want := lr28Read(t, name+".tar.zst"), lr28Read(t, name+".tar")
		for _, explicit := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/explicit-%t", name, explicit), func(t *testing.T) {
				var plain, units, out bytes.Buffer
				r, e := repZSParse(bytes.NewReader(raw), &plain, &units, repZSOptions{NoSeqModel: explicit, CheckpointEvery: 2})
				if e != nil || !bytes.Equal(plain.Bytes(), want) {
					t.Fatalf("independent plaintext: %v", e)
				}
				_, e = repZSReplay(&out, r.Raw, bytes.NewReader(units.Bytes()), bytes.NewReader(want), repZSDefaultLimits())
				if e != nil || !bytes.Equal(out.Bytes(), raw) {
					t.Fatalf("native replay: %v", e)
				}
				stats, e := json.Marshal(r.Stats)
				if e != nil {
					t.Fatal(e)
				}
				sizes, e := json.Marshal(r.UnitSizes)
				if e != nil {
					t.Fatal(e)
				}
				ck, e := json.Marshal(r.Checkpoints)
				if e != nil {
					t.Fatal(e)
				}
				t.Logf("LR28WIRE family=%s explicit=%t compressed=%x plaintext=%x skeleton=%x units=%x sizes=%x checkpoints=%x stats=%x seq=%d rawBlocks=%d compBlocks=%d fallbackBlocks=%d", name, explicit, sha256.Sum256(raw), sha256.Sum256(want), sha256.Sum256(r.Raw), sha256.Sum256(units.Bytes()), sha256.Sum256(sizes), sha256.Sum256(ck), sha256.Sum256(stats), r.Stats.Sequences, r.Stats.Blocks[repZSBlockRaw], r.Stats.Blocks[repZSBlockCompressed], r.Stats.Blocks[repZSBlockFallback])
			})
		}
	}
}

func BenchmarkLR28Native(b *testing.B) {
	families := lr28Families
	if name := os.Getenv("LR28_FAMILY"); name != "" {
		families = []string{name}
	}
	for _, f := range families {
		raw := lr28Read(b, f+".tar.zst")
		for _, explicit := range []bool{false, true} {
			if os.Getenv("LR28_MODEL_ONLY") == "1" && explicit {
				continue
			}
			b.Run(fmt.Sprintf("%s/explicit-%t", f, explicit), func(b *testing.B) {
				var seq int64
				b.ReportAllocs()
				b.SetBytes(int64(len(raw)))
				for b.Loop() {
					r, e := repZSParse(bytes.NewReader(raw), io.Discard, io.Discard, repZSOptions{NoSeqModel: explicit})
					if e != nil {
						b.Fatal(e)
					}
					seq = r.Stats.Sequences
				}
				b.ReportMetric(float64(seq), "seq/op")
			})
		}
	}
}
