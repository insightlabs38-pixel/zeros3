package main

import (
	"bytes"
	"context"
	"fmt"
	"testing"
	"time"
)

func TestMA1414ActualStagingScope(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	const n = 2400
	for i := range n {
		k := fmt.Sprintf("folder/k-%07d", i)
		_, e = s.PutObject("b", k, df72Text(3500+i, 4096), "text/plain", nil)
		mustOK(t, e)
		if (i+1)%60 == 0 {
			s.sealSegments()
		}
	}
	s.sealSegments()
	mustOK(t, s.Close())
	for _, online := range []bool{false, true} {
		t.Run(fmt.Sprint("online=", online), func(t *testing.T) {
			dir := t.TempDir()
			copyTreeT(t, root, dir)
			ma1414Workers.Store(0)
			ma1414Local.Store(0)
			var written int
			if !online {
				r, e := repackStore(dir, repackOptions{MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, TargetBytes: 2 << 20, Compress: true})
				mustOK(t, e)
				written = r.PacksWritten
			} else {
				x := b4OpenMaint(t, dir)
				opt := defaultMaintOptions()
				opt.MaxSourcePacks = 16
				opt.TargetBytes = 2 << 20
				ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
				r, e := x.maintainOnline(ctx, opt)
				cancel()
				mustOK(t, e)
				written = r.PacksWritten
				mustOK(t, x.Close())
			}
			workers, locals := ma1414Workers.Load(), ma1414Local.Load()
			if written == 0 || workers == 0 {
				t.Fatal("fixture did not exercise real parallel rewriting", written, workers)
			}
			if online && locals != 0 || !online && locals != workers {
				t.Fatal("worker-local handles wrong scope", online, workers, locals)
			}
			p, e := OpenStore(dir)
			mustOK(t, e)
			defer p.Close()
			v, e := p.Verify(true)
			mustOK(t, e)
			if !v.OK() {
				t.Fatal("verified result")
			}
			for i := 0; i < n; i += 17 {
				_, got, e := p.GetObject("b", fmt.Sprintf("folder/k-%07d", i))
				mustOK(t, e)
				if !bytes.Equal(got, df72Text(3500+i, 4096)) {
					t.Fatal("visible body changed", i)
				}
			}
			t.Logf("MA1414 online=%t packs_written=%d workers=%d local_handles=%d", online, written, workers, locals)
		})
	}
}
