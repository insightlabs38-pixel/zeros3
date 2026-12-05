package main

import (
	"bytes"
	"testing"
)

func TestMA42MultiPiece(t *testing.T) {
	for _, name := range []string{"tiny", "tiny256", "delta", "authentic"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			raw, _, a := ma42Fixture(t, name)
			p, err := repGTParsePackAt(bytes.NewReader(raw), int64(len(raw)), a, repGitLimits())
			if err != nil {
				t.Fatal(err)
			}
			if _, err = p.Resolve(); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			call := ma42ReplayLayout(raw, p, &out, true)
			if err = (gitDecoder{}).Decode(call); err != nil || !bytes.Equal(out.Bytes(), raw) {
				t.Fatalf("multi-piece with repeated headers: %v", err)
			}
		})
	}
}
