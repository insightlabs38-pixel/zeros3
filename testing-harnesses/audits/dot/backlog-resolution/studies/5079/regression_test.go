package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func variantSignedTest5079(b []byte) string {
	q := make([]byte, len(b))
	for i := range b {
		q[len(b)-i-1] = b[i]
	}
	z := new(big.Int).SetBytes(q)
	if b[len(b)-1]&0x80 != 0 {
		z.Sub(z, new(big.Int).Lsh(big.NewInt(1), uint(len(b)*8)))
	}
	return z.String()
}
func variantTag5079(v VariantValue) map[string]any {
	switch v.Kind {
	case VariantNull:
		return map[string]any{"t": "variant-null"}
	case VariantBoolean:
		if v.Bool {
			return map[string]any{"t": "true"}
		}
		return map[string]any{"t": "false"}
	case VariantInteger:
		return map[string]any{"t": "int", "width": v.Width, "v": strconv.FormatInt(v.Int, 10)}
	case VariantFloat:
		var q []byte
		for i := 0; i < int(v.Width); i++ {
			q = append(q, byte(v.FloatBits>>uint(i*8)))
		}
		return map[string]any{"t": "float", "width": v.Width, "bits": hex.EncodeToString(q)}
	case VariantDecimal:
		return map[string]any{"t": "decimal", "width": v.Width, "scale": v.Scale, "unscaled": variantSignedTest5079(v.Bytes)}
	case VariantDate, VariantTimestampMicros, VariantTimestampNTZMicros, VariantTimeMicros, VariantTimestampNanos, VariantTimestampNTZNanos:
		names := map[VariantKind]string{VariantDate: "date-days", VariantTimestampMicros: "timestamp-micros", VariantTimestampNTZMicros: "timestamp-ntz-micros", VariantTimeMicros: "time-micros", VariantTimestampNanos: "timestamp-nanos", VariantTimestampNTZNanos: "timestamp-ntz-nanos"}
		return map[string]any{"t": names[v.Kind], "v": strconv.FormatInt(v.Int, 10)}
	case VariantBinary:
		return map[string]any{"t": "binary", "hex": hex.EncodeToString(v.Bytes)}
	case VariantUUID:
		return map[string]any{"t": "uuid", "hex": hex.EncodeToString(v.Bytes)}
	case VariantString:
		return map[string]any{"t": "string", "v": v.Text}
	case VariantArray:
		a := make([]any, len(v.Array))
		for i, x := range v.Array {
			a[i] = variantTag5079(x)
		}
		return map[string]any{"t": "array", "v": a}
	case VariantObject:
		a := map[string]any{}
		for _, x := range v.Object {
			a[x.Name] = variantTag5079(x.Value)
		}
		return map[string]any{"t": "object", "v": a}
	}
	panic("kind")
}
func TestBinaryVariantDecode5079(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_VARIANTS5079"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 8<<20)
	var n, nodes, noncanonical, objects, arrays, dup int
	paired := map[string]map[string]map[int]variantPair5079{}
	for sc.Scan() {
		var r struct {
			Source          string
			Path            []any
			Metadata, Value []byte
			Expected        any
			Stats           struct {
				Nodes               int `json:"nodes"`
				Depth               int `json:"max_depth"`
				NonCanonical        int `json:"noncanonical_object_order"`
				NonMonotonicObject  int `json:"nonmonotonic_object"`
				NonMonotonicArray   int `json:"nonmonotonic_array"`
				DuplicateDictionary int `json:"duplicate_dictionary"`
			}
		}
		if e := json.Unmarshal(sc.Bytes(), &r); e != nil {
			t.Fatal(e)
		}
		v, st, e := DecodeVariantValue(r.Metadata, r.Value, VariantDecodeLimits{})
		if e != nil {
			t.Fatal(r.Source, r.Path, e)
		}
		b, e := json.Marshal(variantTag5079(v))
		if e != nil {
			t.Fatal(e)
		}
		var got any
		if e = json.Unmarshal(b, &got); e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(got, r.Expected) || st.Nodes != r.Stats.Nodes || st.Depth != r.Stats.Depth || st.NonCanonicalObjectOrder != r.Stats.NonCanonical || st.NonMonotonicObject != r.Stats.NonMonotonicObject || st.NonMonotonicArray != r.Stats.NonMonotonicArray || st.DuplicateDictionary != r.Stats.DuplicateDictionary {
			t.Fatal("semantic/stats", r.Source, r.Path, st, r.Stats)
		}
		if n == 0 {
			a, ok := v.Lookup("a")
			if !ok || a.Int != 1 || a.Kind != VariantInteger {
				t.Fatal("lookup")
			}
			if _, ok := v.Lookup("absent"); ok {
				t.Fatal("absent lookup")
			}
		}
		if strings.HasSuffix(r.Source, ".parquet") && len(r.Path) == 4 {
			col, ok := r.Path[3].(string)
			row, ok2 := r.Path[0].(float64)
			if !ok || !ok2 || row < 0 || row != float64(int(row)) {
				t.Fatal("source row path")
			}
			f := paired[r.Source]
			if f == nil {
				f = map[string]map[int]variantPair5079{}
				paired[r.Source] = f
			}
			x := f[col]
			if x == nil {
				x = map[int]variantPair5079{}
				f[col] = x
			}
			if _, ok := x[int(row)]; ok {
				t.Fatal("duplicate raw row pair")
			}
			x[int(row)] = variantPair5079{sha256.Sum256(r.Metadata), sha256.Sum256(r.Value), r.Expected}
		}
		n++
		nodes += st.Nodes
		noncanonical += st.NonCanonicalObjectOrder
		objects += st.NonMonotonicObject
		arrays += st.NonMonotonicArray
		dup += st.DuplicateDictionary
	}
	if e := sc.Err(); e != nil {
		t.Fatal(e)
	}
	if n != 760 || nodes != 2843 || noncanonical != 1 || objects != 18 || arrays != 1 || dup != 1 {
		t.Fatal(n, nodes, noncanonical, objects, arrays, dup)
	}
	t.Logf("native exact actual pairs=%d nodes=%d order exception=%d nonmonotonic objects=%d arrays=%d duplicate dictionary=%d", n, nodes, noncanonical, objects, arrays, dup)
	if os.Getenv("ZS_ROOTV5079") != "" || os.Getenv("ZS_VARIANTS5079") == "/tmp/zs-variant5077/pairs.jsonl.gz" {
		t.Run("native-parquet-row-pairing", func(t *testing.T) { variantPairing5079(t, paired) })
	}
}
func TestVariantLimitsAndOwnership5079(t *testing.T) {
	m := []byte{1, 0, 0}
	v := []byte{60, 3, 0, 0, 0, 1, 2, 3} // ordinary binary value
	q, _, e := DecodeVariantValue(m, v, VariantDecodeLimits{})
	if e != nil || q.Kind != VariantBinary || len(q.Bytes) != 3 {
		t.Fatal(q, e)
	}
	v[5] = 9
	if q.Bytes[0] != 1 {
		t.Fatal("mutable source alias")
	}
	for _, x := range []struct {
		m, v []byte
		l    VariantDecodeLimits
	}{
		{[]byte{2, 0, 0}, []byte{0}, VariantDecodeLimits{}},
		{m, []byte{20, 1}, VariantDecodeLimits{}},
		{m, []byte{0}, VariantDecodeLimits{MaxMetadataBytes: 1}},
		{m, []byte{12, 1}, VariantDecodeLimits{MaxValueBytes: 1}},
		{[]byte{1, 2, 0, 1, 2, 'a', 'b'}, []byte{2, 2, 0, 1, 0, 2, 4, 12, 1, 12, 2}, VariantDecodeLimits{MaxNodes: 1}},
		{[]byte{1, 2, 0, 1, 2, 'a', 'b'}, []byte{2, 2, 0, 1, 0, 2, 4, 12, 1, 12, 2}, VariantDecodeLimits{MaxDictionary: 1}},
	} {
		if _, _, e := DecodeVariantValue(x.m, x.v, x.l); e == nil {
			t.Fatal("unexpected acceptance", fmt.Sprint(x))
		}
	}
}

