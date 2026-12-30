package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type repRecipeSink4126 struct {
	h      hash.Hash
	n      int64
	units  [][]byte
	meta   int64
	unique map[[32]byte]int
}

func (s *repRecipeSink4126) Plain(p []byte) error { s.h.Write(p); s.n += int64(len(p)); return nil }
func (s *repRecipeSink4126) Unit(i int, p []byte) error {
	if i != len(s.units) {
		return fmt.Errorf("unit order")
	}
	s.units = append(s.units, bytes.Clone(p))
	s.meta += int64(len(binary.AppendUvarint(nil, uint64(len(p)))))
	if len(p) < gzUnitInline {
		s.meta += int64(len(p))
	} else {
		s.meta += 32
		s.unique[sha256.Sum256(p)] = len(p)
	}
	return nil
}
func TestBacklogNativeOriginalGzipIR4126(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var manifest struct {
		Results []struct {
			Name, WireSHA, DecodedSHA string
			WireBytes, DecodedBytes   int64
		}
	}
	m, e := os.ReadFile("/tmp/zs-resume/studies/4123/out/result.json")
	must(e)
	must(json.Unmarshal(m, &manifest))
	if len(manifest.Results) != 3 {
		t.Fatal("actual inventory")
	}
	for _, q := range manifest.Results {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4126_INPUT"), q.Name))
		must(e)
		if int64(len(b)) != q.WireBytes || fmt.Sprintf("%x", sha256.Sum256(b)) != q.WireSHA {
			t.Fatal("wire identity")
		}
		r, e := gzip.NewReader(bytes.NewReader(b))
		must(e)
		plain, e := io.ReadAll(r)
		must(e)
		must(r.Close())
		if int64(len(plain)) != q.DecodedBytes || fmt.Sprintf("%x", sha256.Sum256(plain)) != q.DecodedSHA {
			t.Fatal("independent plaintext")
		}
		head, e := repDFGzipHeader(bytes.NewReader(b))
		must(e)
		payload := b[len(head) : len(b)-8]
		modes := []bool{true}
		if q.Name == "chromFa.tar.gz" {
			modes = append(modes, false)
		}
		for _, exact := range modes {
			sink := &repRecipeSink4126{h: sha256.New(), unique: map[[32]byte]int{}}
			start := time.Now()
			st, rest, e := repIREncodeStream(bytes.NewReader(payload), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, RestartHeaders: true, Exact: exact, Workers: 2}, sink)
			must(e)
			encNS := time.Since(start).Nanoseconds()
			if len(rest) != 0 || st.StreamLen != int64(len(payload)) || st.PlainLen != int64(len(plain)) || sink.n != int64(len(plain)) || !bytes.Equal(sink.h.Sum(nil), sha256Sum4126(plain)) || len(sink.units) != st.Units {
				t.Fatal("native recipe identity", q.Name, exact)
			}
			var reconstructed bytes.Buffer
			start = time.Now()
			must(repIRReconstructStream(&reconstructed, st.Skeleton, func(i int) ([]byte, error) {
				if i < 0 || i >= len(sink.units) {
					return nil, fmt.Errorf("unit bounds")
				}
				return sink.units[i], nil
			}, bytes.NewReader(plain), repIRStreamDecodeOptions{Workers: 2}))
			decNS := time.Since(start).Nanoseconds()
			if !bytes.Equal(reconstructed.Bytes(), payload) {
				t.Fatal("exact deflate reconstruction")
			}
			wire := append(append(bytes.Clone(head), reconstructed.Bytes()...), b[len(b)-8:]...)
			if !bytes.Equal(wire, b) {
				t.Fatal("exact gzip wire")
			}
			var unique int
			for _, n := range sink.unique {
				unique += n
			}
			table := int64(len(st.Skeleton)+len(binary.AppendUvarint(nil, uint64(len(st.Skeleton))))+len(binary.AppendUvarint(nil, uint64(st.Units)))) + sink.meta
			t.Logf("actual %s exactMode=%t compressed=%d plain=%d blocks=%d units=%d exactUnits=%d headerPred=%d unitBytes=%d skeleton=%d seekIndex=%d table=%d uniqueExternalUnits=%d logicalDescription=%d encodeNS=%d replayNS=%d", q.Name, exact, len(payload), len(plain), st.Blocks, st.Units, st.ExactUnits, st.PredictedHdrs, st.UnitBytes, len(st.Skeleton), len(st.RangeIndexData), table, unique, table+int64(unique+len(st.RangeIndexData)+len(head)+8), encNS, decNS)
		}
	}
}
func sha256Sum4126(p []byte) []byte { v := sha256.Sum256(p); return v[:] }
