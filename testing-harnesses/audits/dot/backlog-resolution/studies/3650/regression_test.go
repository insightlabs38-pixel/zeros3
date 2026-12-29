package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"testing"
	"time"
)

type pageGzipSink3650 struct {
	plain []byte
	units [][]byte
	limit int64
}

func (s *pageGzipSink3650) Plain(p []byte) error {
	if int64(len(p)) > s.limit-int64(len(s.plain)) {
		return errRepLimit
	}
	s.plain = append(s.plain, p...)
	return nil
}
func (s *pageGzipSink3650) Unit(i int, b []byte) error {
	if i != len(s.units) {
		return errRepCorrupt
	}
	s.units = append(s.units, bytes.Clone(b))
	return nil
}
func stdGzipPage3650(payload []byte, want int64) ([]byte, error) {
	if want < 0 || want > 16<<20 {
		return nil, errRepLimit
	}
	r := bytes.NewReader(payload)
	g, e := gzip.NewReader(r)
	if e != nil {
		return nil, e
	}
	g.Multistream(false)
	b, e := io.ReadAll(io.LimitReader(g, want+1))
	ce := g.Close()
	if e != nil {
		return nil, e
	}
	if ce != nil {
		return nil, ce
	}
	if int64(len(b)) != want || r.Len() != 0 {
		return nil, errRepMismatch
	}
	return b, nil
}
func repGzipPage3650(payload, plain []byte, exact bool) ([]byte, error) {
	header, e := repDFGzipHeader(bytes.NewReader(payload))
	if e != nil || len(header) > maxGzHeader || len(payload) < len(header)+8 {
		return nil, errRepCorrupt
	}
	trailer := payload[len(payload)-8:]
	if binary.LittleEndian.Uint32(trailer) != crc32.ChecksumIEEE(plain) || binary.LittleEndian.Uint32(trailer[4:]) != uint32(len(plain)) {
		return nil, errRepMismatch
	}
	sink := &pageGzipSink3650{limit: int64(len(plain))}
	cfg := repIRStreamConfig{Target: 16 << 10, PlainHint: int64(len(plain)), Profile: repIRAutoProfile, Mode: "balanced", Workers: 1, Exact: exact}
	st, _, e := repIREncodeStream(bytes.NewReader(payload[len(header):len(payload)-8]), cfg, sink)
	if e != nil {
		return nil, e
	}
	if st.StreamLen != int64(len(payload)-len(header)-8) || len(sink.units) != st.Units || !bytes.Equal(sink.plain, plain) {
		return nil, errRepMismatch
	}
	var out bytes.Buffer
	out.Write(header)
	if e = repIRReconstructStream(&out, st.Skeleton, func(i int) ([]byte, error) {
		if i < 0 || i >= len(sink.units) {
			return nil, errRepCorrupt
		}
		return sink.units[i], nil
	}, bytes.NewReader(plain), repIRStreamDecodeOptions{Workers: 1}); e != nil {
		return nil, e
	}
	out.Write(trailer)
	if !bytes.Equal(out.Bytes(), payload) {
		return nil, errRepMismatch
	}
	recipe := binary.AppendUvarint(nil, uint64(len(header)))
	recipe = append(recipe, header...)
	recipe = append(recipe, trailer...)
	recipe = binary.AppendUvarint(recipe, uint64(len(st.Skeleton)))
	recipe = append(recipe, st.Skeleton...)
	recipe = binary.AppendUvarint(recipe, uint64(len(sink.units)))
	for _, u := range sink.units {
		recipe = binary.AppendUvarint(recipe, uint64(len(u)))
		recipe = append(recipe, u...)
	}
	return recipe, nil
}