type variantPair5079 struct {
	meta, value [32]byte
	expected    any
}

func variantPairing5079(t *testing.T, paired map[string]map[string]map[int]variantPair5079) {
	var files, columns, nonnull, nulls int
	for name, groups := range paired {
		root := os.Getenv("ZS_ROOTV5079")
		if root == "" {
			root = "/tmp/zs-resume"
		}
		path := filepath.Join(root, "fixtures/impala5076", name)
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		r := bytes.NewReader(b)
		f, e := repPQOpen(r, int64(len(b)), repStructuredParquetLimits())
		if e != nil {
			t.Fatal(name, e)
		}
		files++
		for group, expected := range groups {
			columns++
			ci := [2]int{-1, -1}
			for j, child := range []string{"metadata", "value"} {
				ci[j] = slices.IndexFunc(f.Columns, func(c repPQColumn) bool { return len(c.Path) == 2 && c.Path[0] == group && c.Path[1] == child })
				if ci[j] < 0 || f.Columns[ci[j]].Phys != repPQTByteArr || f.Columns[ci[j]].MaxRep != 0 {
					t.Fatal("variant envelope", name, group, child)
				}
			}
			if f.Columns[ci[0]].MaxDef != f.Columns[ci[1]].MaxDef {
				t.Fatal("parent validity")
			}
			pos := 0
			seen := 0
			for _, g := range f.RowGroups {
				var flat [2]*pqFlat
				var at [2]int
				for j, k := range ci {
					flat[j], e = pqDecodeFlat(r, f, &g.Chunks[k])
					if e != nil || int64(flat[j].rows) != g.NumRows {
						t.Fatal(name, group, e)
					}
				}
				for i := 0; i < int(g.NumRows); i++ {
					m, v := flat[0].value(i, &at[0]), flat[1].value(i, &at[1])
					w, ok := expected[pos]
					pos++
					if !ok {
						if m != nil || v != nil {
							t.Fatal("SQL null", name, group, pos)
						}
						nulls++
						continue
					}
					if len(m) < 4 || len(v) < 4 || int(binary.LittleEndian.Uint32(m)) != len(m)-4 || int(binary.LittleEndian.Uint32(v)) != len(v)-4 {
						t.Fatal("physical envelope", name, group, pos)
					}
					m, v = m[4:], v[4:]
					if sha256.Sum256(m) != w.meta || sha256.Sum256(v) != w.value {
						t.Fatal("row pairing", name, group, pos)
					}
					q, _, e := DecodeVariantValue(m, v, VariantDecodeLimits{})
					if e != nil {
						t.Fatal(e)
					}
					a, e := json.Marshal(variantTag5079(q))
					if e != nil {
						t.Fatal(e)
					}
					var val any
					if e = json.Unmarshal(a, &val); e != nil || !reflect.DeepEqual(w.expected, val) {
						t.Fatal("value", name, group, pos, e)
					}
					seen++
					nonnull++
				}
			}
			if seen != len(expected) || int64(pos) != f.NumRows {
				t.Fatal("count", name, group, seen, pos)
			}
		}
	}
	if files != 6 || columns != 7 || nonnull != 21+4+622+34+54+2 {
		t.Fatal("coverage mismatch", files, columns, nonnull, nulls)
	}
	t.Logf("native actual top-level Parquet groups=%d files=%d nonnull=%d SQL-null=%d exact paired source rows", columns, files, nonnull, nulls)
}
