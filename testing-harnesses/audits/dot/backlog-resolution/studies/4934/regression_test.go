package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestSparseFloatArchiveBatch4934(t *testing.T) {
	var sources []struct {
		Corpus, Mode string
		Files        []struct{ File, Sha string }
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3358/out/source.json")
	if e != nil || json.Unmarshal(b, &sources) != nil {
		t.Fatal(e)
	}
	var oracle []struct {
		Name, SourceSHA           string
		Rows, Dim, Width, Entries uint64
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/4933/out/reference.json")
	if e != nil || json.Unmarshal(b, &oracle) != nil {
		t.Fatal(e)
	}
	by := map[string]struct {
		Name, SourceSHA           string
		Rows, Dim, Width, Entries uint64
	}{}
	for _, x := range oracle {
		by[x.Name] = x
	}
	ctx := context.Background()
	limits := SparseFloatArchiveLimits{MaxRows: 1 << 52, MaxDimensions: 1 << 42, MaxGroups: 10000, MaxEntries: 2000000, MaxRawFrameBytes: 16 << 20, MaxFrameBytes: 32 << 20, MaxDirectoryBytes: 2 << 20, MaxArchiveBytes: 64 << 20}
	check := func(name string, dim uint32, w int, rows []sparse4932Row) {
		t.Helper()
		x := by[name]
		if x.Rows != uint64(len(rows)) || x.Dim != uint64(dim) || x.Width != uint64(w) {
			t.Fatal("shape", name)
		}
		var expected [32]byte
		q, e := hex.DecodeString(x.SourceSHA)
		if e != nil {
			t.Fatal(e)
		}
		copy(expected[:], q)
		f, e := os.CreateTemp(t.TempDir(), "archive")
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		at := 0
		rec, e := BuildSparseFloatArchive(ctx, f, SparseFloatArchiveSpec{Rows: uint64(len(rows)), Dimensions: uint64(dim), Width: uint64(w), GroupSpan: 64}, limits, func() (SparseFloatArchiveRow, error) {
			for at < len(rows) {
				i := at
				at++
				r := rows[i]
				if len(r.c) == 0 {
					continue
				}
				o := SparseFloatArchiveRow{Row: uint64(i), Values: make([]SparseFloatArchiveValue, len(r.c))}
				for j, c := range r.c {
					p := r.v[j*w:]
					var v uint64
					if w == 4 {
						v = uint64(binary.LittleEndian.Uint32(p))
					} else {
						v = binary.LittleEndian.Uint64(p)
					}
					o.Values[j] = SparseFloatArchiveValue{uint64(c), v}
				}
				return o, nil
			}
			return SparseFloatArchiveRow{}, io.EOF
		})
		if e != nil || rec.SourceSHA != expected || rec.Entries != x.Entries {
			t.Fatal(name, rec, e)
		}
		a, e := OpenSparseFloatArchive(f, rec.Bytes, limits)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.Verify(ctx, &expected); e != nil {
			t.Fatal(name, e)
		}
		for k := 0; k < 32; k++ {
			i := (k * 7919) % len(rows)
			r := rows[i]
			v, e := a.ReadRow(ctx, uint64(i), uint64(len(r.c)))
			if e != nil || len(v.Values) != len(r.c) {
				t.Fatal(name, i, e)
			}
			for j, c := range r.c {
				p := r.v[j*w:]
				if v.Values[j].Coordinate != uint64(c) || w == 4 && v.Values[j].Bits != uint64(binary.LittleEndian.Uint32(p)) || w == 8 && v.Values[j].Bits != binary.LittleEndian.Uint64(p) {
					t.Fatal("selected bit identity")
				}
			}
			if len(r.c) > 0 {
				if _, e = a.ReadRow(ctx, uint64(i), uint64(len(r.c)-1)); e == nil {
					t.Fatal("selected budget")
				}
			}
		}

		// Unsorted overlapping/duplicate requests exercise one read per group.
		req := make([]uint64, 0, 64)
		for k := 0; k < 24; k++ {
			i := uint64((k * 7919) % len(rows))
			req = append(req, i, uint64((int(i)+1)%len(rows)), i)
		}
		var expectedEntries uint64
		var split int64
		for _, r := range req {
			expectedEntries += uint64(len(rows[r].c))
			g := r / rec.Spec.GroupSpan
			for _, f := range a.frames {
				if f.group == g {
					split += f.wire
					break
				}
			}
		}
		batch, e := a.ReadRows(ctx, req, len(req), expectedEntries, split)
		if e != nil || len(batch.Rows) != len(req) || batch.PhysicalBytes >= split {
			t.Fatal(name, batch.PhysicalBytes, split, e)
		}
		for i, r := range req {
			want, e := a.ReadRow(ctx, r, uint64(len(rows[r].c)))
			if e != nil || want.Row != batch.Rows[i].Row || len(want.Values) != len(batch.Rows[i].Values) {
				t.Fatal(name, i, e)
			}
			for j, v := range want.Values {
				if v != batch.Rows[i].Values[j] {
					t.Fatal(name, "exact batch")
				}
			}
		}
		if _, e = a.ReadRows(ctx, req, len(req), expectedEntries, batch.PhysicalBytes-1); e == nil {
			t.Fatal("physical budget")
		}
		if expectedEntries > 0 {
			if _, e = a.ReadRows(ctx, req, len(req), expectedEntries-1, split); e == nil {
				t.Fatal("entries budget")
			}
		}
		if _, e = a.ReadRows(ctx, req, len(req)-1, expectedEntries, split); e == nil {
			t.Fatal("rows budget")
		}
		if len(batch.Rows[0].Values) > 0 {
			old := batch.Rows[2].Values[0]
			batch.Rows[0].Values[0].Bits ^= 1
			if old != batch.Rows[2].Values[0] {
				t.Fatal("duplicate result alias")
			}
		}
		p, e := os.ReadFile(f.Name())
		if e != nil {
			t.Fatal(e)
		}
		for _, z := range a.frames {
			for _, r := range req {
				if r/rec.Spec.GroupSpan == z.group {
					p[z.off] ^= 1
					bad, e := OpenSparseFloatArchive(bytes.NewReader(p), int64(len(p)), limits)
					if e != nil {
						t.Fatal(e)
					}
					v, e := bad.ReadRows(ctx, req, len(req), expectedEntries, split)
					if e == nil || len(v.Rows) != 0 {
						t.Fatal("partial on source failure")
					}
					goto corrupted
				}
			}
		}
	corrupted:
		t.Logf("%s rows=%d batch=%d entries=%d shared/split physical=%d/%d", name, len(rows), len(req), expectedEntries, batch.PhysicalBytes, split)

	}
	for _, x := range sources {
		d, w, r := sparse4932File(t, filepath.Join(os.Getenv("ZS3358_ROOT"), x.Files[0].File), x.Files[0].Sha)
		check(x.Corpus+"-"+x.Mode, d, w, r)
	}
	for _, name := range []string{"kos", "nips"} {
		d, w, r := sparse4932PG(t, filepath.Join(os.Getenv("ZS4926_ROOT"), name, "oracle.csv"))
		check("pg-real-"+name, d, w, r)
	}
	for _, name := range []string{"a", "b", "c"} {
		d, w, r := sparse4932PG(t, filepath.Join(os.Getenv("ZS4919_ROOT"), name, "oracle.csv"))
		check("pg-mutation-"+name, d, w, r)
	}
}
