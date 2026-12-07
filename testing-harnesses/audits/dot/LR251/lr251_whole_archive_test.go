package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLR251NativeWholeArchive(t *testing.T) {
	for _, family := range []string{"curl", "nginx", "lua", "zlib"} {
		t.Run(family, func(t *testing.T) {
			n := family + ".tar"
			p, e := os.ReadFile(filepath.Join(os.Getenv("LR251_INPUT"), n))
			mustOK(t, e)
			l := newAuthLab(t)
			l.s.writeBinaryManifests = true
			l.put(n, p)
			policy := OptimizePolicy{AuthPolicy: AuthPolicy{Order: "oldest", Bucket: "b", AllowRep: true, MinObject: 1, MinRepGroup: 1, HardCodecs: true}, Profile: "archive", Splice: true}
			dry, e := l.s.AuthorityOptimize(context.Background(), policy)
			mustOK(t, e)
			policy.Apply = true
			app, e := l.s.AuthorityOptimize(context.Background(), policy)
			mustOK(t, e)
			if app.Failed != 0 {
				t.Fatalf("%d optimizer failures", app.Failed)
			}
			l.close()
			l.open()
			l.exact("complete tar after native archive apply/reopen")
			l.verifyOK("complete tar archive deep verify")
			line, e := json.Marshal(struct {
				Input   int           `json:"input_B"`
				Chosen  OptimizeState `json:"chosen"`
				CDC     OptimizeState `json:"cdc_control"`
				Applied int           `json:"applied"`
			}{len(p), dry.Planned, dry.CDCOnly, app.Applied})
			mustOK(t, e)
			t.Logf("LR251 %s %s", family, line)
		})
	}
}
