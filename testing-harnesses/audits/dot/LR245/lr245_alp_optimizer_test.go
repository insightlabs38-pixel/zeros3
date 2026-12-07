package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLR245ALPOptimize(t *testing.T) {
	for _, name := range []string{"alp_extended.zstd.parquet", "byte_stream_split.zstd.parquet"} {
		p, e := os.ReadFile(filepath.Join(os.Getenv("LR245_INPUT"), name))
		mustOK(t, e)
		for _, splice := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/splice=%v", name, splice), func(t *testing.T) {
				l := newAuthLab(t)
				l.s.writeBinaryManifests = true
				l.put(name, p)
				pol := OptimizePolicy{AuthPolicy: AuthPolicy{Order: "oldest", Bucket: "b", AllowRep: true, MinObject: 1, MinRepGroup: 1, HardCodecs: true}, Profile: "archive", Splice: splice}
				dry, e := l.s.AuthorityOptimize(context.Background(), pol)
				mustOK(t, e)
				pol.Apply = true
				got, e := l.s.AuthorityOptimize(context.Background(), pol)
				mustOK(t, e)
				l.close()
				l.open()
				l.exact("reopened archive plan")
				l.verifyOK("archive plan exact")
				t.Logf("original_B=%d options=%d dry_cdc=%d dry_rep=%d dry_logical_B=%d dry_layout_B=%d applied=%d failed=%d actual_rep=%d actual_cdc=%d changes=%+v", len(p), dry.Options, dry.Planned.CDC, dry.Planned.Reps, dry.Planned.LogicalBytes, dry.Planned.LayoutBytes, got.Applied, got.Failed, got.Planned.Reps, got.Planned.CDC, got.Changes)
			})
		}
	}
}
