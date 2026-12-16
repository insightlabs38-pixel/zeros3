package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type ma4158Body struct {
	body repCLBody
	raw  []byte
}

func ma4158Extract(t *testing.T, x ma4158Body, wide bool) (shape, holes, values []byte) {
	t.Helper()
	type slot struct {
		off   int64
		value uint32
	}
	s := make([]slot, 0, len(x.body.Toks)+len(x.body.Clauses)+1)
	for _, v := range x.body.Toks {
		s = append(s, slot{v.Off, v.Val})
	}
	if wide {
		if x.body.LocalOff > 0 && x.body.LocalTok != 0 {
			s = append(s, slot{x.body.LocalOff, x.body.LocalTok})
		}
		for _, v := range x.body.Clauses {
			if v.TokOff > 0 && v.TokVal != 0 {
				s = append(s, slot{v.TokOff, v.TokVal})
			}
		}
	}
	sort.Slice(s, func(i, j int) bool { return s[i].off < s[j].off })
	shape = bytes.Clone(x.raw)
	var off int64
	holes = binary.AppendUvarint(nil, uint64(len(s)))
	for i, v := range s {
		at := v.off - x.body.Off
		if at < 0 || at+4 > int64(len(shape)) || (i > 0 && at-off < 4) || binary.LittleEndian.Uint32(x.raw[at:at+4]) != v.value {
			t.Fatal("inconsistent validated slot", i, at)
		}
		holes = binary.AppendUvarint(holes, uint64(at-off))
		values = binary.LittleEndian.AppendUint32(values, v.value)
		clear(shape[at : at+4])
		off = at
	}
	return
}
func ma4158Decode(t *testing.T, shape, holes, values []byte, want [][]byte, ids, shapeLen []byte) {
	t.Helper()
	take := func(b *[]byte) int {
		n, k := binary.Uvarint(*b)
		if k <= 0 || n > 1<<30 {
			t.Fatal("bad lab descriptor")
		}
		*b = (*b)[k:]
		return int(n)
	}
	var stored [][]byte
	for len(shapeLen) > 0 {
		n := take(&shapeLen)
		if n <= 0 || n > len(shape) {
			t.Fatal("bad shape coverage")
		}
		stored = append(stored, shape[:n])
		shape = shape[n:]
	}
	if len(shape) != 0 {
		t.Fatal("shape tail")
	}
	for i, x := range want {
		k := i
		if ids != nil {
			k = take(&ids)
		}
		if k >= len(stored) {
			t.Fatal("bad shape reference")
		}
		dst := bytes.Clone(stored[k])
		off := 0
		holesN := take(&holes)
		for range holesN {
			off += take(&holes)
			if off+4 > len(dst) || len(values) < 4 {
				t.Fatal("unexpected operand lane")
			}
			copy(dst[off:off+4], values[:4])
			values = values[4:]
		}
		if !bytes.Equal(dst, x) {
			t.Fatal("reconstructed method differs", i)
		}
	}
	if len(ids) != 0 || len(holes) != 0 || len(values) != 0 {
		t.Fatal("descriptor tail")
	}
}
func ma4158Measure(t *testing.T, rows []ma4158Body, wide bool) ([4]int, int) {
	t.Helper()
	var originals [][]byte
	var raw, shapes, lengths, holes, values, unique, uLength, index []byte
	seen := map[[32]byte]int{}
	var uShape [][]byte
	for _, r := range rows {
		raw = append(raw, r.raw...)
		originals = append(originals, r.raw)
		p, h, b := ma4158Extract(t, r, wide)
		holes = append(holes, h...)
		values = append(values, b...)
		shapes = append(shapes, p...)
		lengths = binary.AppendUvarint(lengths, uint64(len(p)))
		d := sha256.Sum256(p)
		id, ok := seen[d]
		if !ok {
			id = len(uShape)
			seen[d] = id
			uShape = append(uShape, p)
			unique = append(unique, p...)
			uLength = binary.AppendUvarint(uLength, uint64(len(p)))
		} else if !bytes.Equal(uShape[id], p) {
			t.Fatal("normalized collision")
		}
		index = binary.AppendUvarint(index, uint64(id))
	}
	ma4158Decode(t, shapes, holes, values, originals, nil, lengths)
	ma4158Decode(t, unique, holes, values, originals, index, uLength)
	price := func(lanes ...[]byte) int {
		total := 1 + 4*len(lanes)
		for _, x := range lanes {
			total += len(ma4138Compressed(t, x))
		}
		return total
	}
	return [4]int{price(raw), price(shapes, lengths, holes, values), price(unique, uLength, holes, values, index), price(holes, values)}, len(uShape)
}
func TestMA4158NormalizedBodyContent(t *testing.T) {
	type fixture struct {
		ID, File, Sha256 string
		Bytes            int
	}
	root := os.Getenv("MA4138_ROOT")
	entries, e := os.ReadFile(filepath.Join(root, "ma4138", "manifest.json"))
	mustOK(t, e)
	var fixtures []fixture
	mustOK(t, json.Unmarshal(entries, &fixtures))
	if len(fixtures) != 3 {
		t.Fatal("wrong fixture set")
	}
	for i := range fixtures {
		fixtures[i].File = filepath.Join(root, "ma4138", "data", fixtures[i].ID+".dll")
	}
	fixtures = append(fixtures, fixture{"roslyn", filepath.Join(root, "ma4012", "data", "roslyn-4.13.0.dll"), "f821a111a5bb6404a1000884bd52bcf911a47f3449ae3a793bdc8f632451f04d", 7074088})
	for _, x := range fixtures {
		t.Run(x.ID, func(t *testing.T) {
			raw, e := os.ReadFile(x.File)
			mustOK(t, e)
			dig := sha256.Sum256(raw)
			if len(raw) != x.Bytes || hex.EncodeToString(dig[:]) != x.Sha256 {
				t.Fatal("wrong immutable fixture")
			}
			f, e := repCLParse(bytes.NewReader(raw), int64(len(raw)), repCLLimits{})
			mustOK(t, e)
			ar := &repCLclrSource{r: bytes.NewReader(raw), size: int64(len(raw)), lo: -1}
			body, e := repCLcompactFindBodiesAt(f, ar, true)
			mustOK(t, e)
			sort.Slice(body, func(i, j int) bool { return body[i].Body.Off < body[j].Body.Off })
			end := int64(0)
			var rows []ma4158Body
			for _, r := range body {
				x := r.Body
				if r.Opaque || x.Off < end {
					continue
				}
				if x.Off < 0 || x.Off >= x.End || x.End > int64(len(raw)) {
					t.Fatal("invalid body coverage")
				}
				rows = append(rows, ma4158Body{x, raw[x.Off:x.End]})
				end = x.End
			}
			if len(rows) < 100 {
				t.Fatal("missing real methods")
			}
			for _, width := range []int{64 << 10, len(raw)} {
				for _, wide := range []bool{false, true} {
					var sum [4]int
					unique := 0
					for a := 0; a < len(rows); {
						b, n := a, 0
						for b < len(rows) && (b == a || n+len(rows[b].raw) <= width) {
							n += len(rows[b].raw)
							b++
						}
						p, u := ma4158Measure(t, rows[a:b], wide)
						for j, v := range p {
							sum[j] += v
						}
						unique += u
						a = b
					}
					t.Logf("MA4158 fixture=%s width=%d wide=%v methods=%d unique=%d raw=%d split=%d pooled=%d token_meta=%d",
						x.ID, width, wide, len(rows), unique, sum[0], sum[1], sum[2], sum[3])
				}
			}
			t.Log("MA4158 exact: CLR method bytes after full operand lane rebuild")
		})
	}
}
