//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type df6Fixture struct {
	family, name, sha string
}

func df6Fixtures(t *testing.T, split string) map[string][]df6Fixture {
	t.Helper()
	manifest, err := os.ReadFile("testing-harnesses/deep-frontier/DF6/fixtures.tsv")
	mustOK(t, err)
	out := make(map[string][]df6Fixture)
	for line := range strings.SplitSeq(strings.TrimSpace(string(manifest)), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 5 {
			t.Fatalf("invalid DF6 fixture manifest line %q", line)
		}
		if f[0] == split {
			out[f[1]] = append(out[f[1]], df6Fixture{f[1], f[2], f[3]})
		}
	}
	return out
}

func (f df6Fixture) read(t *testing.T, root string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, f.family, f.name))
	mustOK(t, err)
	if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != f.sha {
		t.Fatalf("%s pin mismatch: %s", f.name, got)
	}
	return raw
}

type df6Parsed struct {
	result     *repZSResult
	plain      []byte
	units      []byte
	unitStarts []int
}

func df6Parse(t *testing.T, raw []byte, explicit bool) df6Parsed {
	return df6ParseLimits(t, raw, explicit, repZstdLimits())
}

func df6ParseLimits(t *testing.T, raw []byte, explicit bool, limits repZSLimits) df6Parsed {
	t.Helper()
	var plain, units bytes.Buffer
	opts := repZSOptions{repZSLimits: limits, NoSeqModel: explicit, CheckpointEvery: 1}
	parsed, err := repZSParse(bytes.NewReader(raw), &plain, &units, opts)
	mustOK(t, err)
	ofs := make([]int, len(parsed.UnitSizes)+1)
	for i, n := range parsed.UnitSizes {
		ofs[i+1] = ofs[i] + int(n)
	}
	if ofs[len(ofs)-1] != units.Len() {
		t.Fatal("native Zstandard unit inventory disagrees with its parsed tape")
	}
	return df6Parsed{parsed, plain.Bytes(), units.Bytes(), ofs}
}

func (p df6Parsed) unit(i int) []byte {
	return p.units[p.unitStarts[i]:p.unitStarts[i+1]]
}

// df6WindowProjection keeps the original one-byte window descriptor as
// reconstruction data. This development lane accepts only a non-single
// segment dictionary-free frame under the stated decode bound.
func df6WindowProjection(t *testing.T, raw, plain []byte) ([]byte, int64) {
	t.Helper()
	native := repZstdLimits()
	if len(raw) < 6 || binary.LittleEndian.Uint32(raw) != repZSmagicStd || raw[4]&0x20 != 0 || raw[4]&3 != 0 || int64(len(plain)) > native.MaxWindow {
		t.Fatal("fixture is outside the window projection lane")
	}
	limits := native
	limits.MaxWindow = 64 << 20
	limits.MaxFrameDecoded = native.MaxWindow
	limits.MaxTotalDecoded = native.MaxWindow
	wide := df6ParseLimits(t, raw, true, limits)
	if wide.result.Stats.Frames != 1 || wide.result.Stats.Skippable != 0 || !bytes.Equal(wide.plain, plain) {
		t.Fatal("wider diagnostic parse did not match the independent decoder")
	}
	f := wide.result.Skeleton.Frames[0]
	header, err := repZSparseFrameHeader(f.Header, limits)
	mustOK(t, err)
	if header.window <= native.MaxWindow {
		return raw, header.window
	}
	// wd = 14 << 3 advertises 2^(10+14) bytes without a mantissa.
	projected := bytes.Clone(raw)
	projected[5] = 14 << 3
	return projected, header.window
}

func df6ActualReach(t *testing.T, p df6Parsed) uint32 {
	t.Helper()
	var maxDistance uint32
	i := 0
	for _, f := range p.result.Skeleton.Frames {
		repeats := [3]uint32{1, 4, 8}
		for _, block := range f.Blocks {
			if !block.HasUnit() {
				continue
			}
			if block.Type == repZSBlockFallback || block.Model {
				t.Fatal("actual reach requires every block's explicit decisions")
			}
			r := bytes.NewReader(p.unit(i))
			trips, err := repZSreadTriples(r, int(block.NSeq))
			mustOK(t, err)
			if r.Len() != 0 {
				t.Fatal("leftover explicit Zstandard unit bytes")
			}
			i++
			for _, tok := range trips {
				distance, err := repZSresolveOffset(&repeats, tok)
				mustOK(t, err)
				maxDistance = max(maxDistance, distance)
			}
		}
	}
	return maxDistance
}

