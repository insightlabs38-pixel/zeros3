package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestLanceConcatCompatibility1987(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := os.Getenv("ZS_DOT_LANCE_COMPAT_STORE")
	mode := os.Getenv("ZS_DOT_LANCE_COMPAT_MODE")
	if root == "" || mode == "" {
		t.Fatal("explicit compatibility fixture root")
	}
	s, e := OpenStore(root)
	ok(e)
	defer s.Close()
	files := []string{"/tmp/zs-resume/studies/1980/data/actual-major-old-2.2-16384-rev0.lance", "/tmp/zs-resume/studies/1980/data/actual-near-old-2.0-16384-rev0.lance"}
	if mode == "new" {
		ok(s.CreateBucket("data"))
	}
	read := func(r objectReader) ([]byte, error) {
		if r == nil {
			return nil, fmt.Errorf("missing native representation reader")
		}
		defer r.close()
		var b []byte
		for {
			p, e := r.next()
			if e == io.EOF {
				return b, nil
			}
			if e != nil {
				return nil, e
			}
			b = append(b, p...)
		}
	}
	for i, p := range files {
		b, e := os.ReadFile(p)
		ok(e)
		key := fmt.Sprint(i)
		if mode == "new" {
			o, e := s.PutObject("data", key, b, "application/octet-stream", nil)
			ok(e)
			m, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
			ok(e)
			if i == 0 {
				ok(s.repBuildFor(m, nil))
			} else {
				r, _, e := s.repConstructAt(m, nil, nil, 0, true)
				ok(e)
				sha, e := decodeHexSHA256(m.ObjectSHA256)
				ok(e)
				rec := &authRecord{SHA: sha, Size: m.TotalLength, Gen: 1, Form: authFormRep, Root: r}
				ok(s.authPublish(rec))
			}
		}
		_, m, e := s.HeadObject("data", key)
		ok(e)
		for _, off := range []int64{0, int64(len(b)) / 2, int64(len(b)) - 11} {
			end := min(int64(len(b))-1, off+4095)
			var r objectReader
			if i == 0 {
				r, e = s.repOpenReader(m, byteRange{off, end})
			} else {
				r, e = s.authOpenReader(m, byteRange{off, end})
			}
			ok(e)
			v, e := read(r)
			ok(e)
			if !bytes.Equal(v, b[off:end+1]) {
				t.Fatal("native range", mode, i)
			}
		}
		var r objectReader
		if i == 0 {
			r, e = s.repOpenReader(m, byteRange{0, int64(len(b)) - 1})
		} else {
			r, e = s.authOpenReader(m, byteRange{0, int64(len(b)) - 1})
		}
		ok(e)
		v, e := read(r)
		ok(e)
		if !bytes.Equal(v, b) {
			t.Fatal("native whole", mode, i)
		}
		t.Logf("%s existing concat native read key=%d bytes=%d", mode, i, len(b))
	}
	f := s.formatSnapshot()
	if f.unknownFeature() != "" {
		t.Fatal("old feature compatibility", f.unknownFeature())
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
func TestLanceBest1987(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("data"))
	files, e := filepath.Glob("/tmp/zs-resume/studies/1980/data/*.lance")
	ok(e)
	files = append(files, "/tmp/zs-resume/studies/1986/data/actual-near-v2.1.lance")
	for _, p := range files {
		b, e := os.ReadFile(p)
		ok(e)
		_, e = s.PutObject("data", filepath.Base(p), b, "application/octet-stream", nil)
		ok(e)
	}
	r, e := s.AuthorityMigrateContext(t.Context(), AuthPolicy{AllowRep: true, AllowDelta: true, Strategy: "best", MinSaving: .01, Apply: true})
	ok(e)
	reps, deltas := 0, 0
	for _, p := range r.Plans {
		if p.Form == "rep" {
			reps++
		}
		if p.Form == "delta" {
			deltas++
		}
	}
	for _, p := range files {
		b, e := os.ReadFile(p)
		ok(e)
		_, m, e := s.HeadObject("data", filepath.Base(p))
		ok(e)
		actual, e := s.manifestBytes(m)
		ok(e)
		if !bytes.Equal(actual, b) {
			t.Fatal("best policy body")
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("mode=%s actual best group admitted=%d reps=%d deltas=%d kept=%d added=%d cdc=%d", os.Getenv("ZS_DOT_LANCE_COMPAT_MODE"), r.Admitted, reps, deltas, r.KeptCDC, r.AddedBytes, r.CDCBytes)
}
