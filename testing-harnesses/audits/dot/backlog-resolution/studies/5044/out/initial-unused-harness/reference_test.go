package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"unicode/utf8"
)

// Explicit restricted typed semantics: integer literals must be exact integers,
// floats round to the declared physical lane, UTF-8 values compare lexically.
// SQL null propagation; NaN in any referenced float lane is a refusal, since
// real readers disagree on its ordering. Never a row-group may-match predicate.
type rowTruth5044 int8

const (
	rowUnknown5044 rowTruth5044 = -1
	rowFalse5044   rowTruth5044 = 0
	rowTrue5044    rowTruth5044 = 1
)

type rowEval5044 func(map[string][]byte) (rowTruth5044, error)
type rowCompare5044 func([]byte) (int, error)

func compare5044(col repPQColumn, l selLit) (rowCompare5044, error) {
	bad := func() (rowCompare5044, error) {
		return nil, fmt.Errorf("unsupported exact row literal %q for %v", l.text, col.Path)
	}
	order := func(a, b int64) int {
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	}
	switch col.Phys {
	case repPQTByteArr:
		if !l.quoted || col.Converted != 0 && col.Logical != "STRING" && col.Logical != "string" {
			return bad()
		}
		x := []byte(l.text)
		return func(v []byte) (int, error) {
			if len(v) < 4 || int(binary.LittleEndian.Uint32(v)) != len(v)-4 || !utf8.Valid(v[4:]) {
				return 0, errPQDamaged
			}
			return bytes.Compare(v[4:], x), nil
		}, nil
	case repPQTBoolean:
		if l.quoted || l.text != "true" && l.text != "false" {
			return bad()
		}
		x := int64(0)
		if l.text == "true" {
			x = 1
		}
		return func(v []byte) (int, error) {
			if len(v) != 1 || v[0] > 1 {
				return 0, errPQDamaged
			}
			return order(int64(v[0]), x), nil
		}, nil
	case repPQTInt32, repPQTInt64:
		if l.quoted || col.Converted >= 0 || col.Logical != "" {
			return bad()
		}
		x, e := strconv.ParseInt(l.text, 10, 64)
		if e != nil {
			return bad()
		}
		return func(v []byte) (int, error) {
			if col.Phys == repPQTInt32 {
				if len(v) != 4 {
					return 0, errPQDamaged
				}
				return order(int64(int32(binary.LittleEndian.Uint32(v))), x), nil
			}
			if len(v) != 8 {
				return 0, errPQDamaged
			}
			return order(int64(binary.LittleEndian.Uint64(v)), x), nil
		}, nil
	case repPQTFloat, repPQTDouble:
		if l.quoted {
			return bad()
		}
		bits := 64
		if col.Phys == repPQTFloat {
			bits = 32
		}
		x, e := strconv.ParseFloat(l.text, bits)
		if e != nil || math.IsNaN(x) || math.IsInf(x, 0) {
			return bad()
		}
		return func(v []byte) (int, error) {
			var y float64
			if bits == 32 {
				if len(v) != 4 {
					return 0, errPQDamaged
				}
				y = float64(math.Float32frombits(binary.LittleEndian.Uint32(v)))
			} else {
				if len(v) != 8 {
					return 0, errPQDamaged
				}
				y = math.Float64frombits(binary.LittleEndian.Uint64(v))
			}
			if math.IsNaN(y) {
				return 0, fmt.Errorf("ambiguous nonfinite row predicate")
			}
			if y < x {
				return -1, nil
			}
			if y > x {
				return 1, nil
			}
			return 0, nil
		}, nil
	default:
		return bad()
	}
}

