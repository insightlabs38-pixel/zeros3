//go:build linux

package main

import (
	"bytes"
	"context"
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

func df2PackNumbers(t *testing.T, rows [][]byte) [3]int64 {
	t.Helper()
	a, b, c := df2FilePack(t, rows)
	return [3]int64{a, b, c}
}

// Accounts for the original compressed basis, a checksummed reference in each
// descriptor, and the complete verified patch. The result is a native pack
// price for the closure, without exposing it as a signed authority.
func df2Zstd(t *testing.T, objects []df0Object, anchor string) {
	t.Helper()
	zstd, err := exec.LookPath("zstd")
	mustOK(t, err)
	version, err := exec.CommandContext(t.Context(), zstd, "--version").Output()
	mustOK(t, err)
	root := t.TempDir()
	paths := make([]string, len(objects))
	for i, obj := range objects {
		paths[i] = filepath.Join(root, fmt.Sprint(i))
		mustOK(t, os.WriteFile(paths[i], obj.raw, 0600))
	}
	rows := [][]byte{objects[0].raw}
	var latest [][]byte
	for i := 1; i < len(objects); i++ {
		base := 0
		if anchor == "adjacent" {
			base = i - 1
		}
		start, cpu := time.Now(), fb13CPU()
		ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
		create := exec.CommandContext(ctx, zstd, "-q", "-c", "-5", "--patch-from="+paths[base], paths[i])
		patch, err := create.Output()
		cancel()
		mustOK(t, err)
		ctx, cancel = context.WithTimeout(t.Context(), 30*time.Second)
		check := exec.CommandContext(ctx, zstd, "-q", "-d", "-c", "--patch-from="+paths[base])
		check.Stdin = bytes.NewReader(patch)
		got, err := check.Output()
		cancel()
		mustOK(t, err)
		if !bytes.Equal(got, objects[i].raw) {
			t.Fatal("zstd patch changed original compressed bytes")
		}
		baseID, targetID := sha256.Sum256(objects[base].raw), sha256.Sum256(objects[i].raw)
		patchID := sha256.Sum256(patch)
		desc := append([]byte{1}, baseID[:]...)
		desc = append(desc, targetID[:]...)
		desc = append(desc, patchID[:]...)
		latest = [][]byte{objects[base].raw, patch, desc}
		rows = append(rows, latest...)
		df0Log(t, "DF2PATCH", map[string]any{"tool": strings.TrimSpace(string(version)), "anchor": anchor, "target": i, "basis": base,
			"zstd_level": 5, "patch_bytes": len(patch), "prefix_pack": df2PackNumbers(t, rows), "isolated_pack": df2PackNumbers(t, latest),
			"wall_ns": time.Since(start).Nanoseconds(), "parent_cpu_ns": int64(fb13CPU() - cpu), "encode_cpu_ns": int64(create.ProcessState.UserTime() + create.ProcessState.SystemTime()),
			"decode_cpu_ns": int64(check.ProcessState.UserTime() + check.ProcessState.SystemTime())})
	}
}

func df2DirectXD(t *testing.T, objects []df0Object) {
	t.Helper()
	base := objects[0].raw
	sum := sha256.Sum256(base)
	rows := [][]byte{base}
	for i := 1; i < len(objects); i++ {
		data := objects[i].raw
		blob, refs, err := xdEncode([]xdSrc{{sha: sum, data: base}}, data, 64<<10)
		mustOK(t, err)
		got, err := xdApplyForTest(blob, base)
		mustOK(t, err)
		if !bytes.Equal(got, data) {
			t.Fatal("native XD direct patch changed compressed bytes")
		}
		rows = append(rows, blob)
		df0Log(t, "DF2XD", map[string]any{"family": "curl", "target": i, "patch_bytes": len(blob), "basis_refs": len(refs),
			"prefix_pack": df2PackNumbers(t, rows), "isolated_pack": df2PackNumbers(t, [][]byte{base, blob})})
	}
}

// The exact reconstruction witness is the GF2 Preflate-style control.
// Independent inflation plus a bytewise comparison checks the reconstructed
// gzip member. Canonical CDC boundaries are those of an ordinary native PUT.
func df2WitnessControl(t *testing.T, family string, objects []df0Object) {
	t.Helper()
	l := newAuthLab(t)
	var records [][]byte
	for i, obj := range objects {
		buildStart, buildCPU := time.Now(), fb13CPU()
		witness, err := gf2CompileWitness(obj.raw, true)
		mustOK(t, err)
		encodeNS, encodeCPU := time.Since(buildStart).Nanoseconds(), int64(fb13CPU()-buildCPU)
		checkStart, checkCPU := time.Now(), fb13CPU()
		got, err := gf2ReplayWitness(witness.plain, witness.payload)
		mustOK(t, err)
		replayNS, replayCPU := time.Since(checkStart).Nanoseconds(), int64(fb13CPU()-checkCPU)
		if !bytes.Equal(got, obj.raw) {
			t.Fatal("witness changed compressed bytes")
		}
		l.put(obj.key, witness.plain)
		var version [][]byte
		var offsets []byte
		for _, part := range gf1NativeParts(t, witness.plain, l.man(obj.key)) {
			version = append(version, part.payload)
			offsets = append(offsets, part.member.SHA[:]...)
			offsets = binary.AppendUvarint(offsets, uint64(part.member.Size))
		}
		sum, original := sha256.Sum256(witness.payload), sha256.Sum256(obj.raw)
		desc := append([]byte{1}, sum[:]...)
		desc = append(desc, original[:]...)
		desc = append(desc, offsets...)
		version = append(version, witness.payload, desc)
		records = append(records, version...)
		df0Log(t, "DF2WITNESS", map[string]any{"family": family, "target": i, "prefix_pack": df2PackNumbers(t, records),
			"isolated_pack": df2PackNumbers(t, version), "witness_logical": len(witness.payload), "witness_pack_payload": packPriceLen(witness.payload),
			"canonical_logical": len(witness.plain), "canonical_index_bytes": len(desc), "encode_ns": encodeNS, "encode_cpu_ns": encodeCPU,
			"standalone_decode_ns": replayNS, "standalone_decode_cpu_ns": replayCPU})
	}
}

func TestDF2ExternalControls(t *testing.T) {
	root := os.Getenv("ZEROS3_DF0_INPUT")
	if root == "" {
		t.Skip("requires the pinned DF0 fixture directory")
	}
	objects := df2Inputs(t, "curl", root, "curl-8.10.0.tar.gz", "curl-8.10.1.tar.gz", "curl-8.11.0.tar.gz", "curl-8.11.1.tar.gz")
	t.Run("zstd", func(t *testing.T) {
		df2Zstd(t, objects, "oldest")
		df2Zstd(t, objects, "adjacent")
	})
	t.Run("xd", func(t *testing.T) { df2DirectXD(t, objects) })
	t.Run("witness", func(t *testing.T) { df2WitnessControl(t, "curl", objects) })
}
