package main

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"
)

func TestMA698PathExact(t *testing.T) {
	for _, dir := range []string{"", "/", ".", "path", "path/", "/tmp//plan-cache/", "./trailing/../plan", "./unicode-é"} {
		c := rgPlanCache{dir: dir}
		for i := range 17 {
			k := sha256.Sum256([]byte{byte(i)})
			for j := range 256 {
				want := filepath.Join(dir, string(rune(byte(j)))+hex.EncodeToString(k[:]))
				if got := c.path(byte(j), k); got != want {
					t.Fatalf("cache identity dir=%q kind=%d got=%q want=%q", dir, j, got, want)
				}
			}
		}
	}
}

var ma698PathSink string

func BenchmarkMA698Name(b *testing.B) {
	c := rgPlanCache{dir: "/tmp/scratch/my/current/production/plan-cache"}
	k := sha256.Sum256([]byte{69, 8, 0, 1, 2})
	b.Run("stock", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ma698PathSink = filepath.Join(c.dir, string(rune(byte('P')))+hex.EncodeToString(k[:]))
		}
	})
	b.Run("stack", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ma698PathSink = c.path('P', k)
		}
	})
}