// Independent serialized recipe read: never retains encoder objects or units.
func replayGzipPage3650(recipe, plain []byte) ([]byte, error) {
	rd := &repWireReader{b: recipe}
	header := rd.take(int(rd.uv(uint64(maxGzHeader))))
	trailer := rd.take(8)
	skel := rd.take(int(rd.uv(16 << 20)))
	count := rd.uv(1 << 16)
	if rd.err != nil || count > uint64(len(recipe)) {
		return nil, errRepCorrupt
	}
	units := make([][]byte, int(count))
	for i := range units {
		units[i] = rd.take(int(rd.uv(16 << 20)))
	}
	if rd.err != nil || rd.pos != len(recipe) || len(trailer) != 8 {
		return nil, errRepCorrupt
	}
	if binary.LittleEndian.Uint32(trailer) != crc32.ChecksumIEEE(plain) || binary.LittleEndian.Uint32(trailer[4:]) != uint32(len(plain)) {
		return nil, errRepMismatch
	}
	gh, e := repDFGzipHeader(bytes.NewReader(header))
	if e != nil || !bytes.Equal(gh, header) {
		return nil, errRepCorrupt
	}
	var out bytes.Buffer
	out.Write(header)
	if e = repIRReconstructStream(&out, skel, func(i int) ([]byte, error) {
		if i < 0 || i >= len(units) {
			return nil, errRepCorrupt
		}
		return units[i], nil
	}, bytes.NewReader(plain), repIRStreamDecodeOptions{Workers: 1}); e != nil {
		return nil, e
	}
	out.Write(trailer)
	return out.Bytes(), nil
}
func TestBacklogNativeGzipPageReference3650(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3650/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Path, SHA, Page string
		Level                 int
	}
	if e = json.Unmarshal(b, &rows); e != nil || len(rows) != 6 {
		t.Fatal(e)
	}
	price := newCompressor(true)
	cost := func(b []byte) int { z, _ := price.encodeIndependent(b); return len(z) }
	uniqueBody := map[[32]byte]bool{}
	var physical, component, once, allPlain int64
	var pages, matched, skipped int
	for _, p := range rows {
		t.Run(p.Name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			raw, e := os.ReadFile(p.Path)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(raw)) != p.SHA {
				t.Fatal("pinned external Parquet")
			}
			f, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), repStructuredParquetLimits())
			must(e)
			var count, goMatch, irWins int
			var sourceBytes, rawPrice, bodyPrice, recipePrice int64
			var elapsed time.Duration
			for gi := range f.RowGroups {
				for ci := range f.RowGroups[gi].Chunks {
					c := &f.RowGroups[gi].Chunks[ci]
					if c.Codec != repPQCodecGzip {
						t.Fatal("external producer codec")
					}
					must(f.Pages(bytes.NewReader(raw), c, func(pg *repPQPage, h []byte) error {
						payload, e := repPQReadPayload(bytes.NewReader(raw), pg)
						must(e)
						if pg.HasCRC && crc32.ChecksumIEEE(payload) != uint32(pg.CRC) {
							t.Fatal("actual producer page CRC")
						}
						want := int64(pg.Uncomp)
						if pg.Type == repPQPageDataV2 {
							n := int(pg.DefLen) + int(pg.RepLen)
							if n < 0 || n > len(payload) {
								t.Fatal("V2 levels")
							}
							if !pg.IsComp {
								skipped++
								return nil
							}
							payload = payload[n:]
							want -= int64(n)
						}
						plain, e := stdGzipPage3650(payload, want)
						must(e)
						count++
						pages++
						sourceBytes += int64(len(payload))
						rawPrice += int64(cost(payload))
						physical += int64(cost(payload))
						bp := cost(plain)
						bodyPrice += int64(bp)
						allPlain += int64(bp)
						id := sha256.Sum256(plain)
						if !uniqueBody[id] {
							uniqueBody[id] = true
							once += int64(bp)
						}
						isMatch := false
						head, e := repDFGzipHeader(bytes.NewReader(payload))
						must(e)
						for _, level := range []int{1, 6, 9} {
							var z bytes.Buffer
							g, e := gzip.NewWriterLevel(&z, level)
							must(e)
							_, e = g.Write(plain)
							must(e)
							must(g.Close())
							v := z.Bytes()
							gh, e := repDFGzipHeader(bytes.NewReader(v))
							must(e)
							if bytes.Equal(v[len(gh):len(v)-8], payload[len(head):len(payload)-8]) {
								isMatch = true
								break
							}
						}
						if isMatch {
							goMatch++
							matched++
						}
						st := time.Now()
						r0, e := repGzipPage3650(payload, plain, false)
						must(e)
						r1, e := repGzipPage3650(payload, plain, true)
						must(e)
						for _, recipe := range [][]byte{r0, r1} {
							replayed, e := replayGzipPage3650(recipe, plain)
							must(e)
							if !bytes.Equal(replayed, payload) {
								t.Fatal("serialized independent gzip recipe differs")
							}
							if count == 1 {
								if _, e = replayGzipPage3650(recipe[:len(recipe)-1], plain); e == nil {
									t.Fatal("truncated recipe accepted")
								}
								if _, e = replayGzipPage3650(append(bytes.Clone(recipe), 0), plain); e == nil {
									t.Fatal("trailing recipe accepted")
								}
							}
						}
						elapsed += time.Since(st)
						r := r0
						if cost(r1) < cost(r0) {
							r = r1
						}
						rp := cost(r)
						recipePrice += int64(rp)
						component += int64(rp)
						if rp+bp < cost(payload) {
							irWins++
						}
						if count == 1 {
							bad := bytes.Clone(payload)
							bad[len(bad)-8] ^= 1
							if _, e = stdGzipPage3650(bad, want); e == nil {
								t.Fatal("independent stdlib checksum")
							}
							if _, e = repGzipPage3650(bad, plain, false); e == nil {
								t.Fatal("owned changed trailer accepted")
							}
						}
						return nil
					}))
				}
			}
			if count == 0 {
				t.Fatal("actual compressed pages missing")
			}
			t.Logf("actual=%s compressed_pages=%d Gzip wire=%d native independent raw price=%d body=%d recipe=%d individual savings=%d Go deflate matches=%d paired full IR encode/replay=%s", p.Name, count, sourceBytes, rawPrice, bodyPrice, recipePrice, irWins, goMatch, elapsed)
		})
	}
	t.Logf("actual totals compressed pages=%d skipped uncompressedV2=%d predictor exact=%d raw independently compressed price=%d separate body+recipe=%d unique body once+recipe=%d unique bodies=%d", pages, skipped, matched, physical, allPlain+component, once+component, len(uniqueBody))
}