func compile5044(n *selNode, columns map[string]repPQColumn) (rowEval5044, error) {
	if n.op == '&' || n.op == '|' {
		var children []rowEval5044
		for _, k := range n.kids {
			f, e := compile5044(k, columns)
			if e != nil {
				return nil, e
			}
			children = append(children, f)
		}
		return func(v map[string][]byte) (rowTruth5044, error) {
			unknown := false
			for _, f := range children {
				x, e := f(v)
				if e != nil {
					return rowUnknown5044, e
				}
				if n.op == '&' && x == rowFalse5044 || n.op == '|' && x == rowTrue5044 {
					return x, nil
				}
				unknown = unknown || x == rowUnknown5044
			}
			if unknown {
				return rowUnknown5044, nil
			}
			if n.op == '&' {
				return rowTrue5044, nil
			}
			return rowFalse5044, nil
		}, nil
	}
	col, ok := columns[n.col]
	if !ok || col.MaxRep != 0 {
		return nil, fmt.Errorf("unresolved exact top-level column %q", n.col)
	}
	if n.op == '0' || n.op == '1' {
		return func(v map[string][]byte) (rowTruth5044, error) {
			if (v[n.col] == nil) == (n.op == '0') {
				return rowTrue5044, nil
			}
			return rowFalse5044, nil
		}, nil
	}
	if n.op == 'n' {
		cmp, e := compare5044(col, n.lit)
		if e != nil {
			return nil, e
		}
		return func(v map[string][]byte) (rowTruth5044, error) {
			if v[n.col] == nil {
				return rowUnknown5044, nil
			}
			x, e := cmp(v[n.col])
			if e != nil {
				return rowUnknown5044, e
			}
			if x != 0 {
				return rowTrue5044, nil
			}
			return rowFalse5044, nil
		}, nil
	}
	if n.op != 'r' {
		return nil, fmt.Errorf("unsupported exact operation")
	}
	type bound struct {
		f           rowCompare5044
		low, strict bool
	}
	var bounds []bound
	for i, b := range append(append([]selBound(nil), n.lo...), n.hi...) {
		f, e := compare5044(col, b.lit)
		if e != nil {
			return nil, e
		}
		bounds = append(bounds, bound{f, i < len(n.lo), b.strict})
	}
	return func(values map[string][]byte) (rowTruth5044, error) {
		v := values[n.col]
		if v == nil {
			return rowUnknown5044, nil
		}
		for _, b := range bounds {
			x, e := b.f(v)
			if e != nil {
				return rowUnknown5044, e
			}
			if b.low && (x < 0 || b.strict && x == 0) || !b.low && (x > 0 || b.strict && x == 0) {
				return rowFalse5044, nil
			}
		}
		return rowTrue5044, nil
	}, nil
}
func exactPositions5044(raw []byte, where string) ([]int64, error) {
	n, e := selParse(where)
	if e != nil {
		return nil, e
	}
	needed := map[string]bool{}
	for _, name := range n.columns(nil) {
		needed[name] = true
	}
	r := bytes.NewReader(raw)
	f, e := repPQOpen(r, int64(len(raw)), repStructuredParquetLimits())
	if e != nil {
		return nil, e
	}
	cols := map[string]repPQColumn{}
	ids := map[string]int{}
	for i, c := range f.Columns {
		if len(c.Path) == 1 && needed[c.Path[0]] {
			k := c.Path[0]
			if _, ok := cols[k]; ok {
				return nil, fmt.Errorf("duplicate column")
			}
			cols[k], ids[k] = c, i
		}
	}
	if len(cols) != len(needed) {
		return nil, fmt.Errorf("unresolved exact columns")
	}
	fn, e := compile5044(n, cols)
	if e != nil {
		return nil, e
	}
	var out []int64
	var start int64
	for g, d := range f.RowGroups {
		data := map[string]*pqFlat{}
		ats := map[string]int{}
		values := map[string][]byte{}
		for k, i := range ids {
			q, e := pqDecodeFlat(r, f, &d.Chunks[i])
			if e != nil {
				return nil, e
			}
			if int64(q.rows) != d.NumRows {
				return nil, errPQDamaged
			}
			data[k] = q
		}
		for row := range int(d.NumRows) {
			for k, q := range data {
				at := ats[k]
				v := q.value(row, &at)
				ats[k] = at
				values[k] = v
				if v != nil {
					phys := cols[k].Phys
					if phys == repPQTDouble && len(v) == 8 && math.IsNaN(math.Float64frombits(binary.LittleEndian.Uint64(v))) || phys == repPQTFloat && len(v) == 4 && math.IsNaN(float64(math.Float32frombits(binary.LittleEndian.Uint32(v)))) {
						return nil, fmt.Errorf("ambiguous nonfinite row predicate")
					}
				}
			}
			yes, e := fn(values)
			if e != nil {
				return nil, e
			}
			if yes == rowTrue5044 {
				out = append(out, start+int64(row))
			}
		}
		start += d.NumRows
	}
	if start != f.NumRows {
		return nil, errPQDamaged
	}
	return out, nil
}
func TestExactRowPositions5044(t *testing.T) {
	root := os.Getenv("ZS_SELECT5039")
	external := os.Getenv("ZS_PRED5043")
	out := os.Getenv("ZS_PRED5044")
	f, e := os.Open(os.Getenv("ZS_PRED5043_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	type ref struct {
		Kind, Family, Label, Where string
		Rows, Deleted              int
		SourceFile                 string `json:"source_file"`
		SourceSHA                  string `json:"source_sha"`
		PosSHA                     string `json:"pos_sha"`
		FilePath                   string `json:"file_path"`
		DeleteFile                 string `json:"delete_file"`
		DeleteSHA                  string `json:"delete_sha"`
	}
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		var x ref
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		if x.Kind != "actual" {
			continue
		}
		raw, e := os.ReadFile(filepath.Join(root, x.SourceFile))
		if e != nil {
			t.Fatal(e)
		}
		sum := sha256.Sum256(raw)
		if hex.EncodeToString(sum[:]) != x.SourceSHA {
			t.Fatal("source pin")
		}
		positions, e := exactPositions5044(raw, x.Where)
		if e != nil {
			t.Fatal(x.Family, x.Label, e)
		}
		h := sha256.New()
		for _, v := range positions {
			h.Write(binary.LittleEndian.AppendUint64(nil, uint64(v)))
		}
		if len(positions) != x.Deleted || hex.EncodeToString(h.Sum(nil)) != x.PosSHA {
			t.Fatal(x.Label, len(positions), x.Deleted, hex.EncodeToString(h.Sum(nil)), x.PosSHA)
		}
		body, e := os.ReadFile(filepath.Join(external, x.DeleteFile))
		if e != nil {
			t.Fatal(e)
		}
		sum = sha256.Sum256(body)
		if hex.EncodeToString(sum[:]) != x.DeleteSHA {
			t.Fatal("external delete pin")
		}
		original, e := tableReadPositions(bytes.NewReader(body), int64(len(body)), nil)
		if e != nil {
			t.Fatal(e)
		}
		if len(original) != len(positions) {
			t.Fatal("external position count")
		}
		rows := make([]tablePosition, len(positions))
		for i, v := range positions {
			rows[i] = tablePosition{x.FilePath, v}
			if rows[i] != original[i] {
				t.Fatal(x.Label, i)
			}
		}
		native := tableWritePositions(rows)
		again, e := tableReadPositions(bytes.NewReader(native), int64(len(native)), nil)
		if e != nil || len(again) != len(rows) {
			t.Fatal(e, len(again), len(rows))
		}
		for i := range again {
			if again[i] != rows[i] {
				t.Fatal(i)
			}
		}
		if e = os.WriteFile(filepath.Join(out, x.DeleteFile), native, 0600); e != nil {
			t.Fatal(e)
		}
		t.Logf("family=%s predicate=%s source_rows=%d deletes=%d native_wire=%d external_wire=%d pos_sha=%s exact=true", x.Family, x.Label, x.Rows, len(rows), len(native), len(body), x.PosSHA)
		n++
	}
	if sc.Err() != nil || n != 11 {
		t.Fatal(sc.Err(), n)
	}
	raw, e := os.ReadFile(filepath.Join(external, "ieee-control.parquet"))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = exactPositions5044(raw, "x > 0.1"); e == nil {
		t.Fatal("NaN ordering ambiguity accepted")
	}
}
