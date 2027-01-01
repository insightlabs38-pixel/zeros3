package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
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
	for _, d := range f.RowGroups {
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
func TestNativePredicateDeleteCommit5062(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_SELECT5039")
	out := os.Getenv("ZS_TABLE5062")
	type ref struct {
		Kind, Family, Label, Where string
		Rows, Deleted              int
		SourceFile                 string `json:"source_file"`
		SourceSHA                  string `json:"source_sha"`
		PosSHA                     string `json:"pos_sha"`
	}
	f, e := os.Open(os.Getenv("ZS_PRED5043_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	refs := map[string]ref{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var x ref
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		if x.Kind == "actual" {
			refs[x.Family+"-"+x.Label] = x
		}
	}
	if e = sc.Err(); e != nil {
		t.Fatal(e)
	}
	for _, caseDef := range []struct {
		family      string
		preds, cols []string
	}{
		{"owid", []string{"country-in", "not-in"}, []string{"iso_code", "new_cases"}},
		{"go", []string{"range", "boolean-and"}, []string{"path", "bytes", "todo", "lines"}},
	} {
		t.Run(caseDef.family, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("delete-reference"))
			x := refs[caseDef.family+"-"+caseDef.preds[0]]
			raw, e := os.ReadFile(filepath.Join(root, x.SourceFile))
			must(e)
			sum := sha256.Sum256(raw)
			if hex.EncodeToString(sum[:]) != x.SourceSHA {
				t.Fatal("source pin")
			}
			_, e = s.PutObject("delete-reference", "source.parquet", raw, "", nil)
			must(e)
			c, e := s.TableChange(ctx, TableChange{Create: true, MergeSchema: true, AllowUnmapped: true, Add: []TableAdd{{From: ComposeSource{Bucket: "delete-reference", Key: "source.parquet"}}}})
			must(e)
			id := c.Table
			initial, e := s.TableScan(id, TableScanOptions{})
			must(e)
			if len(initial.Files) != 1 || initial.Files[0].Records != int64(x.Rows) {
				t.Fatal("initial scan")
			}
			seen := map[int64]bool{}
			for phase, label := range caseDef.preds {
				x = refs[caseDef.family+"-"+label]
				p, e := exactPositions5044(raw, x.Where)
				must(e)
				h := sha256.New()
				for _, i := range p {
					h.Write(binary.LittleEndian.AppendUint64(nil, uint64(i)))
				}
				if len(p) != x.Deleted || hex.EncodeToString(h.Sum(nil)) != x.PosSHA {
					t.Fatal("independent predicate proof")
				}
				scan, e := s.TableScan(id, TableScanOptions{})
				must(e)
				if len(scan.Files) != 1 {
					t.Fatal("source file changed")
				}
				file := scan.Files[0]
				var next []tablePosition
				for _, i := range p {
					if !seen[i] {
						seen[i] = true
						next = append(next, tablePosition{file.entry.path, i})
					}
				}
				if len(next) == 0 {
					t.Fatal("no newly deleted rows")
				}
				body := tableWritePositions(next)
				key := fmt.Sprintf("delete-%d.parquet", phase)
				_, e = s.PutObject("delete-reference", key, body, "", nil)
				must(e)
				change := TableChange{Table: id, If: &TableIf{Generation: scan.Generation, Snapshot: &scan.Snapshot}, AddDeletes: []TableAddDelete{{From: ComposeSource{Bucket: "delete-reference", Key: key}}}}
				if phase == 1 {
					wrong := change
					wrong.If = &TableIf{Generation: initial.Generation, Snapshot: &initial.Snapshot}
					if _, e = s.TableChange(ctx, wrong); e == nil {
						t.Fatal("stale predicate plan accepted")
					}
					same, e := s.TableScan(id, TableScanOptions{})
					must(e)
					if same.Generation != scan.Generation || same.Commitment != scan.Commitment {
						t.Fatal("stale change altered root")
					}
				}
				got, e := s.TableChange(ctx, change)
				must(e)
				if got.Generation != scan.Generation+1 || got.DeletesAdded != 1 {
					t.Fatal("single native generation publication")
				}
				curr, e := s.TableScan(id, TableScanOptions{})
				must(e)
				if len(curr.Files) != 1 || len(curr.Files[0].Deletes) != phase+1 {
					t.Fatal("published file association")
				}
				prior, e := s.TableScan(id, TableScanOptions{Generation: initial.Generation})
				must(e)
				if len(prior.Files) != 1 || len(prior.Files[0].Deletes) != 0 || prior.Commitment != initial.Commitment {
					t.Fatal("old snapshot changed")
				}
				view, e := s.ViewOpen(ViewRequest{Version: 1, View: newUUIDv7(), TTL: 60, Members: []ViewMember{{Name: "t", Kind: "tree", ID: id}}, Select: map[string]TableSelect{"t": {Columns: caseDef.cols}}}, nil)
				must(e)
				if len(view.Members) != 1 || view.Members[0].Selected == nil {
					t.Fatal("view")
				}
				stats := view.Members[0].Selected
				if stats.RowsKept != int64(x.Rows-len(seen)) || stats.DeletedRows != int64(len(seen)) {
					t.Fatal("view row counts", stats)
				}
				cli := s.viewClient()
				resp, list, e := cli.signAndDo(ctx, "GET", "/"+view.Bucket+"?list-type=2", nil, nil)
				must(e)
				if resp.StatusCode != 200 {
					t.Fatal(resp.Status)
				}
				var listing struct {
					Contents []struct {
						Key string `xml:"Key"`
					} `xml:"Contents"`
				}
				must(xml.Unmarshal(list, &listing))
				count := 0
				for _, item := range listing.Contents {
					if !strings.HasSuffix(item.Key, ".parquet") {
						continue
					}
					parts := strings.Split(item.Key, "/")
					for i := range parts {
						parts[i] = url.PathEscape(parts[i])
					}
					rp, b, e := cli.signAndDo(ctx, "GET", "/"+view.Bucket+"/"+strings.Join(parts, "/"), nil, nil)
					must(e)
					if rp.StatusCode != 200 {
						t.Fatal(rp.Status)
					}
					r, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repStructuredParquetLimits())
					must(e)
					if r.NumRows != stats.RowsKept {
						t.Fatal("projected actual rows")
					}
					must(os.WriteFile(filepath.Join(out, fmt.Sprintf("%s-%d.parquet", caseDef.family, phase)), b, 0600))
					count++
				}
				if count != 1 {
					t.Fatal("one projected source", count)
				}
				must(s.ViewEnd(view.View, nil))
				vv, e := s.Verify(true)
				must(e)
				if !vv.OK() {
					t.Fatal(vv)
				}
				t.Logf("family=%s phase=%d predicate=%s newly_deleted=%d total_deleted=%d rows_kept=%d commit=%s exact=true", caseDef.family, phase, label, len(next), len(seen), stats.RowsKept, curr.Commitment)
			}
			// Check actual deduplicated union independent of map iteration.
			var all []int64
			for row := range seen {
				all = append(all, row)
			}
			slices.Sort(all)
			h := sha256.New()
			for _, i := range all {
				h.Write(binary.LittleEndian.AppendUint64(nil, uint64(i)))
			}
			t.Logf("family=%s union_sha=%x", caseDef.family, h.Sum(nil))
		})
	}
}
