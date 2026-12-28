package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogIncumbentRecallStageRecheck3293(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	x := makeRecallFixture3293(t)
	geo := mediaGeometries["none"]
	st, e := runRecall(x.job, []archiveRoot{x.root}, nil, nil, x.media, geo, false)
	must(e)
	if st.Status != "complete" {
		t.Fatal("actual complete recall", st)
	}
	must(checkRecallRoot3293(t, x, x.job))
	var job RecallJob
	raw, e := os.ReadFile(filepath.Join(x.job, recallFile))
	must(e)
	must(json.Unmarshal(raw, &job))
	var info MediumInfo
	raw, e = os.ReadFile(filepath.Join(x.job, "medium.json"))
	must(e)
	must(json.Unmarshal(raw, &info))
	g := recoveryGeom(info.ArchiveBytes, info.DataMedia, info.Media-info.DataMedia)
	j, s := -1, -1
	for k, l := range job.Need {
		if len(l) > 0 {
			j, s = k, l[0]
			break
		}
	}
	if j < 0 {
		t.Fatal("actual root needs no content")
	}
	lo, hi := g.span(j, s)
	p := recallPath(x.job, "col", j)
	f, e := os.OpenFile(p, os.O_RDWR, 0)
	must(e)
	var one [1]byte
	_, e = f.ReadAt(one[:], lo)
	must(e)
	one[0] ^= 1
	_, e = f.WriteAt(one[:], lo)
	must(e)
	must(f.Sync())
	must(f.Close())
	// An ordinary rerun trusts the durable done bitmap; existing read checks
	// still reject the accidentally damaged staging bytes.
	st, e = runRecall(x.job, nil, nil, nil, x.media, geo, false)
	must(e)
	if st.Status != "complete" || st.Media[j].NewBytes != 0 {
		t.Fatal("incumbent behavior changed", st)
	}
	if e = checkRecallRoot3293(t, x, x.job); e == nil {
		t.Fatal("expected damaged root read refusal")
	}
	t.Logf("actual source bytes=%d staged=%d damaged slice=%d/%d bytes=%d incumbent status=%s and read refusal=%v", len(x.data), st.Staged, j, s, hi-lo, st.Status, e)
}
