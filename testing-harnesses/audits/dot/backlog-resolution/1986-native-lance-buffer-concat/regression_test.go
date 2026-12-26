package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeLanceGeometry1986(t *testing.T) {
	type row struct {
		Name, Group, Version, SHA256 string
		Bytes, Rows                  int
	}
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type fixture struct {
		row
		Dir string
	}
	var rows []fixture
	for _, dir := range []string{"/tmp/zs-resume/studies/1980/data", "/tmp/zs-resume/studies/1986/data"} {
		b, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
		ok(e)
		var r []row
		ok(json.Unmarshal(b, &r))
		for _, v := range r {
			rows = append(rows, fixture{v, dir})
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("data"))
	type price struct {
		raw, rep map[[32]byte]int64
		group    string
		record   int64
	}
	var prices []price
	memo := map[[32]byte]int64{}
	getprice := func(m map[[32]byte]int64) int64 {
		n := int64(0)
		for sum, l := range m {
			v, yes := memo[sum]
			if !yes {
				b, e := s.casRead(sum)
				ok(e)
				if int64(len(b)) != l || sha256.Sum256(b) != sum {
					t.Fatal("actual component")
				}
				v = packPriceLen(b) + packRecordBytes
				memo[sum] = v
			}
			n += v
		}
		return n
	}
	read := func(r objectReader) ([]byte, error) {
		defer r.close()
		var buf []byte
		for {
			v, e := r.next()
			if e == io.EOF {
				return buf, nil
			}
			if e != nil {
				return nil, e
			}
			buf = append(buf, v...)
		}
	}
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(r.Dir, r.Name+".lance"))
			ok(e)
			if len(b) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
				t.Fatal("source identity")
			}
			typ, yes := repCandidate(bytes.NewReader(b), int64(len(b)))
			if r.Version == "2.3" {
				if yes && typ == repAnalyzeLance {
					t.Fatal("unstable format automatically admitted")
				}
				return
			}
			if !yes || typ != repAnalyzeLance {
				t.Fatal("actual stable Lance detection", typ, yes)
			}
			edges, e := lancePieceEdges(bytes.NewReader(b), int64(len(b)))
			ok(e)
			if edges[0] != 0 || edges[len(edges)-1] != int64(len(b)) {
				t.Fatal("whole geometry")
			}
			o, e := s.PutObject("data", r.Name, b, "application/octet-stream", nil)
			ok(e)
			m, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
			ok(e)
			root, _, e := s.repConstructAt(m, nil, nil, 0, true)
			ok(e)
			src := s.newRepSource(root.Descs, nil)
			env := &repEnv{Src: src, Limits: repProdLimits}
			rep, e := env.loadRep(root.Rep)
			ok(e)
			src.close()
			if rep.Kind != repKindConcat || len(rep.Recipe) != 0 || len(rep.Indexes) != 0 {
				t.Fatal("durable existing concat format")
			}
			sum, e := decodeHexSHA256(m.ObjectSHA256)
			ok(e)
			record := &authRecord{SHA: sum, Size: m.TotalLength, Gen: 1, Form: authFormRep, Root: root}
			_, _, e = s.authProveContext(t.Context(), record, nil, 5)
			ok(e)
			for _, off := range []int64{0, int64(len(b)) / 2, int64(len(b)) - 13} {
				end := min(int64(len(b))-1, off+4095)
				rd, e := s.repOpenRootReader(root, byteRange{off, end})
				ok(e)
				v, e := read(rd)
				ok(e)
				if !bytes.Equal(v, b[off:end+1]) {
					t.Fatal("native selected range")
				}
			}
			cl, e := s.repClosureOf(root)
			ok(e)
			x := price{raw: map[[32]byte]int64{}, rep: map[[32]byte]int64{}, group: r.Group}
			for _, c := range m.Chunks {
				sha, e := decodeHexSHA256(c.SHA256)
				ok(e)
				x.raw[sha] = c.Length
			}
			for _, c := range cl.chunks {
				sha, e := decodeHexSHA256(c.SHA256)
				ok(e)
				x.rep[sha] = c.Length
			}
			wire, e := record.marshal()
			ok(e)
			x.record = int64(len(wire))
			prices = append(prices, x)
			t.Logf("native exact %s edge=%d members=%d rawModel=%d repModel=%d record=%d", r.Name, len(edges), len(rep.Members), getprice(x.raw), getprice(x.rep), x.record)
		})
	}
	for _, g := range []string{"actual-major", "actual-near"} {
		raw, rep := map[[32]byte]int64{}, map[[32]byte]int64{}
		var record int64
		for _, x := range prices {
			if x.group == g {
				maps.Copy(raw, x.raw)
				maps.Copy(rep, x.rep)
				record += x.record
			}
		}
		a, b := getprice(raw), getprice(rep)+record
		t.Logf("actual group=%s rawPackedModel=%d repPackedPlusRecords=%d", g, a, b)
		if b >= a {
			t.Fatal("actual structural union failed", g, a, b)
		}
	}
	// True production existing group selection with all actual data, rather than forcing publication.
	report, e := s.AuthorityMigrateContext(t.Context(), AuthPolicy{AllowRep: true, MinSaving: .01, Apply: true})
	ok(e)
	if report.Admitted == 0 {
		t.Fatal("selective group did not admit")
	}
	t.Logf("native applied=%d retainedCDC=%d added=%d source=%d", report.Admitted, report.KeptCDC, report.AddedBytes, report.CDCBytes)
	for _, r := range rows {
		if r.Version == "2.3" {
			continue
		}
		b, e := os.ReadFile(filepath.Join(r.Dir, r.Name+".lance"))
		ok(e)
		_, m, e := s.HeadObject("data", r.Name)
		ok(e)
		v, e := s.manifestBytes(m)
		ok(e)
		if !bytes.Equal(v, b) {
			t.Fatal("native post-admission replay", r.Name)
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
