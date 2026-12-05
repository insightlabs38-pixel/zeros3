package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestLR44NativeGrowth(t *testing.T) {
	original, e := m71Corpus("log")
	m71OK(t, e)
	for _, stride := range []int{16384, 8192, 4096, 2048, 1024, 768, 640, 512} {
		t.Run(fmt.Sprint(stride), func(t *testing.T) {
			base := m71Gzip(t, original, stride)
			_, st, e := splitTranslationGzip(base)
			if e != nil {
				l44Log(t, map[string]any{"type": "growth", "stride": stride, "result": "source refused", "detail": e.Error()})
				return
			}
			store := &m71Store{p: make(map[[32]byte][]byte)}
			parts := m71Members(store, base, 32768)
			var originalLayout *deflateTranslatePlan
			var closure []repMember
			var legacyWire, legacyPlain int
			l44ObserveTranslation = func(i translateIndex, m []repMember, off int, mode byte, w, j int) {
				originalLayout = &deflateTranslatePlan{index: i, baseOffset: off, mode: mode, corrected: mode == 1}
				closure = m
				legacyWire, legacyPlain = w, j
			}
			defer func() { l44ObserveTranslation = nil }()
			_, _, _, legacyErr := compileDeflateTranslation(context.Background(), base, base, "exact", parts, store.add)
			if originalLayout == nil {
				if legacyErr == nil {
					t.Fatal("compile did not provide recipe receipt")
				}
				l44Log(t, map[string]any{"type": "growth", "stride": stride, "source_blocks": len(st.Blocks), "result": "compiler refused before packing", "detail": legacyErr.Error()})
				return
			}
			ok := legacyErr == nil
			packed, pplain, e := l44Encode(originalLayout, "packed", true)
			m71OK(t, e)
			alt, e := l44Decode(packed)
			m71OK(t, e)
			out, _, e := alt.read(0, len(base), len(packed), l44Fetch(m71Case{store: store}))
			m71OK(t, e)
			if sha256.Sum256(out) != sha256.Sum256(base) {
				t.Fatal("growth holdout differs")
			}
			r := repObject{Kind: repKindDeflateTranslate, Size: int64(len(base)), Members: closure, Recipe: packed}
			body, e := r.marshal()
			m71OK(t, e)
			native := false
			if !ok && len(body) <= repDirectMax {
				fixture := m71Case{store: store, call: &repCall{Rep: &r}}
				physical, nid, _ := l44BuildNative(t, fixture, body, nil)
				defer physical.Close()
				retrieved, e := physical.casRead(nid)
				m71OK(t, e)
				if sha256.Sum256(retrieved) != nid {
					t.Fatal("native alternate metadata hash differs")
				}
				actual, e := unmarshalRep(retrieved, repProdLimits)
				m71OK(t, e)
				candidate, e := l44Decode(actual.Recipe)
				m71OK(t, e)
				b, _, e := candidate.read(0, len(base), len(actual.Recipe), physical.casRead)
				m71OK(t, e)
				if sha256.Sum256(b) != sha256.Sum256(base) {
					t.Fatal("native packed alternate growth proof failed")
				}
				native = true
			}
			l44Log(t, map[string]any{"type": "growth", "stride": stride, "source_blocks": len(st.Blocks), "frames": len(alt.index.Frames),
				"members": len(closure), "legacy_plain_B": legacyPlain, "legacy_wire_B": legacyWire, "legacy_ok": ok,
				"legacy_over_recipe_cap": legacyWire > repDirectMax, "legacy_over_expansion_cap": legacyPlain > (4 << 20),
				"packed_plain_B": len(pplain), "packed_wire_B": len(packed), "packed_rep_B": len(body), "packed_direct_rep": len(body) <= repDirectMax, "native_pack_roundtrip": native, "result": "exact alternate"})
		})
	}
}
