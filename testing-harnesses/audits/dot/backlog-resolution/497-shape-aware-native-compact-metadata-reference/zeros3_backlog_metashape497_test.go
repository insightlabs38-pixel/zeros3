package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

type mg483Row struct {
	id   string
	sum  [32]byte
	raw  []byte
	key  string
	want []byte
}

func mg483Frame(t *testing.T, rows []mg483Row, transpose bool, level int) (int, time.Duration, time.Duration, int64) {
	t.Helper()
	var raw []byte
	raw = binary.AppendUvarint(raw, uint64(len(rows)))
	width := 0
	for _, r := range rows {
		raw = binary.AppendUvarint(raw, uint64(len(r.raw)))
		width = max(width, len(r.raw))
	}
	at := time.Now()
	if transpose {
		for col := 0; col < width; col++ {
			for _, r := range rows {
				if col < len(r.raw) {
					raw = append(raw, r.raw[col])
				}
			}
		}
	} else {
		for _, r := range rows {
			raw = append(raw, r.raw...)
		}
	}
	var z bytes.Buffer
	w, e := flate.NewWriter(&z, level)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write(raw); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	encode := time.Since(at)
	at = time.Now()
	rd := flate.NewReader(bytes.NewReader(z.Bytes()))
	b, e := io.ReadAll(rd)
	if e != nil {
		t.Fatal(e)
	}
	if e = rd.Close(); e != nil {
		t.Fatal(e)
	}
	r := bytes.NewReader(b)
	n, e := binary.ReadUvarint(r)
	if e != nil || int(n) != len(rows) {
		t.Fatal("count", n, e)
	}
	lengths := make([]int, int(n))
	var restored [][]byte
	for i := range lengths {
		l, e := binary.ReadUvarint(r)
		if e != nil || int(l) != len(rows[i].raw) {
			t.Fatal("length", l, e)
		}
		lengths[i] = int(l)
		restored = append(restored, make([]byte, int(l)))
	}
	if transpose {
		for col := 0; col < width; col++ {
			for i, l := range lengths {
				if col < l {
					v, e := r.ReadByte()
					if e != nil {
						t.Fatal(e)
					}
					restored[i][col] = v
				}
			}
		}
	} else {
		for _, p := range restored {
			if _, e = io.ReadFull(r, p); e != nil {
				t.Fatal(e)
			}
		}
	}
	if r.Len() != 0 {
		t.Fatal("trailing data")
	}
	for i, p := range restored {
		if !bytes.Equal(p, rows[i].raw) || sha256.Sum256(p) != rows[i].sum {
			t.Fatal("exact native immutable manifest", i)
		}
	}
	decode := time.Since(at)
	// Count compressed payload, a 32B whole-frame digest, 16B directory,
	// and 4B row slot per root. Existing exact root digest and locator
	// remain required; this experiment does not price actual native relocation.
	return z.Len() + 48 + 4*len(rows), encode, decode, int64(len(raw))
}

