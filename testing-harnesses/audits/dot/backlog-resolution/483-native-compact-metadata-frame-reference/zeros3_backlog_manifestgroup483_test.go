package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
func TestBacklogManifestGroup483(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct {
		name, path string
		variable   bool
	}{
		{"fixed", "elf116-corpus/rg-15.1.0.elf", false},
		{"mixed", "dex111-corpus/calendar-23.dex", true},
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
					size = 512 + (i%7)*512
					ctype = []string{"application/octet-stream", "text/plain", "application/json", "image/png"}[i%4]
					if i%3 == 0 {
						meta = map[string]string{"group": fmt.Sprint(i % 11), "fixture": fmt.Sprintf("row-%04d", i)}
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
			t.Logf("native_manifest_bytes=%d rows=%d uuid_delta_eligible=%d delta_or_raw_bytes=%d raw_timestamp_bytes=%d", total, n, eligible, deltaBytes+8*(n-eligible), 8*n)
			for _, group := range []int{16, 64, 256} {
				for _, level := range []int{flate.BestSpeed, 6} {
					for rep := 0; rep < 3; rep++ {
						for _, cols := range []bool{rep%2 == 1, rep%2 == 0} {
							var count int
							var enc, dec time.Duration
							var rawSize int64
							for at := 0; at < len(rows); at += group {
								b, e, d, r := mg483Frame(t, rows[at:min(at+group, len(rows))], cols, level)
								count += b
								enc += e
								dec += d
								rawSize += r
							}
							t.Logf("group=%d level=%d rep=%d transpose=%t priced=%d decoded_raw=%d encode=%s decode=%s", group, level, rep, cols, count, rawSize, enc, dec)
						}
					}
				}
			}
		})
	}
}
