package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogSealedJournalParityPolicy2417(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "v1")
	t.Setenv("ZEROS3_JOURNAL_FOLD", "off")
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("journal-data"))
	key := func(i int) string {
		q := fmt.Sprintf("source/%06d/", i)
		for j := range 8 {
			at := (i*7919 + j*71237) % (len(raw) - 161)
			q += fmt.Sprintf("%x", sha256.Sum256(raw[at:at+161]))
		}
		return q
	}
	body := func(i int) string { at := (i * 239) % (len(raw) - 192); return string(raw[at : at+192]) }
	for group := range 64 {
		req := TransactionRequest{Version: 1}
		for j := range 64 {
			i := group*64 + j
			b := body(i)
			req.Do = append(req.Do, TransactionChange{Put: "s3://journal-data/" + key(i), Text: &b})
		}
		res, e := s.Transact(t.Context(), req)
		must(e)
		if res.Written != 64 {
			t.Fatal("native write", res)
		}
	}
	end, seq := s.journalEnd()
	seal, e := s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: 1})
	must(e)
	if seal.NewSegments == 0 || seal.SealedEnd != end {
		t.Fatal("native seal", seal)
	}
	desc := s.journal.log.st.Load().desc
	meta := desc.Segs[0]
	rel := filepath.ToSlash(filepath.Join("journal", journalHistoryDir, meta.name()))
	file := filepath.Join(root, rel)
	original, e := os.ReadFile(file)
	must(e)
	if sha256.Sum256(original) != meta.SHA || len(original) < protRowK*protMetaPiece {
		t.Fatal("actual descriptor")
	}
	must(s.Close())
	// Domain mode has an independent whole-pack promise: this flag must not silently apply.
	cfg := &protectConfig{FormatVersion: 2, Base: 2, K: 2, M: 1, Slice: protDefaultSlice, Column: protDefaultColumn, Domains: []protDomainConf{{Path: "/owned/domain", ID: "0123456789abcdef0123456789abcdef"}}, JournalRows: protSegmentParity}
	if cfg.validate() == nil {
		t.Fatal("domain parity flag accepted")
	}
	init := func(parity bool) {
		must(protectInit(root, protInitOptions{K: 4, M: 2, JournalParity: parity}))
		c, e := readProtectConfig(root)
		must(e)
		if (c.JournalRows == protSegmentParity) != parity {
			t.Fatal("exact config")
		}
	}
	sync := func(extra bool) {
		ss, e := OpenStore(root)
		must(e)
		defer ss.Close()
		if extra {
			_, e = ss.PutObject("journal-data", "extra", raw[:4096], "application/octet-stream", nil)
			must(e)
		}
		mark := func() (*liveSet, error) {
			rr, e := ss.reachabilityScan(false, nil)
			if e != nil {
				return nil, e
			}
			if !rr.OK() {
				return nil, fmt.Errorf("closure incomplete")
			}
			return rr.liveSet(), nil
		}
		r, e := ss.protectSync(context.Background(), 0, mark, nil)
		must(e)
		if r.Meta == nil || !r.Meta.Published || r.Uncovered != 0 {
			t.Fatal("native local capture", r)
		}
		p, e := ss.recoveryState()
		must(e)
		if p.Settings.Protection == nil {
			t.Fatal("recovery policy missing")
		}
		t.Logf("actual_generation=%d metadata_read=%d metadata_written=%d journal_parity=%v", r.Meta.Seq, r.Meta.ReadBytes, r.Meta.NewBytes, p.Settings.Protection.JournalParity)
	}
	check := func(parity bool) uint64 {
		p, e := openMendPlaces(root, nil)
		must(e)
		defer p.close()
		src, e := openMendSource(p)
		must(e)
		defer src.r.close()
		en := src.at(rel)
		if en == nil {
			t.Fatal("actual sealed metadata")
		}
		var live, copyBytes int64
		for _, r := range en.rows {
			if r.pack == protPackLive {
				live += r.n
			} else if r.pack != 0 {
				copyBytes += r.n
			}
		}
		found := false
		for _, x := range src.g.Parity {
			if x.Path == rel {
				found = true
				if x.M != 2 || x.K != protRowK || len(x.Groups) == 0 {
					t.Fatal("exact geometry")
				}
			}
		}
		if found != parity || parity != (live > 0) || !parity && copyBytes != int64(len(original)) {
			t.Fatal("actual source mode", parity, found, live, copyBytes)
		}
		t.Logf("actual_generation=%d parity=%v live_row_bytes=%d copied_bytes=%d physical=%d", src.g.Seq, parity, live, copyBytes, len(original))
		return src.g.Seq
	}
	mend := func() (*mendReport, error) {
		l, e := acquireStoreLock(root, true)
		must(e)
		defer l.release()
		return mendStore(root, nil, mendOptions{apply: true})
	}
	exact := func() {
		got, e := os.ReadFile(file)
		must(e)
		if !bytes.Equal(got, original) || sha256.Sum256(got) != meta.SHA {
			t.Fatal("exact sealed native body")
		}
		ss, e := OpenStore(root)
		must(e)
		defer ss.Close()
		_, p, e := ss.GetObject("journal-data", key(201))
		must(e)
		if string(p) != body(201) {
			t.Fatal("native restored history")
		}
		v, e := ss.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	init(true)
	sync(false)
	first := check(true)
	sync(true)
	if check(true) <= first {
		t.Fatal("actual new generation retained parity")
	}
	// Owned scratch impairment followed by ordinary native repair.
	b := bytes.Clone(original)
	b[12345] ^= 1
	must(os.WriteFile(file, b, 0600))
	r, e := mend()
	must(e)
	if len(r.Mended) == 0 {
		t.Fatal("native repaired slice", r)
	}
	exact()
	// Whole-file loss is not covered in explicit parity mode.
	must(os.Remove(file))
	r, e = mend()
	if e == nil && len(r.Unrepaired) == 0 {
		t.Fatal("whole missing unexpectedly recoverable", r)
	}
	if _, e = os.Stat(file); !os.IsNotExist(e) {
		t.Fatal("whole missing must not be invented", e)
	}
	must(os.WriteFile(file, original, 0600))
	exact()
	init(false)
	sync(true)
	check(false)
	must(os.Remove(file))
	r, e = mend()
	must(e)
	if len(r.Mended) == 0 && len(r.Restored) == 0 {
		t.Fatal("native whole-file copy recovery", r)
	}
	exact()
}