// Shape buckets contain only equal wire lengths + canonical compact flags/forms.
// Row ordinals are explicit so exact native original sequence remains reconstructible.
func mg497Shape(t *testing.T, rows []mg483Row, level int) (int, time.Duration, time.Duration) {
	t.Helper()
	type key struct {
		n            int
		flags, forms byte
	}
	order := []key{}
	by := map[key][]int{}
	for i, r := range rows {
		k := key{len(r.raw), r.raw[4], r.raw[5]}
		if _, ok := by[k]; !ok {
			order = append(order, k)
		}
		by[k] = append(by[k], i)
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if a.n != b.n {
			return a.n < b.n
		}
		if a.flags != b.flags {
			return a.flags < b.flags
		}
		return a.forms < b.forms
	})
	at := time.Now()
	raw := binary.AppendUvarint(nil, uint64(len(rows)))
	raw = binary.AppendUvarint(raw, uint64(len(order)))
	for _, k := range order {
		ix := by[k]
		raw = binary.AppendUvarint(raw, uint64(len(ix)))
		raw = binary.AppendUvarint(raw, uint64(k.n))
		for _, i := range ix {
			raw = binary.AppendUvarint(raw, uint64(i))
		}
		for col := 0; col < k.n; col++ {
			for _, i := range ix {
				raw = append(raw, rows[i].raw[col])
			}
		}
	}
	var z bytes.Buffer
	w, e := flate.NewWriter(&z, level)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write(raw); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	enc := time.Since(at)
	at = time.Now()
	rd := flate.NewReader(bytes.NewReader(z.Bytes()))
	body, e := io.ReadAll(rd)
	if e != nil {
		t.Fatal(e)
	}
	if e = rd.Close(); e != nil {
		t.Fatal(e)
	}
	r := bytes.NewReader(body)
	rn, e := binary.ReadUvarint(r)
	if e != nil || int(rn) != len(rows) {
		t.Fatal("exact row count")
	}
	gn, e := binary.ReadUvarint(r)
	if e != nil || int(gn) != len(order) {
		t.Fatal("group count")
	}
	restored := make([][]byte, len(rows))
	for range gn {
		size, e := binary.ReadUvarint(r)
		if e != nil || size == 0 || size > uint64(len(rows)) {
			t.Fatal(e)
		}
		n, e := binary.ReadUvarint(r)
		if e != nil || n == 0 {
			t.Fatal(e)
		}
		var ids []int
		for range size {
			i, e := binary.ReadUvarint(r)
			if e != nil || i >= uint64(len(rows)) || restored[i] != nil || int(n) != len(rows[i].raw) {
				t.Fatal("exact ordinal/length")
			}
			restored[i] = make([]byte, int(n))
			ids = append(ids, int(i))
		}
		for col := 0; col < int(n); col++ {
			for _, i := range ids {
				b, e := r.ReadByte()
				if e != nil {
					t.Fatal(e)
				}
				restored[i][col] = b
			}
		}
	}
	if r.Len() != 0 {
		t.Fatal("exact framing")
	}
	for i, b := range restored {
		if !bytes.Equal(b, rows[i].raw) || sha256.Sum256(b) != rows[i].sum {
			t.Fatal("exact native metadata record", i)
		}
	}
	return z.Len() + 48 + 4*len(rows), enc, time.Since(at)
}
func TestBacklogMetaShape497(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct {
		name, path string
		variable   bool
	}{
		{"fixed-Go", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", false},
		{"mixed-CLDR", "ingest84/corpus/real-cldr-crd-concat", true},
	} {
		t.Run(f.name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, f.path))
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("source=%s sha=%x", f.path, sha256.Sum256(raw))
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			s.writeBinaryManifests = true
			var rows []mg483Row
			const n = 768
			for i := range n {
				size := 1024
				ctype := "application/octet-stream"
				var meta map[string]string
				if f.variable {
					size = 512 + (i%13)*512
					ctype = []string{"application/octet-stream", "text/plain", "application/json", "image/png"}[i%4]
					if i%3 == 0 {
						meta = map[string]string{"group": fmt.Sprint(i % 11), "fixture": fmt.Sprintf("row-%04d", i)}
						if i%5 == 0 {
							meta["source-name"] = fmt.Sprintf("release/source-%04d", i)
						}
						if i%7 == 0 {
							meta["content-label"] = "calibrated metadata and source"
						}
					}
				}
				off := i * 7919 % (len(raw) - size)
				want := bytes.Clone(raw[off : off+size])
				key := fmt.Sprintf("r/%05d", i)
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(want), true, ingestOptions{size: int64(size), overlapFlush: true})
				if e != nil {
					done()
					t.Fatal(e)
				}
				ent, e := s.commitIngested("b", key, ing, ctype, meta, putCondition{})
				done()
				if e != nil {
					t.Fatal(e)
				}
				rows = append(rows, mg483Row{id: ent.manifestUUID, sum: ent.manifestSHA256, key: key, want: want})
			}
			if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			var total, deltaBytes, eligible int
			for i := range rows {
				row := &rows[i]
				m, b, e := s.readManifestSHA(row.id, row.sum)
				if e != nil {
					t.Fatal(e)
				}
				if !bytes.HasPrefix(b, []byte(manifestCompactMagic)) || sha256.Sum256(b) != row.sum {
					t.Fatal("actual native compact root")
				}
				row.raw = bytes.Clone(b)
				total += len(b)
				if u, ok := nsParseUUID(m.ManifestUUID); ok && u[6]>>4 == 7 && u[8]>>6 == 2 {
					if ns, ok := manifestUnixNano(m.CreatedAt); ok {
						ms := int64(binary.BigEndian.Uint64(append([]byte{0, 0}, u[:6]...)))
						// Explicitly restrict reference arithmetic to representable Unix-ns range.
						if ms <= 9223372036854 && ns >= 0 {
							base := ms * 1_000_000
							delta := ns - base
							var scratch [10]byte
							z := binary.PutVarint(scratch[:], delta)
							d, k := binary.Varint(scratch[:z])
							if k != z || base+d != ns {
								t.Fatal("timestamp exact")
							}
							eligible++
							deltaBytes += min(z, 8)
						}
					}
				}
				o447Check(t, s, row.key, row.want)
			}
			o447Deep(t, s)
			wanted := map[[32]byte]bool{}
			for _, r := range rows {
				wanted[r.sum] = true
			}
			got := map[[32]byte]int{}
			var physicalCharge int64
			if e = filepath.WalkDir(dir, func(path string, d fs.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if !d.Type().IsRegular() || !strings.HasSuffix(path, packFileSuffix) {
					return nil
				}
				pi, entries, e := loadPackFile(path)
				if e != nil {
					return e
				}
				for _, en := range entries {
					if wanted[en.sha] {
						got[en.sha]++
						physicalCharge += int64(en.stored) + int64(pi.recHdr()) + int64(packIndexEntrySize)
					}
				}
				return nil
			}); e != nil {
				t.Fatal(e)
			}
			t.Logf("native_packed_manifest_matches=%d/%d actual_record_index_charge=%d", len(got), len(rows), physicalCharge)

			t.Logf("native_manifest_bytes=%d rows=%d uuid_delta_eligible=%d delta_or_raw_bytes=%d raw_timestamp_bytes=%d", total, n, eligible, deltaBytes+8*(n-eligible), 8*n)
			for _, group := range []int{16, 64, 256} {
				for _, level := range []int{flate.BestSpeed, 6} {
					for rep := 0; rep < 3; rep++ {
						for j := range 3 {
							mode := (rep + j) % 3
							cols := mode == 1
							var count int
							var enc, dec time.Duration
							var rawSize int64
							for at := 0; at < len(rows); at += group {
								var b int
								var e, d time.Duration
								var r int64
								if mode == 2 {
									b, e, d = mg497Shape(t, rows[at:min(at+group, len(rows))], level)
								} else {
									b, e, d, r = mg483Frame(t, rows[at:min(at+group, len(rows))], cols, level)
								}
								count += b
								enc += e
								dec += d
								rawSize += r
							}
							t.Logf("group=%d level=%d rep=%d mode=%d priced=%d decoded_raw=%d encode=%s decode=%s", group, level, rep, mode, count, rawSize, enc, dec)
						}
					}
				}
			}
		})
	}
}
