package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var ma4178Probe atomic.Int32
var ma4178Fallbacks atomic.Int64

type ma4178Fixture struct {
	Family, Arm, File string
	FileSHA           string `json:"file_sha"`
	PlainSHA          string `json:"plain_sha"`
	PlainBytes        int    `json:"plain_bytes"`
	Size              int
}

func TestMA4178CompleteFrameReserve(t *testing.T) {
	defer func() { ma4178Probe.Store(0) }()
	root := os.Getenv("MA4178_ROOT")
	index, e := os.ReadFile(filepath.Join(root, "fixture.json"))
	mustOK(t, e)
	var m struct{ Rows []ma4178Fixture }
	mustOK(t, json.Unmarshal(index, &m))
	if len(m.Rows) != 10 {
		t.Fatal("wrong frame panel")
	}
	sawShort, sawMulti, sawLong := false, false, false
	forced := int64(0)
	for _, f := range m.Rows {
		t.Run(f.File, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, "fixture", f.File))
			mustOK(t, e)
			sum := sha256.Sum256(raw)
			if len(raw) != f.Size || hex.EncodeToString(sum[:]) != f.FileSHA {
				t.Fatal("original frame differs")
			}
			opt := repZSOptions{repZSLimits: repZstdLimits()}
			for _, explicit := range []bool{false, true} {
				if explicit && f.Arm != "short" && f.Arm != "long" {
					continue
				}
				ma4178Probe.Store(0)
				opt.NoSeqModel = explicit
				var plain, units bytes.Buffer
				parsed, e := repZSParse(bytes.NewReader(raw), &plain, &units, opt)
				mustOK(t, e)
				ps := sha256.Sum256(plain.Bytes())
				if plain.Len() != f.PlainBytes || hex.EncodeToString(ps[:]) != f.PlainSHA {
					t.Fatal("semantic input differs")
				}
				model, multi, wide := 0, 0, 0
				for _, fr := range parsed.Skeleton.Frames {
					h, e := repZSparseFrameHeader(fr.Header, repZstdLimits())
					mustOK(t, e)
					if h.window > int64(1<<20) {
						wide++
					}
					if len(fr.Blocks) > 1 {
						multi++
					}
					for _, b := range fr.Blocks {
						if b.Model {
							model++
						}
					}
				}
				if wide != len(parsed.Skeleton.Frames) {
					t.Fatal("writer window not exercised")
				}
				if (f.Arm == "concat" && len(parsed.Skeleton.Frames) != 2) || (f.Arm != "concat" && len(parsed.Skeleton.Frames) != 1) {
					t.Fatal("frame count")
				}
				if explicit && model != 0 {
					t.Fatal("explicit control unexpectedly modeled")
				}
				sawShort = sawShort || (f.Arm == "short" && model > 0)
				sawMulti = sawMulti || (f.Arm == "multi" && multi > 0 && model > 0)
				sawLong = sawLong || (f.Arm == "long" && multi > 0 && model > 0)
				rounds := 4
				if testRace {
					rounds = 1
				}
				var out bytes.Buffer
				out.Grow(len(raw))
				for round := range rounds {
					for k := range 4 {
						arm := []int{0, 1, 16, 32}[(round+k)%4]
						ma4178Probe.Store(int32(arm))
						falls := ma4178Fallbacks.Load()
						out.Reset()
						var aa, bb runtime.MemStats
						runtime.ReadMemStats(&aa)
						now := time.Now()
						// ByteReader candidates must not change what a generic streamed reader emits.
						var u io.Reader = bytes.NewReader(units.Bytes())
						if f.Arm == "concat" {
							u = io.LimitReader(u, int64(units.Len()))
						}
						n, e := repZSReplay(&out, parsed.Raw, u, bytes.NewReader(plain.Bytes()), repZstdLimits())
						ns := time.Since(now).Nanoseconds()
						runtime.ReadMemStats(&bb)
						mustOK(t, e)
						if arm == 1 {
							forced += ma4178Fallbacks.Load() - falls
						}
						if n != int64(len(raw)) || !bytes.Equal(out.Bytes(), raw) {
							t.Fatal("compressed bytes changed", arm)
						}
						t.Logf("MA4178 frame file=%s explicit=%v round=%d arm=%d frames=%d model=%d multi=%d alloc=%d calls=%d ns=%d fallbacks=%d",
							f.File, explicit, round, arm, len(parsed.Skeleton.Frames), model, multi, bb.TotalAlloc-aa.TotalAlloc, bb.Mallocs-aa.Mallocs, ns, ma4178Fallbacks.Load()-falls)
					}
				}
			}
			t.Log("MA4178 exact: official Zstd frame bytes and verified plaintext inventory")
		})
	}
	if forced <= 0 {
		t.Fatal("native dense fallback did not execute")
	}
	if !sawShort || !sawMulti || !sawLong {
		t.Fatalf("model geometry coverage short=%v multi=%v long=%v", sawShort, sawMulti, sawLong)
	}
}
