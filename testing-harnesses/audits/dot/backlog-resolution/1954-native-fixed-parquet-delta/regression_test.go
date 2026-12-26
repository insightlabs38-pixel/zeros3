package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeParquetFixedDeltaBA1954(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/1926/data"
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	ok(e)
	type fixture struct {
		Name, SHA256 string
		Bytes, Width int
		Dir          string `json:"-"`
	}
	var rows []fixture
	ok(json.Unmarshal(raw, &rows))
	for i := range rows {
		rows[i].Dir = dir
	}
	lim := repStructuredParquetLimits()
	var main []byte
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(r.Dir, r.Name+".parquet"))
			ok(e)
			if len(b) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
				t.Fatal("actual source identity")
			}
			if len(b) > len(main) {
				main = bytes.Clone(b)
			}
			src := bytes.NewReader(b)
			f, e := repPQOpen(src, int64(len(b)), lim)
			ok(e)
			a := repPQNewAnalyzer(src, f, lim)
			for ri := range f.RowGroups {
				for ci := range f.RowGroups[ri].Chunks {
					ch := &f.RowGroups[ri].Chunks[ci]
					spec := a.spec(ch.Col)
					if spec.Phys != repPQTFixedLen || spec.TypeLen != r.Width {
						t.Fatal("actual fixed width")
					}
					ok(f.Pages(src, ch, func(pg *repPQPage, _ []byte) error {
						lev, val, _, e := a.readPage(ch, pg, spec)
						if e != nil {
							return e
						}
						pc, lay, e := repPQdecodePage(pg, spec, nil, lev, val, lim)
						if e != nil {
							return e
						}
						if pc.vals.fixed != r.Width || len(pc.vals.buf) != pc.present*r.Width {
							return fmt.Errorf("native canonical width")
						}
						re, good := repPQencodeDeltaFixedBA(&pc.vals, lay.Delta)
						if !good || !bytes.Equal(re, val) {
							return fmt.Errorf("physical exact replay")
						}
						if pc.present > 0 {
							bad := spec
							bad.TypeLen++
							if _, _, e = repPQdecodeDeltaFixedBA(val, pc.present, bad, lim); e == nil {
								return fmt.Errorf("wrong fixed width accepted")
							}
						}
						return nil
					}))
				}
			}

			comps := map[repPQID][]byte{}
			recipe, _, stats, e := repPQEncode(bytes.NewReader(b), int64(len(b)), repPQOptions{Limits: lim}, func(_ string, id repPQID, data []byte) error {
				if sha256.Sum256(data) != id {
					return fmt.Errorf("component identity")
				}
				comps[id] = bytes.Clone(data)
				return nil
			})
			ok(e)
			rec, e := repPQParseRecipe(recipe, lim)
			ok(e)
			actual := 0
			for _, seg := range rec.Segs {
				if seg.Kind == repPQSegData && seg.Page.Enc == repPQEncDeltaBA {
					actual++
					if !seg.DeltaFixed || len(seg.Lay.Delta) == 0 {
						t.Fatal("exact two-stream recipe")
					}
				}
			}
			if actual == 0 || !repPQrecipeFixed(recipe[0]) {
				t.Fatal("encoding7 not represented", stats.OpaqueWhy)
			}
			if base := recipe[0] &^ (repPQrecipeFrag | repPQrecipeNest); base == 1 || base == 2 || base == 3 {
				t.Fatal("prior version gate did not distinguish new recipe")
			}
			get := func(id repPQID) ([]byte, error) {
				p, yes := comps[id]
				if !yes {
					return nil, fmt.Errorf("missing component")
				}
				return p, nil
			}
			var out bytes.Buffer
			ok(repPQDecode(&out, recipe, get, lim))
			if !bytes.Equal(out.Bytes(), b) {
				t.Fatal("whole file replay")
			}
			for _, off := range []int{0, 7, len(b) / 3, len(b) / 2, len(b) - 1} {
				n := min(4096, len(b)-off)
				out.Reset()
				_, e = repPQDecodeRange(&out, recipe, get, int64(off), int64(n), lim)
				ok(e)
				if !bytes.Equal(out.Bytes(), b[off:off+n]) {
					t.Fatal("range identity", off)
				}
			}
			without := bytes.Clone(recipe)
			without[0] -= 3
			if _, e = repPQParseRecipe(without, lim); e == nil {
				t.Fatal("logical delta recipe accepted without flag")
			}
			if out2, _ := rec.Marshal(); !bytes.Equal(out2, recipe) {
				t.Fatal("exact recipe reserialization")
			}
			var compBytes, packed int64
			for _, v := range comps {
				compBytes += int64(len(v))
				packed += packPriceLen(v) + packRecordBytes
			}
			t.Logf("actual=%d logicalPages=%d opaqueChunks=%d original=%d recipe=%d componentBytes=%d estimatedComponentPacked=%d estimatedRecipePacked=%d", actual, stats.LogicalPages, stats.OpaqueChunks, len(b), len(recipe), compBytes, packed, packPriceLen(recipe)+packRecordBytes)
		})
	}
	// Existing all-plain/codec recipe remains compatible and does not raise the new flag.
	old, e := os.ReadFile("/tmp/zs-resume/studies/1889/data/lz4-small.parquet")
	ok(e)
	oldlim := lim
	oldlim.Hard = true
	oldMap := map[repPQID][]byte{}
	oldRecipe, _, _, e := repPQEncode(bytes.NewReader(old), int64(len(old)), repPQOptions{Limits: oldlim}, func(_ string, id repPQID, b []byte) error { oldMap[id] = bytes.Clone(b); return nil })
	ok(e)
	if repPQrecipeFixed(oldRecipe[0]) {
		t.Fatal("legacy recipe gained feature")
	}
	var oldOut bytes.Buffer
	ok(repPQDecode(&oldOut, oldRecipe, func(id repPQID) ([]byte, error) { return oldMap[id], nil }, oldlim))
	if !bytes.Equal(old, oldOut.Bytes()) {
		t.Fatal("legacy replay")
	}
	extra := bytes.Clone(oldRecipe)
	extra[0] += 3
	if _, e = repPQParseRecipe(extra, oldlim); e == nil {
		t.Fatal("unused new feature flag accepted")
	}
	for _, mode := range []string{"optional", "authority"} {
		t.Run(mode, func(t *testing.T) {
			rootdir := t.TempDir()
			s, e := OpenStore(rootdir)
			ok(e)
			ok(s.CreateBucket("data"))
			o, e := s.PutObject("data", "parquet", main, "application/octet-stream", nil)
			ok(e)
			man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
			ok(e)
			sum, e := decodeHexSHA256(man.ObjectSHA256)
			ok(e)
			if s.hasFeature(parquetDeltaFixedFeature) {
				t.Fatal("unexpected initial fence")
			}
			if mode == "optional" {
				ok(s.repBuildFor(man, nil))
				r, e := s.loadRepRoot(man.ManifestUUID)
				ok(e)
				if r == nil {
					t.Fatal("missing native optional root")
				}
				need, e := s.repRootReplay(r)
				ok(e)
				if !need.pqDeltaFixed {
					t.Fatal("optional root lacks feature")
				}
			} else {
				r, _, e := s.repConstructAt(man, nil, nil, 0, true)
				ok(e)
				record := &authRecord{SHA: sum, Size: man.TotalLength, Gen: 1, Form: authFormRep, Root: r}
				_, _, e = s.authProveContext(t.Context(), record, nil, 0)
				ok(e)
				features, e := s.authRecordFeatures(record)
				ok(e)
				if !slices.Contains(features, parquetDeltaFixedFeature) {
					t.Fatal("required authentication feature")
				}
				ok(s.authPublish(record))
				got, e := s.authOpenReader(man, byteRange{0, int64(len(main)) - 1})
				ok(e)
				var b []byte
				for {
					p, e := got.next()
					if e == io.EOF {
						break
					}
					ok(e)
					b = append(b, p...)
				}
				got.close()
				if !bytes.Equal(b, main) {
					t.Fatal("authority native bytes")
				}
			}
			if !s.hasFeature(parquetDeltaFixedFeature) || stockUnknownFeature1954(s.formatSnapshot()) != parquetDeltaFixedFeature || s.formatSnapshot().unknownFeature() != "" {
				t.Fatal("durable old reader fence")
			}
			caps := s.AuthorityCaps()
			if !slices.Contains(caps.Features, parquetDeltaFixedFeature) {
				t.Fatal("feature absent from native capabilities")
			}
			oldCaps := caps
			oldCaps.Features = slices.DeleteFunc(slices.Clone(caps.Features), func(x string) bool { return x == parquetDeltaFixedFeature })
			required := caps
			required.Features = []string{parquetDeltaFixedFeature}
			if AuthTransferMode(required, oldCaps) != "materialize" || AuthTransferMode(required, caps) != "native" {
				t.Fatal("compatibility negotiation")
			}
			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			ok(s.Close())
			s, e = OpenStore(rootdir)
			ok(e)
			defer s.Close()
			if !s.hasFeature(parquetDeltaFixedFeature) {
				t.Fatal("reopen floor")
			}
			v, e = s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("native %s exact full/deep and feature footprint verified", mode)
		})
	}
}
