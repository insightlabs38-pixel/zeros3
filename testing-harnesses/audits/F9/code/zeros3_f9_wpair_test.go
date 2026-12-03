//go:build f9wpair

package main

// F9 windowed codec on given pairs (audit harness): the record the engine's windowed single-base codec (used
// for objects above 32 MiB) writes for target T from base B, with the engine's default parameters for that base.
//
//	F9_PAIRS=base:target,... F9_OUT=out.jsonl go test -tags f9wpair -run TestF9WPair .

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestF9WPair(t *testing.T) {
	pairs, out := os.Getenv("F9_PAIRS"), os.Getenv("F9_OUT")
	if pairs == "" || out == "" {
		t.Skip("set F9_PAIRS, F9_OUT")
	}
	f, err := os.Create(out)
	mustOKTB(t, err)
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, p := range strings.Split(pairs, ",") {
		bp, tp, _ := strings.Cut(p, ":")
		b, err := os.ReadFile(bp)
		mustOKTB(t, err)
		tg, err := os.ReadFile(tp)
		mustOKTB(t, err)
		wp := configuredAuthWParams(1, int64(len(b)), authWindowTuning{})
		idx, err := dwDcoreBuildWIndex(bytes.NewReader(b), int64(len(b)), wp.Anchor, 1, nil)
		mustOKTB(t, err)
		var buf bytes.Buffer
		t0 := time.Now()
		st, err := dwDcoreWEncode(&buf, bytes.NewReader(tg), int64(len(tg)), bytes.NewReader(b), int64(len(b)), idx, wp)
		mustOKTB(t, err)
		row := map[string]any{"base": filepath.Base(bp), "target": filepath.Base(tp), "record": buf.Len(), "frames": st.Frames,
			"literal": st.LiteralBytes, "copy": st.CopyBytes, "encode_s": time.Since(t0).Seconds(), "window": wp.Window, "segment": wp.Segment}
		mustOKTB(t, enc.Encode(row))
		t.Log(row)
	}
}
