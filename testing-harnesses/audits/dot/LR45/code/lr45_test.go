package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

func lr45Input(shape string) (base, target []byte) {
	switch shape {
	case "amplified", "perfect":
		const size = 34*(1<<20) + 4139
		base = make([]byte, 0, size)
		target = make([]byte, 0, size)
		for off := 0; off < size; off += 1 << 20 {
			n := min(1<<20, size-off)
			p := m73Data(n, uint64(off/(1<<20)%5+445), true)
			base = append(base, p...)
			if shape == "amplified" {
				for j := 11; j < n; j += 91739 {
					p[j] ^= 253
				}
			}
			target = append(target, p...)
		}
		return
	case "random-sparse", "unrelated":
		base = m73Data(4*(1<<20)+9151, 77, true)
		target = bytes.Clone(base)
		if shape == "unrelated" {
			target = m73Data(len(base), 88, true)
			return
		}
		for i := 93; i < len(target); i += 71419 {
			target[i] ^= 77
		}
		return
	case "gofmt", "source", "tar":
		var e error
		path := map[string]string{"gofmt": os.Getenv("MA73_GOFMT"), "source": os.Getenv("LR45_SOURCE"), "tar": os.Getenv("LR45_TAR")}[shape]
		base, e = os.ReadFile(path)
		if e != nil {
			panic(e)
		}
		target = bytes.Clone(base)
		// Representative original data; target derivation is deliberately controlled:
		// relocate two long nonoverlapping pieces and modify sparse positions.
		k := len(base) / 13
		copy(target[k:3*k], base[8*k:10*k])
		copy(target[8*k:10*k], base[k:3*k])
		for i := 101; i < len(target); i += 98317 {
			target[i] ^= 91
		}
		return
	}
	panic("unknown shape " + shape)
}

func TestLR45NativePanel(t *testing.T) {
	for _, shape := range []string{"amplified", "perfect", "random-sparse", "unrelated", "gofmt", "source", "tar"} {
		b, tg := lr45Input(shape)
		for _, cfg := range [][4]int{{1, 16, 0, 8}, {1, 64, 16, 32}, {2, 16, 16, 32}, {2, 64, 0, 8}} {
			label := fmt.Sprintf("%s/w%d/page%d/loc%d/cap%d", shape, cfg[0], cfg[1], cfg[2], cfg[3])
			t.Run(label, func(t *testing.T) {
				target, rawBase := bytes.NewReader(tg), bytes.NewReader(b)
				base := &m73Meter{ReaderAt: rawBase}
				sum := sha256.Sum256(b)
				w := authWParams(cfg[0], int64(len(b)))
				w.PageSize, w.Locality, w.CachePages = cfg[1]<<10, cfg[2], cfg[3]
				w.Coded, w.Resid, w.Demote = true, true, true
				idx, e := dwDcoreBuildWIndex(base, int64(len(b)), w.Anchor, w.Workers, &sum)
				m73OK(t, e)
				buildB, buildCalls := base.n.Load(), base.c.Load()
				var blob bytes.Buffer
				start := time.Now()
				st, e := dwDcoreWEncode(&blob, target, int64(len(tg)), base, int64(len(b)), idx, w)
				m73OK(t, e)
				elapsed := time.Since(start)
				wr, e := dwDcoreOpenWRecord(bytes.NewReader(blob.Bytes()), int64(blob.Len()))
				m73OK(t, e)
				got := sha256.New()
				ds, e := wr.Decode(got, rawBase, w)
				m73OK(t, e)
				th := sha256.Sum256(tg)
				if !bytes.Equal(got.Sum(nil), th[:]) {
					t.Fatal("decoded object fingerprint")
				}
				for _, off := range []int{0, 1, (1 << 20) - 39, (1 << 20) + 11, len(tg) - 771} {
					n := min(771, len(tg)-off)
					pg, _, e := wr.DecodeRange(rawBase, w, int64(off), int64(n))
					m73OK(t, e)
					if !bytes.Equal(pg, tg[off:off+n]) {
						t.Fatal("wrong range")
					}
				}
				if st.LiteralBytes+st.CopyBytes != int64(len(tg)) || st.RecordBytes != int64(blob.Len()) {
					t.Fatal("stats divergence")
				}
				m73Log(t, map[string]any{"label": label, "sha": fmt.Sprintf("%x", sha256.Sum256(blob.Bytes())), "target_B": len(tg), "record_B": blob.Len(), "frames": wr.Frames(), "encode_B": base.n.Load() - buildB, "encode_calls": base.c.Load() - buildCalls, "index_B": buildB, "decode_base_B": ds.BaseReadBytes, "encode_ns": elapsed.Nanoseconds()})
			})
		}
	}
}

func BenchmarkLR45Native(b *testing.B) {
	for _, shape := range []string{"amplified", "perfect", "gofmt", "source", "tar", "unrelated"} {
		b.Run(shape, func(b *testing.B) {
			raw, t := lr45Input(shape)
			base := &m73Meter{ReaderAt: bytes.NewReader(raw)}
			trg := bytes.NewReader(t)
			sum := sha256.Sum256(raw)
			w := authWParams(1, int64(len(raw)))
			w.Coded, w.Resid, w.Demote = true, true, true
			w.Locality = 16
			idx, e := dwDcoreBuildWIndex(base, int64(len(raw)), w.Anchor, w.Workers, &sum)
			m73OK(b, e)
			initB, initC := base.n.Load(), base.c.Load()
			b.SetBytes(int64(len(t)))
			b.ReportAllocs()
			for b.Loop() {
				st, e := dwDcoreWEncode(io.Discard, trg, int64(len(t)), base, int64(len(raw)), idx, w)
				m73OK(b, e)
				if st.CopyBytes+st.LiteralBytes != int64(len(t)) {
					b.Fatal("wrong size")
				}
			}
			b.ReportMetric(float64(base.n.Load()-initB)/float64(b.N), "baseB/op")
			b.ReportMetric(float64(base.c.Load()-initC)/float64(b.N), "calls/op")
		})
	}
}
