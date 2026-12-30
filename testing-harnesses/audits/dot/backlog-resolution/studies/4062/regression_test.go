package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeORCLZ4Predictor4062(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rec struct {
		Files []struct {
			File, SHA                      string
			Block, AllCompressedDataBlocks int
			Selected                       []struct {
				Column, Offset, Bytes, Decoded, CompactBytes int
				SHA, RawSHA                                  string
			}
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4062/out/witness.json")
	must(e)
	must(json.Unmarshal(raw, &rec))
	if len(rec.Files) != 9 {
		t.Fatal("real inputs")
	}
	for _, f := range rec.Files {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4062_INPUT"), f.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
			t.Fatal("source identity")
		}
		lim := hcLz4z3Limits{MaxDecoded: f.Block, MaxSeqs: f.Block/4 + 1}
		byKind := map[int]int{}
		var compact, recipe, encoded, decoded int64
		var elapsed time.Duration
		for _, q := range f.Selected {
			body := b[q.Offset : q.Offset+q.Bytes]
			if fmt.Sprintf("%x", sha256.Sum256(body)) != q.RawSHA {
				t.Fatal("source block")
			}
			plain, seq, e := hcLz4z3Decode(body, q.Decoded, lim)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(plain)) != q.SHA {
				t.Fatal("independent decoded source")
			}
			start := time.Now()
			r := hcLz4z3Analyze(plain, seq, true)
			wire := r.Marshal()
			elapsed += time.Since(start)
			round, n, e := hcLz4z3Unmarshal(wire, lim)
			must(e)
			if n != len(wire) {
				t.Fatal("recipe full read")
			}
			replay, e := round.Replay(nil, plain, lim)
			must(e)
			if !bytes.Equal(replay, body) {
				t.Fatal("exact native predictor replay", f.File, q.Offset)
			}
			byKind[r.Kind]++
			compact += int64(q.CompactBytes)
			recipe += int64(len(wire))
			encoded += int64(q.Bytes)
			decoded += int64(q.Decoded)
		}
		t.Logf("actual %s block=%d selected=%d/%d raw=%d decoded=%d compact=%d nativeRecipe=%d kinds=%v analyze=%s", f.File, f.Block, len(f.Selected), f.AllCompressedDataBlocks, encoded, decoded, compact, recipe, byKind, elapsed)
	}
}
