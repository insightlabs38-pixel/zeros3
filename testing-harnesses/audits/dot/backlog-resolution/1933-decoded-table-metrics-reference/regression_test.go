package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func decodedTableBounds1933(meta *pqMeta, p *pqInfo, idx int, body []byte) (pqStats, bool, error) {
	leaf := meta.selLeaves()[idx]
	c := p.leaves[idx]
	t := c.typ
	var out pqStats
	if !leaf.flat || t == nil || !(t.integral() || t.kind == "boolean" || t.kind == "string" || t.kind == "binary") {
		return out, false, nil
	}
	valid := true
	for _, g := range meta.groups {
		q := g.cols[idx]
		out.size += q.size
		out.values += q.values
		f, e := pqChunkFacts(bufio.NewReaderSize(bytes.NewReader(body[q.off:q.off+q.size]), 64<<10), q.size, q.codec, q.values, &leaf.t, false)
		if e != nil || f.class == 0 || f.n != q.values || f.nulls < 0 || f.nulls > f.n {
			return out, false, e
		}
		out.nulls += f.nulls
		if f.n == f.nulls {
			continue
		}
		var lo, hi []byte
		if f.class == 'i' && len(f.iv) > 0 && (t.integral() || t.kind == "boolean") {
			from := func(k uint64) []byte {
				v := int64(k ^ 1<<63)
				switch leaf.t.phys {
				case repPQTBoolean:
					if v == 0 || v == 1 {
						return []byte{byte(v)}
					}
				case repPQTInt32:
					return binary.LittleEndian.AppendUint32(nil, uint32(int32(v)))
				case repPQTInt64:
					return binary.LittleEndian.AppendUint64(nil, uint64(v))
				}
				return nil
			}
			lo, hi = c.bound(from(f.iv[0].lo)), c.bound(from(f.iv[len(f.iv)-1].hi))
		} else if f.class == 'b' && (t.kind == "string" || t.kind == "binary") && f.lo != nil && !f.cut && !f.open && (f.one || len(f.lo) < selBoundMax) {
			lo, hi = bytes.Clone(f.lo), bytes.Clone(f.hi)
			if lo == nil {
				lo = []byte{}
			}
			if hi == nil {
				hi = []byte{}
			}
		}
		if lo == nil || hi == nil || t.compare(lo, hi) > 0 {
			valid = false
			continue
		}
		if out.lo == nil || t.compare(lo, out.lo) < 0 {
			out.lo = lo
		}
		if out.hi == nil || t.compare(hi, out.hi) > 0 {
			out.hi = hi
		}
	}
	if !valid {
		out.lo, out.hi = nil, nil
	}
	return out, valid, nil
}
func TestBacklogReferenceDecodedTableMetrics1933(t *testing.T) {
	dir := "/tmp/zs-resume/studies/1933/data"
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	type field struct {
		Nulls, Count  int64
		Lo, Hi        *string
		Exact, Single bool
	}
	var rows []struct {
		Name, Sha256, Mode string
		Bytes              int
		Expected           map[string]field
	}
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	if len(rows) != 6 {
		t.Fatal("fixture set")
	}
	for _, x := range rows {
		t.Run(x.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(dir, x.Name+".parquet"))
			if e != nil || len(b) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.Sha256 {
				t.Fatal("source identity")
			}
			rd := func(off, n int64) ([]byte, error) {
				if off < 0 || n < 0 || off > int64(len(b))-n {
					return nil, io.ErrUnexpectedEOF
				}
				return b[off : off+n], nil
			}
			meta, e := pqReadMeta(int64(len(b)), rd, 0)
			if e != nil {
				t.Fatal(e)
			}
			if e = meta.check(); e != nil {
				t.Fatal(e)
			}
			p, e := pqRead(int64(len(b)), rd)
			if e != nil {
				t.Fatal(e)
			}
			count := 0
			for i, c := range p.leaves {
				exp, yes := x.Expected[c.name]
				if !yes {
					continue
				}
				count++
				old := p.stats[i]
				if old.nulls != -1 || old.lo != nil || old.hi != nil {
					t.Fatalf("unexpected footer statistics for %s: %+v", c.name, old)
				}
				got, exact, e := decodedTableBounds1933(meta, p, i, b)
				if e != nil {
					t.Fatal(c.name, e)
				}
				if got.values != exp.Count || got.nulls != exp.Nulls || exact != exp.Exact {
					t.Fatalf("decoded values/nulls/exact %s %+v %t expected %+v", c.name, got, exact, exp)
				}
				cmp := func(w []byte, v *string) bool {
					if v == nil {
						return w == nil
					}
					a, e := hex.DecodeString(*v)
					return e == nil && w != nil && bytes.Equal(w, a)
				}
				if exact && (!cmp(got.lo, exp.Lo) || !cmp(got.hi, exp.Hi)) {
					t.Fatalf("metric mismatch %s %x/%x expected %v/%v", c.name, got.lo, got.hi, exp.Lo, exp.Hi)
				}
				if !exact && (got.lo != nil || got.hi != nil) {
					t.Fatal("unqualified long bounds")
				}
				provenSingle := exact && got.nulls == 0 && got.lo != nil && c.typ.compare(got.lo, got.hi) == 0
				if provenSingle != (exp.Single && exp.Nulls == 0 && exp.Exact) {
					t.Fatalf("partition proof %s", c.name)
				}
				t.Logf("source=%s field=%s rows=%d nulls=%d exact=%t single=%t bytes=%d", x.Name, c.name, got.values, got.nulls, exact, provenSingle, got.size)
			}
			if count != len(x.Expected) {
				t.Fatalf("field roster %d %d", count, len(x.Expected))
			}
		})
	}
}
