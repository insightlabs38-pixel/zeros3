package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogZS118Standalone(t *testing.T) {
	root := os.Getenv("ZEROS3_ZS118_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "*.zst"))
	if e != nil || len(files) != 3 {
		t.Fatal("fixture", e)
	}
	for _, p := range files {
		t.Run(filepath.Base(p), func(t *testing.T) {
			b, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			var plain, units bytes.Buffer
			lim := repZstdLimits()
			res, e := repZSParse(bytes.NewReader(b), &plain, &units, repZSOptions{repZSLimits: lim})
			if e != nil {
				t.Fatal(e)
			}
			var a, c bytes.Buffer
			if _, e = repZSReplay(&a, res.Raw, bytes.NewReader(units.Bytes()), bytes.NewReader(plain.Bytes()), lim); e != nil || !bytes.Equal(a.Bytes(), b) {
				t.Fatal("exact in-memory replay", e)
			}
			if _, e = repZSReplay(&c, res.Raw, bufio.NewReader(bytes.NewReader(units.Bytes())), bytes.NewReader(plain.Bytes()), lim); e != nil || !bytes.Equal(c.Bytes(), b) {
				t.Fatal("exact ordinary buffered stream replay", e)
			}
			t.Logf("wire=%x plain=%x units=%d", sha256.Sum256(b), sha256.Sum256(plain.Bytes()), units.Len())
		})
	}
}
