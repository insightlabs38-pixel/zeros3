package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"slices"
	"testing"
)

// Reference coverage accounting only. No damage, replay override, or publication change.
func TestBacklogMetadataPostGeneration1634(t *testing.T) {
	t.Setenv("ZEROS3_PUBLICATION", "txn")
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "v1")
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	ok(s.CreateBucket("base"))
	_, e = s.PutObject("base", "initial", []byte("initial"), "", nil)
	ok(e)
	ok(s.Close())
	ok(protectInit(root, protInitOptions{M: 2}))
	s, e = OpenStore(root)
	ok(e)
	defer s.Close()
	mark := func() (*liveSet, error) {
		r, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		return r.liveSet(), nil
	}
	rep, e := s.protectSync(context.Background(), 0, mark, nil)
	ok(e)
	if rep.Meta == nil || !rep.Meta.Published || s.protMeta == nil {
		t.Fatal("native metadata cut", rep)
	}
	cut, cutSeq := s.protMeta.gen.JournalEnd, s.protMeta.gen.JournalSeq
	ok(s.CreateBucket("post"))
	ok(s.KeepVersions("post"))
	prefix := ""
	days := 30
	l, e := newLifecycle(lifecycleConfig{Rules: []lifecycleSpec{{ID: "history", Status: "Enabled", Prefix: &prefix, Expiration: &lifecycleExpiration{Days: &days}}}})
	ok(e)
	ok(s.SetLifecycle("post", l))
	body, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	for i := 0; i < 80; i++ {
		_, e = s.PutObject("post", fmt.Sprintf("obj/%02d", i%20), body[i*4096:(i+1)*4096], "", nil)
		ok(e)
	}
	ok(s.DeleteObject("post", "obj/03"))
	id, e := s.CreateMultipartUpload("post", "upload", "", nil)
	ok(e)
	ok(s.AbortMultipartUpload("post", "upload", id))
	end, last := s.journalEnd()
	if end <= cut || last <= cutSeq {
		t.Fatal("no suffix")
	}
	b := make([]byte, end)
	n, e := s.journal.log.ReadAt(b, 0)
	ok(e)
	if int64(n) != end {
		t.Fatal("short log")
	}
	all := map[uint64]byte{}
	sc, ae, e := scanJournalFrames(bytes.NewReader(b), cut, end, cutSeq, false, func(r journalRecord) error { all[r.seq] = r.recType; return nil })
	ok(e)
	ok(ae)
	if sc.Damage != nil || sc.ValidEnd != end || len(all) == 0 {
		t.Fatal("native suffix scan", sc.Damage)
	}
	coverage := func(label string) (int, int64) {
		units, e := txnUnitsOf(root, s.formatSnapshot(), true, nil)
		ok(e)
		covered := map[uint64]bool{}
		var total int64
		for _, u := range units {
			if u.end() <= cut {
				continue
			}
			if u.off < cut || u.end() > end {
				t.Fatal("unit boundary", u.off, u.end(), cut, end)
			}
			if !bytes.Equal(b[u.off:u.end()], u.frames) {
				t.Fatal("unit vs native exact journal divergence")
			}
			c, ae, e := scanJournalFrames(bytes.NewReader(u.frames), 0, int64(len(u.frames)), u.first-1, false, func(r journalRecord) error {
				if all[r.seq] != r.recType {
					return fmt.Errorf("frame identity")
				}
				covered[r.seq] = true
				return nil
			})
			ok(e)
			ok(ae)
			if c.Damage != nil || int64(len(u.frames)) != c.ValidEnd {
				t.Fatal("unit frames invalid", c.Damage)
			}
			total += int64(len(u.frames))
		}
		totals, kept := map[byte]int{}, map[byte]int{}
		for id, k := range all {
			totals[k]++
			if covered[id] {
				kept[k]++
			}
		}
		var kinds []byte
		for k := range totals {
			kinds = append(kinds, k)
		}
		slices.Sort(kinds)
		t.Logf("units1634 %s cut_seq=%d suffix_seq=%d frames=%d covered=%d suffix_bytes=%d unit_frame_bytes=%d", label, cutSeq, last, len(all), len(covered), end-cut, total)
		for _, k := range kinds {
			t.Logf("units1634 %s type=%d total=%d covered=%d", label, k, totals[k], kept[k])
		}
		return len(covered), total
	}
	n0, b0 := coverage("active")
	s.sealSegments()
	n1, b1 := coverage("sealed")
	if n0 == 0 || n0 >= len(all) || n1 > n0 || b1 > b0 {
		t.Fatal("unexpected coverage", n0, n1, len(all), b0, b1)
	}
	// The next protection pass closes the generation gap without changing namespace.
	rep, e = s.protectSync(context.Background(), 0, mark, nil)
	ok(e)
	if rep.Meta == nil || s.protMeta == nil || s.protMeta.gen.JournalSeq < last {
		t.Fatal("new generation not covering suffix", rep)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("units1634 next_generation=%d covers_seq=%d", rep.Meta.Seq, s.protMeta.gen.JournalSeq)
}
