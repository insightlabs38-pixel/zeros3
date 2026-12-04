//go:build f18

package main

// F18 track A pricing experiment (research, not a regression test). For every ordered pair of versions of a key
// (target, base) and every COPY locality, it runs the engine's own matcher (dwDcore MatchLocal) and then prices the
// program two ways: the sampled program estimate (dwDcoreEstimateProgram, no payload compression) and the full
// trial encode the optimizer runs per candidate (xdEncodeOpsPol with the CLI's frame options). Every trial blob is
// decoded by an independent applier (lit, COPY, residual, dictionary segments) and must reproduce the target's
// SHA-256 byte for byte. One JSONL row per (target, base, locality) to F18_OUT.
//
//	F18_CORPUS, F18_SPLIT, F18_FAMILIES (default ts-js,esb-elf,mime-json), F18_OUT
//	F18_LOC  comma list of localities (default 0,32,256)

import (
	"bytes"
	"crypto/sha256"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// f18XdApply rebuilds a target from an XD envelope and its bases (by SHA-256), independently of the engine's
// read path: literal ADDs, COPYs, DF25 residual COPYs (base bytes plus per-byte residual) and frame
// dictionaries rebuilt from base segments.
func f18XdApply(blob []byte, srcs map[[32]byte][]byte) ([]byte, error) {
	h, more, err := xdParseHeader(blob)
	if err != nil || more {
		return nil, errDelta
	}
	bs := make([][]byte, len(h.bases))
	for i, r := range h.bases {
		b, ok := srcs[r.SHA]
		if !ok || int64(len(b)) != r.Size {
			return nil, errDelta
		}
		bs[i] = b
	}
	out := make([]byte, h.size)
	for i, f := range h.frames {
		dict := func(segs []xdDictSeg) ([]byte, error) {
			var d []byte
			for _, sg := range segs {
				if sg.base < 0 || sg.base >= len(bs) || sg.off < 0 || sg.off+sg.n > int64(len(bs[sg.base])) {
					return nil, errDelta
				}
				d = append(d, bs[sg.base][sg.off:sg.off+sg.n]...)
			}
			return d, nil
		}
		ops, err := xdDecodeFrameWith(&h, i, blob[f.poff:f.poff+f.plen], dict)
		if err != nil {
			return nil, err
		}
		for _, o := range ops {
			if o.tpos < 0 || o.tpos+o.n > h.size {
				return nil, errDelta
			}
			if o.base < 0 {
				copy(out[o.tpos:o.tpos+o.n], o.lit)
				continue
			}
			if o.base >= len(bs) || o.off < 0 || o.off+o.n > int64(len(bs[o.base])) {
				return nil, errDelta
			}
			q := out[o.tpos : o.tpos+o.n]
			copy(q, bs[o.base][o.off:o.off+o.n])
			if o.res != nil {
				if int64(len(o.res)) != o.n {
					return nil, errDelta
				}
				for k := range q {
					q[k] += o.res[k]
				}
			}
		}
	}
	if sha256.Sum256(out) != h.sha {
		return nil, errDelta
	}
	return out, nil
}

func f18Families(def string) string {
	if f := os.Getenv("F18_FAMILIES"); f != "" {
		return f
	}
	return def
}

func TestF18Price(t *testing.T) {
	if os.Getenv("F18_CORPUS") == "" {
		t.Skip("F18_CORPUS unset")
	}
	os.Setenv("F18_FAMILIES", f18Families("ts-js,esb-elf,mime-json"))
	locs := []int{0, 32, 256}
	if v := os.Getenv("F18_LOC"); v != "" {
		locs = nil
		for _, f := range strings.Split(v, ",") {
			n, err := strconv.Atoi(f)
			if err != nil {
				t.Fatal(err)
			}
			locs = append(locs, n)
		}
	}
	byKey := map[string][]f18Obj{}
	var keys []string
	for _, o := range f18Manifest(t) {
		if o.kind != "V" {
			continue
		}
		if byKey[o.key] == nil {
			keys = append(keys, o.key)
		}
		byKey[o.key] = append(byKey[o.key], o)
	}
	opts := AuthPolicy{}.xdOpts()
	prm := dwDcoreDefaultParams()
	for _, k := range keys {
		vs := byKey[k]
		data := make([][]byte, len(vs))
		sums := make([][32]byte, len(vs))
		for i, o := range vs {
			b, err := os.ReadFile(o.file)
			if err != nil {
				t.Fatal(err)
			}
			data[i], sums[i] = b, sha256.Sum256(b)
		}
		for bi := range vs {
			c0, w0 := f18CPU(), time.Now()
			x, err := dwDcoreBuildIndex([][]byte{data[bi]}, prm)
			if err != nil {
				t.Fatal(err)
			}
			idxNS, idxCPU := time.Since(w0).Nanoseconds(), f18CPU()-c0
			for ti := range vs {
				if ti == bi {
					continue
				}
				for _, loc := range locs {
					w := time.Now()
					ops := x.MatchLocal(data[ti], loc)
					matchNS := time.Since(w).Nanoseconds()
					w = time.Now()
					est := dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{})
					estNS := time.Since(w).Nanoseconds()
					w = time.Now()
					ent := dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{Entropy: true})
					entNS := time.Since(w).Nanoseconds()
					w = time.Now()
					blob, _, err := xdEncodeOpsPol([]xdSrc{{sums[bi], data[bi]}}, xdFromDw(ops), data[ti], sums[ti], opts)
					encNS := time.Since(w).Nanoseconds()
					ok := false
					if err == nil {
						got, derr := f18XdApply(blob, map[[32]byte][]byte{sums[bi]: data[bi]})
						ok = derr == nil && bytes.Equal(got, data[ti])
					}
					if !ok {
						t.Errorf("%s target %s base %s loc %d: trial blob does not reproduce the target (%v)", k, vs[ti].name, vs[bi].name, loc, err)
					}
					f18Emit(t, map[string]any{"kind": "F18_PRICE", "key": k, "target": vs[ti].name, "base": vs[bi].name,
						"ti": ti, "bi": bi, "loc": loc, "target_bytes": len(data[ti]), "true_bytes": len(blob), "est": est.Est,
						"est_lower": est.Lower, "est_upper": est.Upper, "est_entropy": ent.Est, "lit_bytes": est.Stats.LitBytes,
						"match_ns": matchNS, "est_ns": estNS, "ent_ns": entNS, "enc_ns": encNS, "index_ns": idxNS,
						"index_cpu_s": idxCPU, "verified": ok})
				}
			}
		}
	}
}
