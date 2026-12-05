package main

import "testing"

// Both arms reuse a genuinely owned output with benchmark setup excluded.
// The first metadata benchmark's artificial 32 KiB buffer was not modeled
// the same by escape analysis in the two binaries.
var ma34OwnedHeader []byte

func BenchmarkMA34HeaderOwned(b *testing.B) {
	var blocks []repIRBlockMeta
	for _, a := range ma33Archives(b) {
		if a.name != "multi" && a.name != "lua" {
			continue
		}
		_, st, err := splitTranslationGzip(a.gz)
		if err != nil {
			b.Fatal(err)
		}
		for _, x := range st.Blocks {
			if x.Kind == repDFDynamic {
				blocks = append(blocks, repIRBlockMeta{Final: x.Final, Kind: x.Kind,
					NTokens: len(x.Tokens), HLIT: x.HLIT, HDIST: x.HDIST,
					HCLEN: x.HCLEN, CLLens: x.CLLens, CLSyms: x.CLSyms})
			}
		}
	}
	if len(blocks) < 5 {
		b.Fatal("too few authentic dynamic headers")
	}
	out := make([]byte, 0, 32<<10)
	b.ReportAllocs()
	start := ma33CPU()
	defer ma33ReportCPU(b, start)
	for b.Loop() {
		out = out[:0]
		for i := range blocks {
			out = repIRencodeBlockMeta(out, &blocks[i], 0)
		}
		ma34OwnedHeader = out
	}
}
