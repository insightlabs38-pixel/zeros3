package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogSharedBr468(t *testing.T) {
	root := os.Getenv("ZEROS3_BR468_CORPUS")
	if root == "" {
		t.Fatal("fixture root")
	}
	raw, e := os.ReadFile(filepath.Join(root, "receipts.json"))
	if e != nil {
		t.Fatal(e)
	}
	var cases []struct {
		Name, Input, Output string
		Extension           bool
		Oracle              string
	}
	if e = json.Unmarshal(raw, &cases); e != nil || len(cases) != 7 {
		t.Fatal(e, len(cases))
	}
	if e = hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			src, e := os.ReadFile(filepath.Join(root, c.Output))
			if e != nil {
				t.Fatal(e)
			}
			want, e := os.ReadFile(filepath.Join(root, c.Input))
			if e != nil {
				t.Fatal(e)
			}
			at := time.Now()
			got, e := hcBrotliz3Decode(src, len(want))
			wall := time.Since(at)
			t.Logf("extension=%t encoded=%d raw=%d native_error=%v exact=%t wall=%s oracle=%s", c.Extension, len(src), len(want), e, bytes.Equal(got, want), wall, c.Oracle)
			if !c.Extension && (e != nil || !bytes.Equal(got, want)) {
				t.Fatal("ordinary native baseline", e)
			}
			if c.Extension && e == nil && !bytes.Equal(got, want) {
				t.Fatal("extension returned non-exact bytes")
			}
		})
	}
}
