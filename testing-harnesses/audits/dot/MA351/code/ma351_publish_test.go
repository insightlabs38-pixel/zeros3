package main

import (
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkMA351PublishNative(b *testing.B) {
	if p := os.Getenv("MA347_NATIVE_PACK"); p != "" {
		r, e := os.Open(p)
		if e != nil {
			b.Fatal(e)
		}
		stat, e := r.Stat()
		if e != nil {
			b.Fatal(e)
		}
		es, sha, e := readPackLayout(r, stat.Size())
		r.Close()
		if e != nil {
			b.Fatal(e)
		}
		parent := b.TempDir()
		b.ReportAllocs()
		for b.Loop() {
			b.StopTimer()
			root, e := os.MkdirTemp(parent, "case-")
			if e != nil {
				b.Fatal(e)
			}
			st, e := openStoreWith(root, true, true, true)
			if e != nil {
				b.Fatal(e)
			}
			path := filepath.Join(root, "tmp", "proof.tmp")
			src, e := os.Open(p)
			if e != nil {
				b.Fatal(e)
			}
			dst, e := os.Create(path)
			if e != nil {
				b.Fatal(e)
			}
			if _, e = io.Copy(dst, src); e != nil {
				b.Fatal(e)
			}
			src.Close()
			if e = dst.Sync(); e != nil {
				b.Fatal(e)
			}
			if e = dst.Close(); e != nil {
				b.Fatal(e)
			}
			b.StartTimer()
			info, e := st.publishPackExact(tierHot, path, es, &sha)
			b.StopTimer()
			if e != nil || info.id != hex.EncodeToString(sha[:]) || info.records != len(es) {
				b.Fatal(info, e)
			}
			for _, i := range []int{0, len(es) - 1} {
				if got, e := st.casStat(es[i].sha); e != nil || got != int64(es[i].logical) {
					b.Fatal(i, got, e)
				}
			}
			if e = st.Close(); e != nil {
				b.Fatal(e)
			}
			if e = os.RemoveAll(root); e != nil {
				b.Fatal(e)
			}
			b.StartTimer()
		}
	}
}
