package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeParquetDeltaInt1942(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/1925/data"
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	ok(e)
	type fixture struct {
		Name, SHA256 string
		Bytes        int
		Dir          string `json:"-"`
	}
	var rows []fixture
	ok(json.Unmarshal(raw, &rows))
	for i := range rows {
		rows[i].Dir = dir
	}
	secondDir := "/tmp/zs-resume/studies/1924/data"
	secondRaw, e := os.ReadFile(filepath.Join(secondDir, "ordinal-receipts.json"))
	ok(e)
	var second []fixture
	ok(json.Unmarshal(secondRaw, &second))
	if len(second) != 8 {
		t.Fatal("second producer cases")
	}
	for i := range second {
		second[i].Dir = secondDir
	}
	rows = append(rows, second...)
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
				if seg.Kind == repPQSegData && seg.Page.Enc == repPQEncDeltaBin {
					actual++
					if !seg.DeltaInt || len(seg.Lay.Delta) == 0 {
						t.Fatal("exact integer block-layout recipe")
					}
				}
			}
			if actual == 0 || recipe[0]&repPQrecipeDeltaInt == 0 {
				t.Fatal("encoding5 not represented", stats.OpaqueWhy)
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
			without[0] &= ^byte(repPQrecipeDeltaInt)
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
	// Exact nonzero padding and arbitrary unused widths from independently
	// qualified signed integer layout reference1925.
	pad := binary.AppendUvarint(nil, 128)
	pad = binary.AppendUvarint(pad, 4)
	pad = binary.AppendUvarint(pad, 2)
	pad = binary.AppendVarint(pad, 5)
	pad = binary.AppendVarint(pad, -1)
	pad = append(pad, 3, 255, 200, 17)
	pad = append(pad, 0xab, 0x17, 0x33, 0x20, 0xaa, 0x8f, 0x67, 0x55, 0xee, 0xf0, 0xc7, 0x99)
	pr, pl, e := repPQdecodeDeltaInt(pad, 2, 4, lim)
	ok(e)
	if !bytes.Equal(pr.buf, []byte{5, 0, 0, 0, 7, 0, 0, 0}) {
		t.Fatal("signed value")
	}
	replay, yes := repPQencodeDeltaInt(&pr, pl)
	if !yes || !bytes.Equal(replay, pad) {
		t.Fatal("padding exact")
	}
	if _, _, e = repPQdecodeDeltaInt(pad, 3, 4, lim); e == nil {
		t.Fatal("declared present mismatch")
	}

	// Existing all-plain/codec recipe remains compatible and does not raise the new flag.
	old, e := os.ReadFile("/tmp/zs-resume/studies/1889/data/lz4-small.parquet")
	ok(e)
	oldlim := lim
	oldlim.Hard = true
	oldMap := map[repPQID][]byte{}
	oldRecipe, _, _, e := repPQEncode(bytes.NewReader(old), int64(len(old)), repPQOptions{Limits: oldlim}, func(_ string, id repPQID, b []byte) error { oldMap[id] = bytes.Clone(b); return nil })
	ok(e)
	if oldRecipe[0]&repPQrecipeDeltaInt != 0 {
		t.Fatal("legacy recipe gained feature")
	}
	var oldOut bytes.Buffer
	ok(repPQDecode(&oldOut, oldRecipe, func(id repPQID) ([]byte, error) { return oldMap[id], nil }, oldlim))
	if !bytes.Equal(old, oldOut.Bytes()) {
		t.Fatal("legacy replay")
	}
	extra := bytes.Clone(oldRecipe)
	extra[0] |= repPQrecipeDeltaInt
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
			if s.hasFeature(parquetDeltaIntFeature) {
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
				if !need.pqDeltaInt {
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
				if !slices.Contains(features, parquetDeltaIntFeature) {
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
			if !s.hasFeature(parquetDeltaIntFeature) || stockUnknownFeature1942(s.formatSnapshot()) != parquetDeltaIntFeature || s.formatSnapshot().unknownFeature() != "" {
				t.Fatal("durable old reader fence")
			}
			caps := s.AuthorityCaps()
			if !slices.Contains(caps.Features, parquetDeltaIntFeature) {
				t.Fatal("feature absent from native capabilities")
			}
			oldCaps := caps
			oldCaps.Features = slices.DeleteFunc(slices.Clone(caps.Features), func(x string) bool { return x == parquetDeltaIntFeature })
			required := caps
			required.Features = []string{parquetDeltaIntFeature}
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
			if !s.hasFeature(parquetDeltaIntFeature) {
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
