package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

func TestLanceNumericHoldout1989(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/1989/data"
	b, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	ok(e)
	var rows []struct {
		Name, Group, SHA256 string
		Bytes               int
	}
	ok(json.Unmarshal(b, &rows))
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("data"))
	type obj struct {
		group    string
		raw, rep map[[32]byte]int64
		record   int64
	}
	var all []obj
	memo := map[[32]byte]int64{}
	cost := func(m map[[32]byte]int64) int64 {
		var n int64
		for sha, l := range m {
			v, yes := memo[sha]
			if !yes {
				b, e := s.casRead(sha)
				ok(e)
				if int64(len(b)) != l || sha256.Sum256(b) != sha {
					t.Fatal("component")
				}
				v = packPriceLen(b) + packRecordBytes
				memo[sha] = v
			}
			n += v
		}
		return n
	}
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(dir, r.Name+".lance"))
			ok(e)
			if len(b) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
				t.Fatal("actual model vector source")
			}
			o, e := s.PutObject("data", r.Name, b, "application/octet-stream", nil)
			ok(e)
			m, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
			ok(e)
			x := obj{group: r.Group, raw: map[[32]byte]int64{}, rep: map[[32]byte]int64{}}
			for _, c := range m.Chunks {
				sha, e := decodeHexSHA256(c.SHA256)
				ok(e)
				x.raw[sha] = c.Length
			}
			root, _, e := s.repConstructAt(m, nil, nil, 0, true)
			if e != nil {
				x.rep = maps.Clone(x.raw)
				t.Logf("native raw fallback %s %v", r.Name, e)
			} else {
				sha, e := decodeHexSHA256(m.ObjectSHA256)
				ok(e)
				rec := &authRecord{SHA: sha, Size: m.TotalLength, Gen: 1, Form: authFormRep, Root: root}
				_, _, e = s.authProveContext(t.Context(), rec, nil, 5)
				ok(e)
				cl, e := s.repClosureOf(root)
				ok(e)
				for _, c := range cl.chunks {
					sha, e := decodeHexSHA256(c.SHA256)
					ok(e)
					x.rep[sha] = c.Length
				}
				wire, e := rec.marshal()
				ok(e)
				x.record = int64(len(wire))
			}
			all = append(all, x)
			t.Logf("source=%s rawModel=%d repModel=%d record=%d", r.Name, cost(x.raw), cost(x.rep), x.record)
		})
	}
	for _, g := range []string{"t5", "llama"} {
		a, b := map[[32]byte]int64{}, map[[32]byte]int64{}
		var rec int64
		for _, x := range all {
			if x.group == g {
				maps.Copy(a, x.raw)
				maps.Copy(b, x.rep)
				rec += x.record
			}
		}
		t.Logf("group=%s stock=%d candidate=%d", g, cost(a), cost(b)+rec)
	}
	r, e := s.AuthorityMigrateContext(t.Context(), AuthPolicy{AllowRep: true, MinSaving: .01, Apply: true})
	ok(e)
	t.Logf("existing native policy admitted=%d kept=%d cdc=%d added=%d", r.Admitted, r.KeptCDC, r.CDCBytes, r.AddedBytes)
	for _, x := range rows {
		b, e := os.ReadFile(filepath.Join(dir, x.Name+".lance"))
		ok(e)
		_, m, e := s.HeadObject("data", x.Name)
		ok(e)
		v, e := s.manifestBytes(m)
		ok(e)
		if !bytes.Equal(b, v) {
			t.Fatal("actual post-admission original")
		}
	}
	d, e := s.Verify(true)
	ok(e)
	if !d.OK() {
		t.Fatal(d.Issues)
	}
}
