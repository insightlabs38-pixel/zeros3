package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParquetDeltaClosurePrice1953(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Name, SHA256 string
		Bytes        int
		Dir          string `json:"-"`
	}
	var rows []row
	for _, dir := range []string{"/tmp/zs-resume/studies/1925/data", "/tmp/zs-resume/studies/1924/data"} {
		file := "manifest.json"
		if strings.HasSuffix(dir, "1924/data") {
			file = "ordinal-receipts.json"
		}
		raw, e := os.ReadFile(filepath.Join(dir, file))
		ok(e)
		var r []row
		ok(json.Unmarshal(raw, &r))
		for i := range r {
			r[i].Dir = dir
		}
		rows = append(rows, r...)
	}
	if len(rows) != 15 {
		t.Fatal("actual fixture roster")
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("data"))
	type obj struct {
		group                 string
		raw, rep              map[[32]byte]int64
		rawBytes, recordBytes int64
		logical               bool
	}
	var objs []obj
	prices := map[[32]byte]int64{}
	price := func(mapset map[[32]byte]int64) (logical, packed int64) {
		for sum, n := range mapset {
			logical += n
			if v, yes := prices[sum]; yes {
				packed += v
				continue
			}
			b, e := s.casRead(sum)
			ok(e)
			if int64(len(b)) != n || sha256.Sum256(b) != sum {
				t.Fatal("exact native component")
			}
			v := packPriceLen(b) + packRecordBytes
			prices[sum] = v
			packed += v
		}
		return
	}
	for i, r := range rows {
		b, e := os.ReadFile(filepath.Join(r.Dir, r.Name+".parquet"))
		ok(e)
		if len(b) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
			t.Fatal("source")
		}
		o, e := s.PutObject("data", r.Name, b, "application/octet-stream", nil)
		ok(e)
		man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
		ok(e)
		sum, e := decodeHexSHA256(man.ObjectSHA256)
		ok(e)
		x := obj{raw: map[[32]byte]int64{}, rep: map[[32]byte]int64{}, rawBytes: man.TotalLength, group: "arrow"}
		if i >= 7 {
			x.group = "go-v1"
			if len(r.Name) > 4 && r.Name[4] == '2' {
				x.group = "go-v2"
			}
		}
		for _, c := range man.Chunks {
			sha, e := decodeHexSHA256(c.SHA256)
			ok(e)
			x.raw[sha] = c.Length
		}
		rroot, _, e := s.repConstructAt(man, nil, nil, 0, true)
		if e != nil {
			if !errors.Is(e, errRepUnsupported) && !errors.Is(e, repPQErrUnsupported) {
				t.Fatal("native construction", r.Name, e)
			}
			if os.Getenv("ZS_DOT_PQ1953_EXPECT") == "new" {
				t.Fatal("candidate unexpectedly refused", r.Name, e)
			}
			x.rep = maps.Clone(x.raw)
			t.Logf("source=%s nativeFallback=%v", r.Name, e)
		} else {
			cl, e := s.repClosureOf(rroot)
			ok(e)
			for _, c := range cl.chunks {
				sha, e := decodeHexSHA256(c.SHA256)
				ok(e)
				x.rep[sha] = c.Length
			}
			record := &authRecord{SHA: sum, Size: man.TotalLength, Gen: 1, Form: authFormRep, Root: rroot}
			wire, e := record.marshal()
			ok(e)
			x.recordBytes = int64(len(wire))
			features, e := s.authRecordFeatures(record)
			ok(e)
			x.logical = slices.Contains(features, "pqintdelta")
			_, _, e = s.authProveContext(t.Context(), record, nil, 0)
			ok(e)
		}
		if os.Getenv("ZS_DOT_PQ1953_EXPECT") == "new" && !x.logical {
			t.Fatal("candidate missing new logical feature", r.Name)
		}
		a, bp := price(x.raw)
		c, d := price(x.rep)
		t.Logf("source=%s group=%s rawLogical=%d rawPackModel=%d repLogical=%d repPackModel=%d exactRecordBytes=%d deltaFeature=%t", r.Name, x.group, a, bp, c, d, x.recordBytes, x.logical)
		got, e := s.manifestBytes(man)
		ok(e)
		if !bytes.Equal(got, b) {
			t.Fatal("exact native original")
		}
		objs = append(objs, x)
	}
	for _, g := range []string{"arrow", "go-v1", "go-v2", "go-all", "all"} {
		ra, re := map[[32]byte]int64{}, map[[32]byte]int64{}
		var record, sumRaw, sumRep int64
		count, delta := 0, 0
		for _, x := range objs {
			if g != "all" && g != x.group && !(g == "go-all" && x.group != "arrow") {
				continue
			}
			count++
			if x.logical {
				delta++
			}
			record += x.recordBytes
			maps.Copy(ra, x.raw)
			maps.Copy(re, x.rep)
			_, a := price(x.raw)
			_, b := price(x.rep)
			sumRaw += a
			sumRep += b
		}
		rl, rp := price(ra)
		el, ep := price(re)
		t.Logf("group=%s files=%d deltaFeatureFiles=%d rawDistinct=%d rawLogical=%d rawUnionPackModel=%d rawIndividualPackSum=%d repDistinct=%d repLogical=%d repUnionPackModel=%d repIndividualPackSum=%d exactAuthRecordBytes=%d", g, count, delta, len(ra), rl, rp, sumRaw, len(re), el, ep, sumRep, record)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

func TestParquetDeltaOldReaderFence1953(t *testing.T) {
	dir := os.Getenv("ZS_DOT_PQ1953_FENCE_DIR")
	mode := os.Getenv("ZS_DOT_PQ1953_FENCE_MODE")
	if dir == "" {
		t.Skip("separate binary fixture")
	}
	if mode == "old-check" {
		s, e := OpenStore(dir)
		if e == nil {
			s.Close()
			t.Fatal("old reader opened new feature store")
		}
		if !strings.Contains(e.Error(), "pqintdelta") {
			t.Fatal("old reader refused for unrelated reason", e)
		}
		t.Logf("original reader refused recorded feature: %v", e)
		return
	}
	if mode != "new-create" {
		t.Fatal("unknown fence test mode")
	}
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("actual"); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/1925/data/source-words-i64-v2.parquet")
	if e != nil {
		t.Fatal(e)
	}
	o, e := s.PutObject("actual", "sample", b, "application/octet-stream", nil)
	if e != nil {
		t.Fatal(e)
	}
	man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.repBuildFor(man, nil); e != nil {
		t.Fatal(e)
	}
	if !s.hasFeature("pqintdelta") {
		t.Fatal("new native optional root omitted feature")
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("new store deep", e, v.Issues)
	}
	t.Log("new actual optional typed recipe store exact and recorded feature")
}
