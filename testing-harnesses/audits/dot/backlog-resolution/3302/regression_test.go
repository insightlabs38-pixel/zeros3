package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeRecallDigestBinding3302(t *testing.T) {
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
		t.Fatal(st)
	}
	must(checkRecallRoot3293(t, x, x.job))
	getJob := func() RecallJob {
		var j RecallJob
		b, e := os.ReadFile(filepath.Join(x.job, recallFile))
		must(e)
		must(json.Unmarshal(b, &j))
		return j
	}
	putJob := func(j RecallJob) {
		b, e := json.MarshalIndent(j, "", " ")
		must(e)
		must(writeFileSync(filepath.Join(x.job, recallFile), append(b, '\n')))
	}
	job := getJob()
	path := filepath.Join(x.job, "slices.bin")
	table, e := os.ReadFile(path)
	must(e)
	if job.SliceTableSHA == "" || job.SliceTableSHA != recallTableSHA(table) {
		t.Fatal("initial job table binding", job.SliceTableSHA)
	}
	ck, e := checkRecall(x.job, nil)
	must(e)
	if ck.Unmarked != 0 || ck.Status != "checked" || !strings.Contains(ck.DigestTable, "bound") {
		t.Fatal("bound check", ck)
	}
	ck, e = checkRecall(x.job, x.media[:1])
	must(e)
	if !ck.ComparedMedia || ck.Unmarked != 0 || ck.Status != "checked" {
		t.Fatal("prior independent physical verification not preserved", ck)
	}
	done := map[int][]byte{}
	for j, l := range job.Need {
		if len(l) > 0 {
			b, e := os.ReadFile(recallPath(x.job, "done", j))
			must(e)
			done[j] = b
		}
	}
	unchanged := func() {
		t.Helper()
		for j, want := range done {
			b, e := os.ReadFile(recallPath(x.job, "done", j))
			must(e)
			if !bytes.Equal(b, want) {
				t.Fatal("proven marks changed during table failure", j)
			}
		}
	}
	corrupted := bytes.Clone(table)
	corrupted[0] ^= 1
	must(os.WriteFile(path, corrupted, 0600))
	if m, e := openRecallSet(x.job); e == nil {
		m.Close()
		t.Fatal("damaged digest table accepted")
	}
	if _, e = checkRecall(x.job, nil); e == nil {
		t.Fatal("check used damaged digest table")
	}
	if _, e = runRecall(x.job, nil, nil, nil, nil, geo, false); e == nil {
		t.Fatal("resume used damaged digest table")
	}
	unchanged()
	st, e = runRecall(x.job, nil, nil, nil, x.media[:1], geo, false)
	must(e)
	if st.Status != "complete" {
		t.Fatal(st)
	}
	b, e := os.ReadFile(path)
	must(e)
	if !bytes.Equal(b, table) {
		t.Fatal("verified media failed to restore exact digest table")
	}
	unchanged()
	must(checkRecallRoot3293(t, x, x.job))
	must(os.Remove(path))
	st, e = runRecall(x.job, nil, nil, nil, x.media[1:2], geo, false)
	must(e)
	if st.Status != "complete" {
		t.Fatal(st)
	}
	b, e = os.ReadFile(path)
	must(e)
	if !bytes.Equal(b, table) {
		t.Fatal("missing table not restored")
	}
	unchanged()
	// A legacy local job is still readable and transparently bound once a
	// real medium independently proves its directory.
	legacy := getJob()
	legacy.SliceTableSHA = ""
	putJob(legacy)
	ck, e = checkRecall(x.job, nil)
	must(e)
	if !strings.Contains(ck.DigestTable, "legacy") || ck.Unmarked != 0 {
		t.Fatal("legacy check", ck)
	}
	st, e = runRecall(x.job, nil, nil, nil, x.media[:1], geo, false)
	must(e)
	if getJob().SliceTableSHA != job.SliceTableSHA {
		t.Fatal("verified legacy upgrade")
	}
	unchanged()
	must(checkRecallRoot3293(t, x, x.job))
	wrong := getJob()
	wrong.SliceTableSHA = strings.Repeat("0", 64)
	putJob(wrong)
	if _, e = runRecall(x.job, nil, nil, nil, x.media[:1], geo, false); e == nil {
		t.Fatal("mismatched job binding silently overwritten")
	}
	if getJob().SliceTableSHA != wrong.SliceTableSHA {
		t.Fatal("job binding changed on refusal")
	}
	unchanged()
	putJob(job)
	must(checkRecallRoot3293(t, x, x.job))
	t.Logf("actual owned recall table bytes=%d preserved all durable marks through damage/missing and legacy binding", len(table))
}
