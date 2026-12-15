package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"testing"
)

func TestMA3778Trace(t *testing.T) {
	l := newAuthLab(t)
	tree := b8Tree(7, 18)
	l.put("rel/a.zip", b8Zip(t, tree))
	l.put("rel/a.tar", b8Tar(t, tree, 1700000000))
	l.put("rel/b.zip", b8Zip(t, b8Edit(b8Tree(7, 18), 3)))
	p := OptimizePolicy{}
	p.noLZRCFrames = true
	if b8Optimize(t, l, p).Failed != 0 {
		t.Fatal("optimizer did not publish fixture")
	}
	recs := b8Forms(t, l)
	key := ""
	for _, k := range []string{"rel/a.zip", "rel/b.zip"} {
		r := recs[k]
		if r == nil || r.Root == nil || r.Form != authFormRep || len(r.Bases) == 0 {
			continue
		}
		scope, e := l.s.repRootReplay(r.Root)
		mustOK(t, e)
		if scope.canon && scope.codec && scope.zipSeek {
			key = k
			break
		}
	}
	if key == "" {
		t.Fatal("no indexed supported authority fixture")
	}
	rec := recs[key]
	raw := l.want[key]
	t.Logf("MA3778 fixture file=%s sha=%x recipe=%x bases=%d", key, sha256.Sum256(raw), rec.Root.Rep, len(rec.Bases))
	if len(raw) < 128<<10 {
		t.Fatal("expected wider source")
	}
	spans := [][2]int{{0, 4096}, {53, 100}, {len(raw) / 2, 4096}, {len(raw) - 4096, 4096}, {len(raw) / 2, 32 << 10}, {len(raw)/2 - 1000, 3049}}
	for shape, q := range spans {
		for round := 0; round < 5; round++ {
			if round == 0 || round == 3 {
				l.s.repCache().purge()
			}
			ctx := l.s.newAuthCtx()
			ctx.structuredRange = int64(q[1]) <= authStructuredRangeMax
			src := l.s.newRepSource(rec.Root.Descs, nil)
			rb := &authRepBody{c: ctx, rec: rec, depth: 1}
			reader, e := l.s.repOpenEnvReader(rb.env(src, l.s.repCache()), src, rec.Root, byteRange{int64(q[0]), int64(q[0] + q[1] - 1)}, ctx.close)
			mustOK(t, e)
			if reader == nil {
				t.Fatal("authority representation did not open")
			}
			var out bytes.Buffer
			for {
				b, e := reader.next()
				out.Write(b)
				if e == io.EOF {
					break
				}
				mustOK(t, e)
			}
			reader.close()
			if !bytes.Equal(out.Bytes(), raw[q[0]:q[0]+q[1]]) {
				t.Fatal("range bytes changed")
			}
			t.Logf("MA3778 work shape=%d offset=%d size=%d round=%d plain=%d units=%d unitBytes=%d outputs=%d restarts=%d chunks=%d stored=%d logical=%d packs=%d pieces=%d pieceBytes=%d shared=%d windows=%d programs=%d programBytes=%d dicts=%d",
				shape, q[0], q[1], round, src.codec.PlainBytes, src.codec.Units, src.codec.UnitBytes, src.codec.OutBytes, src.codec.Restarts,
				src.stats.Chunks, src.stats.StoredBytes, src.stats.LogicalBytes, len(src.stats.Packs), ctx.st.pieceReads.Load(), ctx.st.pieceBytes.Load(), ctx.st.sharedHits.Load(), ctx.st.windows.Load(), ctx.st.progs.Load(), ctx.st.progBytes.Load(), ctx.st.dicts.Load())
		}
	}
	t.Log("MA3778 exact: six authority replay clip shapes, 30 source-identical ranges")
}