func TestDF6NativeParsePanel(t *testing.T) {
	root := os.Getenv("ZEROS3_DF6_DEVELOPMENT")
	if root == "" {
		t.Skip("requires DF6 development package archives")
	}
	zstd, err := exec.LookPath("zstd")
	mustOK(t, err)
	fixtures := df6Fixtures(t, "dev")
	for _, family := range []string{"jq", "zstd"} {
		t.Run(family, func(t *testing.T) {
			for _, f := range fixtures[family] {
				raw := f.read(t, root)
				cmd := exec.CommandContext(t.Context(), zstd, "-qdc", filepath.Join(root, family, f.name))
				plainRef, err := cmd.Output()
				mustOK(t, err)
				_, baselineErr := repZSParse(bytes.NewReader(raw), nil, nil, repZSOptions{repZSLimits: repZstdLimits()})
				projected := raw
				var window int64
				if baselineErr != nil {
					projected, window = df6WindowProjection(t, raw, plainRef)
					df0Log(t, "DF6REFUSAL", map[string]any{"family": family, "file": f.name, "reason": baselineErr.Error(), "declared_window": window})
				}
				for _, explicit := range []bool{false, true} {
					cpu, start := fb13CPU(), time.Now()
					p := df6Parse(t, projected, explicit)
					parseWall, parseCPU := time.Since(start), fb13CPU()-cpu
					var replay bytes.Buffer
					cpu, start = fb13CPU(), time.Now()
					n, err := repZSReplay(&replay, p.result.Raw, bytes.NewReader(p.units), bytes.NewReader(p.plain), repZstdLimits())
					mustOK(t, err)
					replayWall, replayCPU := time.Since(start), fb13CPU()-cpu
					if n != int64(len(raw)) || !bytes.Equal(replay.Bytes(), projected) || !bytes.Equal(plainRef, p.plain) {
						t.Fatal("native parser or replay did not reproduce reference identities")
					}
					replay.Bytes()[5] = raw[5]
					if !bytes.Equal(replay.Bytes(), raw) {
						t.Fatal("restoring the original window byte did not reproduce the original wire stream")
					}
					var unitsPacked int64
					var minCheck, maxCheck int64
					for i := range p.result.UnitSizes {
						unitsPacked += packPriceLen(p.unit(i)) + packRecordBytes
					}
					var rangeStats []repZSRangeStats
					for _, cp := range p.result.Checkpoints {
						if len(rangeStats) >= 4 || cp.CompOff >= int64(len(raw)) {
							break
						}
						var recreated bytes.Buffer
						end := min(int64(len(raw)), cp.CompOff+4<<10)
						rs, err := repZSReplayFrom(&recreated, p.result.Skeleton, &cp,
							bytes.NewReader(p.units[cp.UnitOff:]), bytes.NewReader(p.plain), end)
						mustOK(t, err)
						stop := cp.CompOff + int64(recreated.Len())
						if stop > int64(len(raw)) || !bytes.Equal(recreated.Bytes(), raw[cp.CompOff:stop]) {
							t.Fatalf("checksum-exact range differs at %d", cp.CompOff)
						}
						if stop < end {
							t.Fatal("replay stopped before the requested output end")
						}
						rangeStats = append(rangeStats, rs)
						if len(rangeStats) == 1 {
							minCheck = int64(recreated.Len())
						}
						minCheck = min(minCheck, int64(recreated.Len()))
						maxCheck = max(maxCheck, int64(recreated.Len()))
					}
					var maxDistance uint32
					if explicit {
						maxDistance = df6ActualReach(t, p)
					}
					df0Log(t, "DF6PARSE", map[string]any{"family": family, "file": f.name, "sha": f.sha, "wire_bytes": len(raw), "max_backward_distance": maxDistance,
						"plain_sha": fmt.Sprintf("%x", sha256.Sum256(p.plain)), "explicit": explicit, "stats": p.result.Stats,
						"packed_units_with_per_record_overhead": unitsPacked,
						"parse_wall_ns":                         parseWall.Nanoseconds(), "parse_cpu_ns": parseCPU.Nanoseconds(),
						"replay_wall_ns": replayWall.Nanoseconds(), "replay_cpu_ns": replayCPU.Nanoseconds(),
						"range_stats": rangeStats, "first_probe_min_block_bytes": minCheck, "first_probe_max_block_bytes": maxCheck})
				}
			}
		})
	}
}
