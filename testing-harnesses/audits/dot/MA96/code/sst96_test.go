package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestMA96SSTCrossPath(t *testing.T) {
	path := filepath.Join(os.Getenv("MA86_ASSETS"), "go-snappy-1.sst")
	d, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range []repSSForm{repSSFormBlocks, repSSFormUKV, repSSFormFull} {
		seen := map[repSSID][]byte{}
		p, _, st, e := repSSEncode(bytes.NewReader(d), int64(len(d)), repSSOptions{Form: f}, func(_ string, id repSSID, b []byte) error {
			if id != sha256.Sum256(b) {
				t.Fatal("SST digest")
			}
			if _, had := seen[id]; !had {
				seen[id] = bytes.Clone(b)
			}
			return nil
		})
		if e != nil {
			t.Fatal(f, e)
		}
		get := func(id repSSID) ([]byte, error) {
			v, ok := seen[id]
			if !ok {
				return nil, io.EOF
			}
			return v, nil
		}
		var b bytes.Buffer
		sum := sha256.New()
		if _, e := repSSDecodeRange(&b, p, get, 0, int64(len(d)), repSSLimits{}); e != nil || !bytes.Equal(d, b.Bytes()) {
			t.Fatal(f, "whole", e)
		}
		for _, i := range []int{0, 4, 4095, len(d) / 3, len(d)/2 + 11, len(d) - 33, len(d)} {
			b.Reset()
			span := min(4096, len(d)-i)
			st, e := repSSDecodeRange(&b, p, get, int64(i), int64(span), repSSLimits{})
			if e != nil || !bytes.Equal(b.Bytes(), d[i:i+span]) {
				t.Fatal(f, i, e)
			}
			fmt.Fprintf(sum, "%+v;", st)
		}
		t.Logf("sst form=%d snappy_blocks=%d wire=%x exact_ranges=%x", f, st.CompBlocks[repSSCompSnappy&7], sha256.Sum256(p), sum.Sum(nil))
	}
}
