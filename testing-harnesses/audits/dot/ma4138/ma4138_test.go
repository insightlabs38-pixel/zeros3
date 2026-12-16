package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func ma4138Compressed(t *testing.T, p []byte) []byte {
	t.Helper()
	var dst bytes.Buffer
	w, e := flate.NewWriter(&dst, 6)
	mustOK(t, e)
	_, e = w.Write(p)
	mustOK(t, e)
	mustOK(t, w.Close())
	r := flate.NewReader(bytes.NewReader(dst.Bytes()))
	got, e := io.ReadAll(r)
	mustOK(t, e)
	mustOK(t, r.Close())
	if !bytes.Equal(got, p) {
		t.Fatal("compression changed lane")
	}
	if dst.Len() < len(p) {
		return bytes.Clone(dst.Bytes())
	}
	return p
}

func ma4138Pool(t *testing.T, rows [][]byte) (stock, pool, unique, dupeBytes int) {
	t.Helper()
	ids := make(map[[32]byte]int)
	var table, refs, base, body []byte
	var slots [][]byte
	for _, b := range rows {
		base = append(base, b...)
		d := sha256.Sum256(b)
		id, ok := ids[d]
		if ok {
			if !bytes.Equal(slots[id], b) {
				t.Fatal("body hash collision")
			}
			dupeBytes += len(b)
		} else {
			id = len(slots)
			ids[d] = id
			slots = append(slots, b)
			table = binary.AppendUvarint(table, uint64(len(b)))
			body = append(body, b...)
		}
		refs = binary.AppendUvarint(refs, uint64(id))
	}
	// Verify the actual descriptor stream, not the planner's Go map.
	var loaded [][]byte
	payload := body
	for len(table) > 0 {
		n, k := binary.Uvarint(table)
		if k <= 0 || n == 0 || n > uint64(len(payload)) {
			t.Fatal("bad local body length")
		}
		loaded = append(loaded, payload[:n])
		payload = payload[n:]
		table = table[k:]
	}
	if len(payload) != 0 || len(loaded) != len(slots) {
		t.Fatal("body lane coverage")
	}
	decRefs := refs
	for i := range rows {
		n, k := binary.Uvarint(decRefs)
		if k <= 0 || n >= uint64(len(loaded)) || !bytes.Equal(loaded[n], rows[i]) {
			t.Fatal("body exact match")
		}
		decRefs = decRefs[k:]
	}
	if len(decRefs) != 0 {
		t.Fatal("descriptor tail")
	}
	// Table was consumed above: serialize the same unique-size varints in order.
	for _, p := range loaded {
		table = binary.AppendUvarint(table, uint64(len(p)))
	}
	stock = 1 + len(ma4138Compressed(t, base))
	const modeAndThreeLengths = 13
	pool = modeAndThreeLengths + len(ma4138Compressed(t, table)) + len(ma4138Compressed(t, refs)) + len(ma4138Compressed(t, body))
	return stock, pool, len(slots), dupeBytes
}

func TestMA4138ManagedBodyContent(t *testing.T) {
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
		t.Fatal("fixture count")
	}
	for i := range fixtures {
		fixtures[i].File = filepath.Join(root, "ma4138", "data", fixtures[i].ID+".dll")
	}
	fixtures = append(fixtures, fixture{"roslyn", filepath.Join(root, "ma4012", "data", "roslyn-4.13.0.dll"), "f821a111a5bb6404a1000884bd52bcf911a47f3449ae3a793bdc8f632451f04d", 7074088})
	for _, x := range fixtures {
		t.Run(x.ID, func(t *testing.T) {
			raw, e := os.ReadFile(x.File)
			mustOK(t, e)
			sha := sha256.Sum256(raw)
			if len(raw) != x.Bytes || hex.EncodeToString(sha[:]) != x.Sha256 {
				t.Fatal("input identity", x.ID)
			}
			f, e := repCLParse(bytes.NewReader(raw), int64(len(raw)), repCLLimits{})
			mustOK(t, e)
			source := &repCLclrSource{r: bytes.NewReader(raw), size: int64(len(raw)), lo: -1}
			bodies, e := repCLcompactFindBodiesAt(f, source, true)
			mustOK(t, e)
			sort.Slice(bodies, func(i, j int) bool { return bodies[i].Body.Off < bodies[j].Body.Off })
			last, opaque, sameOff, overlap, rawN := int64(-1), 0, 0, 0, 0
			end := int64(0)
			var rows [][]byte
			for _, i := range bodies {
				if i.Opaque {
					opaque++
					continue
				}
				b := i.Body
				if b.Off == last {
					sameOff++
					continue
				}
				last = b.Off
				if b.Off < end {
					overlap++
					continue
				}
				if b.Off < 0 || b.End <= b.Off || b.End > int64(len(raw)) {
					t.Fatal("unexpected method boundaries")
				}
				end = b.End
				rows = append(rows, raw[b.Off:b.End])
				rawN += int(b.End - b.Off)
			}
			if len(rows) < 100 {
				t.Fatal("no actual CLR body panel")
			}
			for _, limit := range []int{64 << 10, 256 << 10, len(raw)} {
				b, p, n, d := 0, 0, 0, 0
				for left := 0; left < len(rows); {
					end, used := left, 0
					for end < len(rows) && (end == left || used+len(rows[end]) <= limit) {
						used += len(rows[end])
						end++
					}
					bb, pp, nn, dd := ma4138Pool(t, rows[left:end])
					b += bb
					p += pp
					n += nn
					d += dd
					left = end
				}
				t.Logf("MA4138 body fixture=%s width=%d methods=%d raw=%d unique=%d repeated_raw=%d compressed_control=%d compressed_pool=%d excluded_overlap=%d opaque=%d same_off=%d",
					x.ID, limit, len(rows), rawN, n, d, b, p, overlap, opaque, sameOff)
			}
			t.Log("MA4138 exact: per-body reconstructed source bytes and packed ID stream")
		})
	}
}
