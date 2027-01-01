package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPositionRunsNativeFallback5051(t *testing.T) {
	for _, p := range []string{"wide-dict", "optional", "delta"} {
		b, e := os.ReadFile(filepath.Join("/tmp/zs-runs5051", p+".parquet"))
		if e != nil {
			t.Fatal(e)
		}
		f, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repStructuredParquetLimits())
		if e != nil {
			t.Fatal(e)
		}
		if p == "wide-dict" {
			_, e = tablePathRuns(bytes.NewReader(b), f, &f.RowGroups[0].Chunks[0])
			if !errors.Is(e, errTablePathRunFallback) {
				t.Fatal("wide dictionary did not retain ordinary decoder", e)
			}
		}
		a, e := tableReadPositionsStock5051(bytes.NewReader(b), int64(len(b)), nil)
		if e != nil {
			t.Fatal(p, e)
		}
		c, e := tableReadPositions(bytes.NewReader(b), int64(len(b)), nil)
		if e != nil || !slices.Equal(a, c) {
			t.Fatal(p, len(c), e)
		}
		h := sha256.New()
		for _, x := range c {
			h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(x.path))))
			h.Write([]byte(x.path))
			h.Write(binary.LittleEndian.AppendUint64(nil, uint64(x.pos)))
		}
		if len(c) != 9214 || hex.EncodeToString(h.Sum(nil)) != "9e322876748d93a0ea4dc88d27dfd86f7cab05cc8a6f908d611d072130d4e523" {
			t.Fatal(p, "independent producer proof")
		}
	}
}
