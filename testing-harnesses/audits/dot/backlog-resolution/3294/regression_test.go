package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestBacklogNativeRecallRecheck3294(t *testing.T) {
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
		t.Fatal("initial actual recall", st)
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
	var have []int
	var original [][]byte = make([][]byte, len(job.Need))
	for j, l := range job.Need {
		if len(l) > 0 {
			have = append(have, j)
			original[j], e = os.ReadFile(recallPath(x.job, "done", j))
			must(e)
		}
	}
	if len(have) < 2 {
		t.Fatal("actual multi-column root")
	}
	c, e := checkRecall(x.job)
	must(e)
	if !c.Complete || c.Invalidated != 0 || c.Checked == 0 || c.Checked != c.Sound {
		t.Fatal("sound check", c)
	}
	for _, j := range have {
		b, e := os.ReadFile(recallPath(x.job, "done", j))
		must(e)
		if !bytes.Equal(b, original[j]) {
			t.Fatal("sound marks rewritten")
		}
	}
	turn := func(dir string, j, s int) {
		lo, _ := g.span(j, s)
		f, e := os.OpenFile(recallPath(dir, "col", j), os.O_RDWR, 0)
		must(e)
		var b [1]byte
		_, e = f.ReadAt(b[:], lo)
		must(e)
		b[0] ^= 1
		_, e = f.WriteAt(b[:], lo)
		must(e)
		must(f.Sync())
		must(f.Close())
	}
	j1, j2 := have[0], have[1]
	s1, s2 := job.Need[j1][0], job.Need[j2][len(job.Need[j2])-1]
	turn(x.job, j1, s1)
	lo2, hi2 := g.span(j2, s2)
	must(os.Truncate(recallPath(x.job, "col", j2), lo2))
	dn, e := os.OpenFile(recallPath(x.job, "done", j1), os.O_APPEND|os.O_WRONLY, 0)
	must(e)
	_, e = dn.Write([]byte{1, 2})
	must(e)
	must(dn.Sync())
	must(dn.Close())
	if e = checkRecallRoot3293(t, x, x.job); e == nil {
		t.Fatal("damaged stage read")
	}
	bad, e := checkRecall(x.job)
	must(e)
	if bad.Complete || bad.Invalidated != 2 || bad.Media[j1].Invalidated != 1 || bad.Media[j2].Invalidated != 1 {
		t.Fatal("only two marks invalidated", bad)
	}
	for _, q := range []struct{ j, s int }{{j1, s1}, {j2, s2}} {
		done, e := readRecallDone(x.job, q.j, g.slices(q.j))
		must(e)
		if done[q.s] {
			t.Fatal("damaged mark remains")
		}
	}
	b, e := os.ReadFile(recallPath(x.job, "done", j1))
	must(e)
	if len(b)%4 != 0 {
		t.Fatal("cut tail survived canonical rewrite")
	}
	st, e = runRecall(x.job, nil, nil, nil, x.media, geo, false)
	must(e)
	lo1, hi1 := g.span(j1, s1)
	if st.Status != "complete" || st.Media[j1].NewBytes != hi1-lo1 || st.Media[j2].NewBytes != hi2-lo2 {
		t.Fatal("restaged only invalidated bytes", st)
	}
	must(checkRecallRoot3293(t, x, x.job))
	must(os.Remove(recallPath(x.job, "col", j1)))
	bad, e = checkRecall(x.job)
	must(e)
	if bad.Invalidated != len(job.Need[j1]) || bad.Complete {
		t.Fatal("missing staged column", bad)
	}
	st, e = runRecall(x.job, nil, nil, nil, x.media, geo, false)
	must(e)
	if st.Status != "complete" {
		t.Fatal(st)
	}
	must(checkRecallRoot3293(t, x, x.job))
	lock, e := flockStore(x.job, ".", syscall.LOCK_EX, false)
	must(e)
	if _, e = checkRecall(x.job); e == nil {
		lock.release()
		t.Fatal("check ignored writer lock")
	}
	if _, e = runRecall(x.job, nil, nil, nil, x.media, geo, false); e == nil {
		lock.release()
		t.Fatal("stage ignored writer lock")
	}
	lock.release()
	lost := filepath.Join(filepath.Dir(x.job), "lost")
	var rest []string
	for j, p := range x.media {
		if j != j1 {
			rest = append(rest, p)
		}
	}
	st, e = runRecall(lost, []archiveRoot{x.root}, nil, []int{j1}, rest, geo, false)
	must(e)
	if st.Status != "complete" || st.Rebuilt == 0 {
		t.Fatal("initial lost reconstruction", st)
	}
	must(checkRecallRoot3293(t, x, lost))
	turn(lost, j1, s1)
	bad, e = checkRecall(lost)
	must(e)
	if bad.Invalidated != 1 || bad.Complete {
		t.Fatal("reconstructed slice invalidation", bad)
	}
	st, e = runRecall(lost, nil, nil, nil, nil, geo, false)
	must(e)
	if st.Status != "complete" || st.Rebuilt != 1 {
		t.Fatal("lost row rebuild without media", st)
	}
	must(checkRecallRoot3293(t, x, lost))
	c, e = checkRecall(lost)
	must(e)
	if !c.Complete || c.Invalidated != 0 {
		t.Fatal("final checked", c)
	}
	runArchive([]string{"recall", "-job", lost, "-check"})
	t.Logf("actual source=%d staged=%d checked=%d; corrupt+short re-staged exactly, missing col and lost reconstruction exact", len(x.data), st.Staged, c.Checked)
}
