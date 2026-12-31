package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// ---- a model that shares no code with the engine -----------------------------------------------

// df237Rec is a record of the model: the comments before it, its line with its terminator, and its interval.
type df237Rec struct {
	pre, line string
	contig    string
	beg, end  int64
}

type df237Model struct {
	preset  string
	header  string
	recs    []df237Rec
	trailer string
}

func (m *df237Model) bytes() []byte {
	var b strings.Builder
	b.WriteString(m.header)
	for _, r := range m.recs {
		b.WriteString(r.pre + r.line)
	}
	b.WriteString(m.trailer)
	return []byte(b.String())
}

// df237Interval is the model's reading of a line: tabix's rules, written again.
func df237Interval(preset, line string) (contig string, beg, end int64) {
	f := strings.Split(strings.TrimRight(line, "\r\n"), "\t")
	num := func(s string) int64 {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			panic(line)
		}
		return n
	}
	switch preset {
	case "bed":
		return f[0], num(f[1]), num(f[2])
	case "gff":
		return f[0], num(f[3]) - 1, num(f[4])
	case "vcf":
		beg = num(f[1]) - 1
		end = beg + int64(len(f[3]))
		for _, kv := range strings.Split(f[7], ";") {
			if v, ok := strings.CutPrefix(kv, "END="); ok {
				if e, err := strconv.ParseInt(v, 10, 64); err == nil && e > beg {
					end = e
				}
				break
			}
		}
		return f[0], beg, end
	}
	panic(preset)
}

func (m *df237Model) query(contig string, b, e int64) (out []string) {
	for _, r := range m.recs {
		if r.contig == contig && r.beg < e && r.end > b {
			out = append(out, r.line)
		}
	}
	return out
}

// normalize is what an import of the export sees: comments before the first record are the header's, and with no record the
// trailer is too.
func (m *df237Model) normalize() {
	if len(m.recs) == 0 {
		m.header, m.trailer = m.header+m.trailer, ""
	} else {
		m.header, m.recs[0].pre = m.header+m.recs[0].pre, ""
	}
}

// df237Differ says where two byte strings part.
func df237Differ(a, b []byte) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	lo := max(0, i-80)
	return fmt.Sprintf("%d and %d bytes, apart at %d:\n%q\n%q", len(a), len(b), i, a[lo:min(len(a), i+80)], b[lo:min(len(b), i+80)])
}

func (m *df237Model) contigs() (l []string) {
	for _, r := range m.recs {
		if !slices.Contains(l, r.contig) {
			l = append(l, r.contig)
		}
	}
	return l
}

// add puts a record after every record of its contig whose begin is not greater; a new contig goes last.
func (m *df237Model) add(r df237Rec) {
	at := len(m.recs)
	last := -1
	for i, x := range m.recs {
		if x.contig == r.contig {
			last = i
			if x.beg > r.beg {
				at = i
				break
			}
			at = i + 1
		}
	}
	if last < 0 {
		at = len(m.recs)
	}
	m.recs = slices.Insert(m.recs, at, r)
}

// df237Line makes a record line of a preset.
func df237Line(r *rand.Rand, preset, contig string, beg int64, long bool) (string, int64) {
	n := int64(1 + r.IntN(300))
	if long {
		n = int64(5000 + r.IntN(200000))
	}
	switch preset {
	case "bed":
		if r.IntN(15) == 0 {
			n = 0 // an empty interval: an insertion between two bases
		}
		return fmt.Sprintf("%s\t%d\t%d\tf%d\t%d\t%c\n", contig, beg, beg+n, r.IntN(1e6), r.IntN(1000), "+-"[r.IntN(2)]), beg + n
	case "gff":
		return fmt.Sprintf("%s\tsrc\t%s\t%d\t%d\t.\t%c\t.\tgene_id \"G%d\"; transcript_id \"T%d\";\n", contig, []string{"exon", "CDS", "gene"}[r.IntN(3)],
			beg+1, beg+max(n, 1), "+-"[r.IntN(2)], r.IntN(5000), r.IntN(9000)), beg + max(n, 1)
	default:
		ref := "ACGT"[:1+r.IntN(4)]
		info := fmt.Sprintf("AC=%d;AF=0.%d", r.IntN(100), r.IntN(1000))
		end := beg + int64(len(ref))
		if long || r.IntN(40) == 0 {
			e := beg + n
			if r.IntN(4) == 0 {
				e = beg - 5 // an END before POS, which htslib ignores
			} else {
				end = max(end, e)
			}
			info = fmt.Sprintf("SVTYPE=DEL;END=%d;%s", e, info)
			if e < beg {
				end = beg + int64(len(ref))
			}
		}
		return fmt.Sprintf("%s\t%d\trs%d\t%s\tA\t50\tPASS\t%s\n", contig, beg+1, r.IntN(1e7), ref, info), end
	}
}

// df237Fixture is a sorted file of a preset: header, records with comments among them, a trailer, line ends of both kinds.
func df237Fixture(r *rand.Rand, preset string, n int) *df237Model {
	m := &df237Model{preset: preset}
	switch preset {
	case "vcf":
		m.header = "##fileformat=VCFv4.2\n##contig=<ID=chr1,length=248956422>\n#CHROM\tPOS\tID\tREF\tALT\tQUAL\tFILTER\tINFO\n"
	case "gff":
		m.header = "##gff-version 3\n"
	default:
		m.header = "track name=fixture\n#chrom\tstart\tend\n"
	}
	contigs := []string{"chr1", "chr2", "chrX", "chrUn_KI270302v1", "chrM"}
	crlf := r.IntN(4) == 0
	for _, c := range contigs[:1+r.IntN(len(contigs))] {
		pos := int64(r.IntN(1000))
		k := 1 + r.IntN(n)
		for range k {
			if r.IntN(3) > 0 {
				pos += int64(r.IntN(400))
			}
			line, _ := df237Line(r, preset, c, pos, r.IntN(60) == 0)
			if crlf {
				line = strings.TrimSuffix(line, "\n") + "\r\n"
			}
			pre := ""
			if r.IntN(25) == 0 {
				pre = "###\n"
			}
			if r.IntN(60) == 0 {
				pre += "\n"
			}
			_, beg, end := df237Interval(preset, line)
			m.recs = append(m.recs, df237Rec{pre: pre, line: line, contig: c, beg: beg, end: end})
		}
	}
	if r.IntN(3) == 0 {
		m.trailer = "# end\n"
	} else if r.IntN(3) == 0 && len(m.recs) > 0 { // the last line has no terminator
		l := &m.recs[len(m.recs)-1]
		l.line = strings.TrimRight(l.line, "\r\n")
	}
	m.normalize()
	return m
}

// ---- helpers ----------------------------------------------------------------------------------

var df237Layouts = map[string]IntervalsLayout{"bed": {Preset: "bed"}, "gff": {Preset: "gff"}, "vcf": {Preset: "vcf"}}

func df237Import(t testing.TB, s *Store, tree string, preset string, data []byte, create bool) *IntervalsChanged {
	t.Helper()
	key := "in/" + newUUIDv7()
	if _, err := s.PutObject("lab", key, data, "", nil); err != nil {
		t.Fatal(err)
	}
	l := df237Layouts[preset]
	res, err := s.IntervalsChange(context.Background(), IntervalsChange{Version: intervalsAPI, Tree: tree, Create: create, Layout: &l, Source: &ComposeSource{Bucket: "lab", Key: key}})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	return res
}

func df237Export(t testing.TB, s *Store, tree string, gen uint64) []byte {
	t.Helper()
	var b bytes.Buffer
	if _, err := s.IntervalsExport(context.Background(), tree, gen, "", &b, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func df237Query(t testing.TB, s *Store, tree string, gen uint64, region string) ([]string, *IntervalsQueried) {
	t.Helper()
	var b bytes.Buffer
	res, err := s.IntervalsQuery(context.Background(), IntervalsQuery{Tree: tree, Generation: gen, Regions: []string{region}}, &b)
	if err != nil {
		t.Fatalf("query %s: %v", region, err)
	}
	var out []string
	for l := range strings.SplitAfterSeq(b.String(), "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out, res
}

func df237Queries(t *testing.T, s *Store, tree string, gen uint64, m *df237Model, r *rand.Rand, n int) {
	t.Helper()
	cs := append(m.contigs(), "chrNone")
	for range n {
		c := cs[r.IntN(len(cs))]
		b := int64(r.IntN(60000))
		e := b + int64(1+r.IntN(20000))
		region := fmt.Sprintf("%s:%d-%d", c, b+1, e)
		if r.IntN(10) == 0 {
			region, b, e = c, 0, 1<<62
		}
		got, _ := df237Query(t, s, tree, gen, region)
		want := m.query(c, b, e)
		for i := range want {
			if !strings.HasSuffix(want[i], "\n") {
				want[i] += "\n"
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("query %s: %d lines, the model has %d: %s", region, len(got), len(want), df237Differ([]byte(strings.Join(got, "")), []byte(strings.Join(want, ""))))
		}
	}
}

// ---- tests ------------------------------------------------------------------------------------

// TestDF237Model: imports of random sorted files in three layouts export their bytes exactly; queries give the lines the model
// gives; random changes are those of the model; each generation has the root of a fresh import of its export, and verifies.
func TestDF237Model(t *testing.T) {
	defer func(a, b int64, c int) { ivPageTarget, ivPageMaxBytes, ivPageMaxRecords = a, b, c }(ivPageTarget, ivPageMaxBytes, ivPageMaxRecords)
	ctx := context.Background()
	for seed := range uint64(9) {
		r := rand.New(rand.NewPCG(seed, 237))
		ivPageTarget, ivPageMaxBytes, ivPageMaxRecords = int64(256+r.IntN(4096)), int64(2048+r.IntN(1<<15)), 4+r.IntN(60)
		preset := []string{"bed", "gff", "vcf"}[seed%3]
		s := df163Open(t, t.TempDir())
		mustOK(t, s.CreateBucket("lab"))
		m := df237Fixture(r, preset, 400)
		tree := newUUIDv7()
		res := df237Import(t, s, tree, preset, m.bytes(), true)
		if res.Records != int64(len(m.recs)) {
			t.Fatalf("seed %d: %d records, the model has %d", seed, res.Records, len(m.recs))
		}
		if got := df237Export(t, s, tree, 0); !bytes.Equal(got, m.bytes()) {
			t.Fatalf("seed %d: the export is not the file", seed)
		}
		df237Queries(t, s, tree, 0, m, r, 60)
		for v := 2; v <= 7; v++ {
			c := IntervalsChange{Version: intervalsAPI, Tree: tree}
			// Lines to add: some in place, some on a new contig, some equal to records that are there.
			var add strings.Builder
			for range r.IntN(12) {
				cs := append(m.contigs(), "chrNew")
				ct := cs[r.IntN(len(cs))]
				line, _ := df237Line(r, preset, ct, int64(r.IntN(60000)), r.IntN(10) == 0)
				if len(m.recs) > 0 && r.IntN(8) == 0 {
					line = strings.TrimRight(m.recs[r.IntN(len(m.recs))].line, "\r\n") + "\n"
				}
				add.WriteString(line)
			}
			if add.Len() > 0 {
				c.Add = [][]byte{[]byte(add.String())}
			}
			if len(m.recs) > 0 {
				for range r.IntN(4) {
					c.Remove = append(c.Remove, strings.TrimRight(m.recs[r.IntN(len(m.recs))].line, "\r\n"))
				}
			}
			slices.Sort(c.Remove)
			c.Remove = slices.Compact(c.Remove)
			if r.IntN(3) == 0 && len(m.recs) > 0 {
				x := m.recs[r.IntN(len(m.recs))]
				c.RemoveIn = []string{fmt.Sprintf("%s:%d-%d", x.contig, x.beg+1, x.beg+int64(r.IntN(3000)))}
			}
			// The model.
			var adds []df237Rec
			for l := range strings.SplitAfterSeq(add.String(), "\n") {
				if l != "" {
					ct, beg, end := df237Interval(preset, l)
					adds = append(adds, df237Rec{line: l, contig: ct, beg: beg, end: end})
				}
			}
			order := m.contigs()
			for _, a := range adds {
				if !slices.Contains(order, a.contig) {
					order = append(order, a.contig)
				}
			}
			slices.SortStableFunc(adds, func(x, y df237Rec) int {
				if d := slices.Index(order, x.contig) - slices.Index(order, y.contig); d != 0 {
					return d
				}
				return int(min(max(x.beg-y.beg, -1), 1))
			})
			want := *m
			want.recs = slices.Clone(m.recs)
			for _, a := range adds {
				want.add(a)
			}
			for _, l := range c.Remove {
				i := slices.IndexFunc(want.recs, func(x df237Rec) bool { return strings.TrimRight(x.line, "\r\n") == l })
				want.recs = slices.Delete(want.recs, i, i+1)
			}
			for _, x := range c.RemoveIn {
				reg, err := parseIvRegion(x)
				mustOK(t, err)
				want.recs = slices.DeleteFunc(want.recs, func(y df237Rec) bool { return y.contig == reg.Contig && y.beg < reg.End && y.end > reg.Beg })
			}
			bad := false
			for i, x := range want.recs {
				bad = bad || !strings.HasSuffix(x.line, "\n") && (i < len(want.recs)-1 || want.trailer != "")
			}
			got, err := s.IntervalsChange(ctx, c)
			want.normalize()
			if bad {
				if err == nil || !strings.Contains(err.Error(), "without a line end") {
					t.Fatalf("seed %d v %d: a line without an end would not be last: %v", seed, v, err)
				}
				continue
			}
			if err != nil {
				t.Fatalf("seed %d v %d: %v", seed, v, err)
			}
			*m = want
			if got.Records != int64(len(m.recs)) {
				t.Fatalf("seed %d v %d: %d records, the model has %d", seed, v, got.Records, len(m.recs))
			}
			exp := df237Export(t, s, tree, 0)
			if !bytes.Equal(exp, m.bytes()) {
				t.Fatalf("seed %d v %d: the export is not the model's file: %s", seed, v, df237Differ(exp, m.bytes()))
			}
			fresh := df237Import(t, s, newUUIDv7(), preset, exp, true)
			if fresh.Root != got.Root || fresh.Pages != got.Pages {
				t.Fatalf("seed %d v %d: a change has root %s (%d pages), a fresh import of its export %s (%d)", seed, v, got.Root, got.Pages, fresh.Root, fresh.Pages)
			}
			if got.Pages > 8 && got.PagesWritten > got.Pages/2+len(adds)+len(c.Remove)+4 && len(c.RemoveIn) == 0 {
				t.Errorf("seed %d v %d: %d of %d pages written for %d lines", seed, v, got.PagesWritten, got.Pages, len(adds)+len(c.Remove))
			}
			ver, err := s.IntervalsVerify(ctx, tree, 0)
			mustOK(t, err)
			if !ver.OK {
				t.Fatalf("seed %d v %d: %v", seed, v, ver.Problems)
			}
			df237Queries(t, s, tree, 0, m, r, 30)
			if testing.Verbose() {
				t.Logf("seed %d v %d: %+v", seed, v, *got)
			}
		}
	}
}

// TestDF237Service: the operations on a server, and below an owner's address, where only the owner's roots and sources are found.
func TestDF237Service(t *testing.T) {
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	r := rand.New(rand.NewPCG(7, 237))
	m := df237Fixture(r, "gff", 300)
	for _, b := range []string{"mine", "other"} {
		mustOK(t, s.CreateBucket(b))
		_, err := s.PutObject(b, "genes.gff3", m.bytes(), "", nil)
		mustOK(t, err)
	}
	df184Do(t, s, OwnerRequest{Op: "create", Name: "team"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "team", Roots: []string{"bucket:mine"}})
	team := cfg
	team.Endpoint += zeros3OwnerPrefix + "team"
	call := func(cfg syncClientConfig, method, p string, q url.Values, body any, out any) (int, []byte) {
		t.Helper()
		var b []byte
		if body != nil {
			b = must2(json.Marshal(body))
		}
		resp, data, err := cfg.signAndDo(context.Background(), method, zeros3IntervalsPath+p+"?"+q.Encode(), b, nil)
		mustOK(t, err)
		if out != nil && resp.StatusCode == 200 {
			mustOK(t, json.Unmarshal(data, out))
		}
		return resp.StatusCode, data
	}
	gff := IntervalsLayout{Preset: "gff"}
	imp := func(cfg syncClientConfig, bucket string) (int, *IntervalsChanged) {
		var res IntervalsChanged
		code, _ := call(cfg, "POST", "", nil, IntervalsChange{Version: intervalsAPI, Tree: newUUIDv7(), Create: true, Layout: &gff, Source: &ComposeSource{Bucket: bucket, Key: "genes.gff3"}}, &res)
		return code, &res
	}
	code, all := imp(cfg, "other")
	if code != 200 || all.Status != "committed" || all.Records != int64(len(m.recs)) {
		t.Fatalf("import: %d %+v", code, all)
	}
	q := url.Values{"tree": {all.Tree}}
	code, exp := call(cfg, "GET", "/export", q, nil, nil)
	if code != 200 || !bytes.Equal(exp, m.bytes()) {
		t.Fatalf("export: %d", code)
	}
	x := m.recs[len(m.recs)/2]
	region := fmt.Sprintf("%s:%d-%d", x.contig, x.beg+1, x.beg+2000)
	qr := url.Values{"tree": {all.Tree}, "region": {region, "chrNone:1-10", x.contig}, "header": {"1"}}
	code, lines := call(cfg, "GET", "", qr, nil, nil)
	want := m.header + strings.Join(m.query(x.contig, x.beg, x.beg+2000), "") + strings.Join(m.query(x.contig, 0, 1<<62), "")
	if code != 200 || string(lines) != want {
		t.Fatalf("query: %d %s", code, df237Differ(lines, []byte(want)))
	}
	qr.Set("count", "1")
	var cnt IntervalsQueried
	if code, _ = call(cfg, "GET", "", qr, nil, &cnt); code != 200 || len(cnt.Regions) != 3 || cnt.Regions[1].Records != 0 || cnt.Records != int64(len(m.query(x.contig, x.beg, x.beg+2000))+len(m.query(x.contig, 0, 1<<62))) {
		t.Fatalf("count: %d %+v", code, cnt)
	}
	var ch IntervalsChanged
	code, data := call(cfg, "POST", "", nil, IntervalsChange{Version: intervalsAPI, Tree: all.Tree, Remove: []string{strings.TrimRight(x.line, "\r\n")}}, &ch)
	if code != 200 || ch.Removed != 1 || ch.Generation != 2 {
		t.Fatalf("change: %d %s", code, data)
	}
	var d IntervalsDiff
	if code, _ = call(cfg, "GET", "/diff", url.Values{"tree": {all.Tree}, "generation": {"1"}, "with_generation": {"2"}}, nil, &d); code != 200 || d.Removed != 1 || d.Added != 0 ||
		len(d.Lines) != 1 || d.Lines[0].Line != strings.TrimRight(x.line, "\r\n") {
		t.Fatalf("diff: %d %+v", code, d)
	}
	var v IntervalsVerified
	if code, _ = call(cfg, "GET", "/verify", q, nil, &v); code != 200 || !v.OK {
		t.Fatalf("verify: %d %+v", code, v)
	}
	var sh IntervalsShown
	if code, _ = call(cfg, "GET", "/show", q, nil, &sh); code != 200 || sh.Generation != 2 || sh.Records != int64(len(m.recs)-1) {
		t.Fatalf("show: %d %+v", code, sh)
	}

	// Below the owner's address: its own bucket, its new collection; nothing of the store's.
	code, own := imp(team, "mine")
	if code != 200 || own.Root != all.Root {
		t.Fatalf("an owner's import: %d %+v", code, own)
	}
	if o := s.ownerOf("tree", own.Tree); o == nil || o.rec.Name != "team" {
		t.Fatal("the collection made below the prefix is not the owner's")
	}
	if code, _ = call(team, "GET", "", url.Values{"tree": {own.Tree}, "region": {region}}, nil, nil); code != 200 {
		t.Fatalf("the owner's query: %d", code)
	}
	if code, _ = imp(team, "other"); code != 404 {
		t.Fatalf("an owner imports another's object: %d", code)
	}
	for _, p := range []string{"", "/export", "/show", "/verify"} {
		if code, _ = call(team, "GET", p, url.Values{"tree": {all.Tree}, "region": {region}}, nil, nil); code != 404 {
			t.Fatalf("an owner reads another's collection by %q: %d", p, code)
		}
	}
	if code, _ = call(team, "GET", "/diff", url.Values{"tree": {own.Tree}, "with": {all.Tree}, "with_generation": {"1"}}, nil, nil); code != 404 {
		t.Fatalf("an owner compares with another's collection: %d", code)
	}
	if code, _ = call(team, "POST", "", nil, IntervalsChange{Version: intervalsAPI, Tree: all.Tree, RemoveIn: []string{x.contig}}, nil); code != 404 {
		t.Fatalf("an owner changes another's collection: %d", code)
	}
	if code, _ = call(team, "POST", "", nil, IntervalsChange{Version: intervalsAPI, Tree: own.Tree, AddFrom: []ComposeSource{{Bucket: "other", Key: "genes.gff3"}}}, nil); code != 404 {
		t.Fatalf("an owner adds lines of another's object: %d", code)
	}
}

// TestDF237Refused: what a collection does not take, and that nothing of it is written.
func TestDF237Refused(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("lab"))
	ctx := context.Background()
	bed := IntervalsLayout{Preset: "bed"}
	try := func(l IntervalsLayout, data, want string) {
		t.Helper()
		key := newUUIDv7()
		_, err := s.PutObject("lab", key, []byte(data), "", nil)
		mustOK(t, err)
		tree := newUUIDv7()
		_, err = s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Create: true, Layout: &l, Source: &ComposeSource{Bucket: "lab", Key: key}})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%q: %v, want %q", data, err, want)
		}
		if s.treeExists(tree) {
			t.Fatalf("%q: a refused import made a tree", data)
		}
	}
	try(bed, "c1\t5\t9\nc1\t4\t9\n", "line 2: c1:4 begins before")
	try(bed, "c1\t5\t9\nc2\t1\t2\nc1\t7\t9\n", "line 3: the records of c1 are not one run")
	try(bed, "c1\t5\t4\n", "ends before it begins")
	try(bed, "c1\tx\t4\n", "is no number")
	try(bed, "c1\t-1\t4\n", "is no number")
	try(bed, "c1\t5\n", "no end")
	try(bed, "\t5\t6\n", "no sequence name")
	try(IntervalsLayout{Preset: "gff"}, "c1\ts\tg\t0\t9\t.\t+\t.\tx\n", "at least 1")
	try(IntervalsLayout{Preset: "vcf"}, "c1\t7\n", "no REF")
	try(IntervalsLayout{Preset: "tsv", Seq: 1, Begin: 1}, "c1\t1\n", "distinct columns")
	try(IntervalsLayout{Preset: "bam"}, "c1\t1\n", "none of bed")

	// A collection, and changes that are refused.
	key := newUUIDv7()
	_, err := s.PutObject("lab", key, []byte("#h\nc1\t5\t9\tA\nc1\t7\t9\tB\nc2\t1\t2\tC"), "", nil) // no line end at the end
	mustOK(t, err)
	tree := newUUIDv7()
	res, err := s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Create: true, Layout: &bed, Source: &ComposeSource{Bucket: "lab", Key: key}})
	mustOK(t, err)
	for _, c := range []struct {
		q    IntervalsChange
		want string
	}{
		{IntervalsChange{Remove: []string{"c1\t5\t9\tZ"}}, "no record"},
		{IntervalsChange{Remove: []string{"#h"}}, "is a comment"},
		{IntervalsChange{Remove: []string{"c9\t5\t9\tA"}}, "no record of c9"},
		{IntervalsChange{Header: ptr([]byte("c1\t1\t2\n"))}, "comment lines only"},
		{IntervalsChange{Add: [][]byte{[]byte("c3\t1\t2\n")}}, "without a line end can only be the last"},
		{IntervalsChange{Add: [][]byte{[]byte("c1\t1\t2\n# trailing\n")}}, "belong to no record"},
		{IntervalsChange{Layout: &bed}, "keeps the layout"},
		{IntervalsChange{Expect: 7}, "not 7"},
		{IntervalsChange{RemoveIn: []string{"c1:0-4"}}, "counted from 1"},
		{IntervalsChange{Source: &ComposeSource{Bucket: "lab", Key: key}, Remove: []string{"x"}}, "nothing else"},
	} {
		c.q.Version, c.q.Tree = intervalsAPI, tree
		if _, err := s.IntervalsChange(ctx, c.q); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: %v, want %q", c.q, err, c.want)
		}
	}
	if g := must2(s.FileTreeGenerations(tree)); len(g) != 1 {
		t.Fatalf("refused changes made generations: %v", g)
	}
	// What is allowed at the end: lines before the last one, and removing it.
	for _, c := range []IntervalsChange{{Add: [][]byte{[]byte("c1\t6\t7\tD\n")}}, {Remove: []string{"c2\t1\t2\tC"}}, {Add: [][]byte{[]byte("c3\t1\t2\tE")}}} {
		c.Version, c.Tree = intervalsAPI, tree
		_, err := s.IntervalsChange(ctx, c)
		mustOK(t, err)
	}
	if got := df237Export(t, s, tree, 0); string(got) != "#h\nc1\t5\t9\tA\nc1\t6\t7\tD\nc1\t7\t9\tB\nc3\t1\t2\tE\n" {
		t.Fatalf("%q", got)
	}
	if _, err := s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: newUUIDv7(), Add: [][]byte{[]byte("c1\t1\t2\n")}}); err == nil || !errors.Is(err, errNoSuchFileTree) {
		t.Fatalf("a change of no collection: %v", err)
	}
	plain := must2(s.FileTreeCreate())
	if _, err := s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: plain.Tree, Layout: &bed, Source: &ComposeSource{Bucket: "lab", Key: key}}); err == nil ||
		!strings.Contains(err.Error(), "is no interval collection") {
		t.Fatalf("an import into a tree of other files: %v", err)
	}
	if _, err := s.IntervalsQuery(ctx, IntervalsQuery{Tree: tree, Regions: []string{"c1:9-3"}}, io.Discard); err == nil {
		t.Fatal("a region that ends before it begins")
	}
	_ = res
}

// TestDF237Lasting: a collection holds its bytes when its source is deleted and collected, after a restart, through retention of
// older generations, and in a fresh store restored from bundles (a whole one, then the next as a difference) or from an archive.
func TestDF237Lasting(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s := df163Open(t, dir)
	mustOK(t, s.CreateBucket("lab"))
	r := rand.New(rand.NewPCG(3, 237))
	m := df237Fixture(r, "vcf", 4000)
	tree := newUUIDv7()
	_, err := s.PutObject("lab", "calls.vcf", m.bytes(), "", nil)
	mustOK(t, err)
	vcf := IntervalsLayout{Preset: "vcf"}
	must2(s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Create: true, Layout: &vcf, Source: &ComposeSource{Bucket: "lab", Key: "calls.vcf"}}))
	_, err = s.PutObject("lab", "more.vcf", []byte("chr1\t30001\trsX\tAC\tA\t.\t.\tEND=40000\nchrZ\t5\t.\tG\tT\t.\t.\t.\n"), "", nil)
	mustOK(t, err)
	exports, roots := map[uint64][]byte{}, map[uint64]string{}
	for g, c := range []IntervalsChange{
		{AddFrom: []ComposeSource{{Bucket: "lab", Key: "more.vcf"}}},
		{Remove: []string{strings.TrimRight(m.recs[3].line, "\r\n")}, RemoveIn: []string{"chr1:30010-30020"}},
	} {
		c.Version, c.Tree = intervalsAPI, tree
		res, err := s.IntervalsChange(ctx, c)
		mustOK(t, err)
		if res.Generation != uint64(g+2) {
			t.Fatalf("change %d made generation %d", g, res.Generation)
		}
	}
	for g := uint64(1); g <= 3; g++ {
		exports[g] = df237Export(t, s, tree, g)
		sh, err := s.IntervalsShow(tree, g, false)
		mustOK(t, err)
		roots[g] = sh.Root
	}
	check := func(s *Store, gens ...uint64) {
		t.Helper()
		for _, g := range gens {
			if got := df237Export(t, s, tree, g); !bytes.Equal(got, exports[g]) {
				t.Fatalf("generation %d: %s", g, df237Differ(got, exports[g]))
			}
			v, err := s.IntervalsVerify(ctx, tree, g)
			mustOK(t, err)
			if !v.OK || v.Root != roots[g] {
				t.Fatalf("generation %d: %+v", g, v)
			}
			if lines, _ := df237Query(t, s, tree, g, "chr1:30005-30006"); (g == 2) != slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, "rsX") }) {
				t.Fatalf("generation %d: %q", g, lines)
			}
		}
	}
	// The source objects go and are collected; the store restarts.
	mustOK(t, s.DeleteObject("lab", "more.vcf"))
	mustOK(t, s.DeleteObject("lab", "calls.vcf"))
	s = df184GC(t, s)
	check(s, 1, 2, 3)

	// Bundles: the first generation whole, the third as its difference to the first.
	var full, diff bytes.Buffer
	f1 := must2(s.FileTreeBundleExport(tree, 1, 0, &full))
	f3 := must2(s.FileTreeBundleExport(tree, 3, 1, &diff))
	if f3.BundleBytes*4 > f1.BundleBytes {
		t.Fatalf("the difference bundle has %d bytes, the whole %d", f3.BundleBytes, f1.BundleBytes)
	}
	o := df163Open(t, t.TempDir())
	must2(o.FileTreeBundleImport(bytes.NewReader(full.Bytes()), false))
	must2(o.FileTreeBundleImport(bytes.NewReader(diff.Bytes()), false))
	check(o, 1, 3)

	// Retention keeps the head; the older generations are gone, the head reads as before.
	must2(s.FileTreeRetain(tree, 1))
	s = df184GC(t, s)
	check(s, 3)
	if _, err := s.ivOpen(tree, 1); err == nil {
		t.Fatal("a deleted generation is read")
	}

	// An archive of the head, imported into a fresh store.
	mustOK(t, s.Close())
	out := t.TempDir() + "/iv.zs3a"
	_, err = createArchive(dir, nil, nil, false, []archiveRoot{{Kind: "tree", ID: tree, Generation: 3}}, nil, out, archGzip)
	mustOK(t, err)
	fresh := t.TempDir() + "/fresh"
	_, err = importArchiveFiles(fresh, []string{out}, nil)
	mustOK(t, err)
	check(OpenStoreT(t, fresh), 3)
}

// TestDF237Race: queries of fixed generations while changes commit, and the cache of heads that they share.
func TestDF237Race(t *testing.T) {
	ctx := context.Background()
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("lab"))
	r := rand.New(rand.NewPCG(5, 237))
	m := df237Fixture(r, "bed", 500)
	tree := newUUIDv7()
	df237Import(t, s, tree, "bed", m.bytes(), true)
	want := string(df237Export(t, s, tree, 1))
	done := make(chan error, 4)
	for w := range 4 {
		go func() {
			var err error
			for i := 0; i < 40 && err == nil; i++ {
				var b bytes.Buffer
				if _, err = s.IntervalsExport(ctx, tree, 1, "", &b, nil); err == nil && b.String() != want {
					err = fmt.Errorf("worker %d: generation 1 changed", w)
				}
				if err == nil {
					_, err = s.IntervalsQuery(ctx, IntervalsQuery{Tree: tree, Regions: []string{"chr1:1-5000"}}, io.Discard)
				}
			}
			done <- err
		}()
	}
	for i := range 20 {
		_, err := s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Add: [][]byte{fmt.Appendf(nil, "chr1\t%d\t%d\tadd%d\n", 100*i, 100*i+50, i)}})
		mustOK(t, err)
	}
	for range 4 {
		mustOK(t, <-done)
	}
}

// FuzzDF237Import: any bytes are refused or imported as a collection that exports them exactly and verifies.
func FuzzDF237Import(f *testing.F) {
	f.Add([]byte("#h\nc1\t5\t9\tA\n\nc1\t7\t9\tB\n# x\nc2\t1\t2\tC"), uint8(0))
	f.Add([]byte("##fileformat=VCFv4.2\nc1\t5\t.\tACG\tA\t.\t.\tEND=99;X\n"), uint8(2))
	f.Add([]byte("c1\ts\tg\t3\t9\t.\t+\t.\tx\r\n###\r\nc1\ts\tg\t4\t4\t.\t+\t.\tx\r\n"), uint8(1))
	s := OpenStoreT(&testing.T{}, f.TempDir())
	if err := s.CreateBucket("fz"); err != nil {
		f.Fatal(err)
	}
	ctx := context.Background()
	f.Fuzz(func(t *testing.T, data []byte, which uint8) {
		l := []IntervalsLayout{{Preset: "bed"}, {Preset: "gff"}, {Preset: "vcf"}, {Preset: "tsv", Seq: 2, Begin: 1, End: 3, Zero: true}}[which%4]
		key := newUUIDv7()
		if _, err := s.PutObject("fz", key, data, "", nil); err != nil {
			t.Fatal(err)
		}
		tree := newUUIDv7()
		res, err := s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Create: true, Layout: &l, Source: &ComposeSource{Bucket: "fz", Key: key}})
		if err != nil {
			if !errors.Is(err, errVolumeArgument) {
				t.Fatalf("not refused as an argument: %v", err)
			}
			return
		}
		var b bytes.Buffer
		if _, err := s.IntervalsExport(ctx, tree, 0, "", &b, nil); err != nil || !bytes.Equal(b.Bytes(), data) {
			t.Fatalf("export: %v", err)
		}
		v, err := s.IntervalsVerify(ctx, tree, 0)
		if err != nil || !v.OK || v.Records != res.Records {
			t.Fatalf("verify: %+v %v", v, err)
		}
	})
}

// TestDF237ExportBreaksOff: an export is streamed, so an error found after bytes went out must break the answer off; it must
// never end cleanly with other bytes (an error added to a 200 answer). A byte of the stored pack is changed at a few offsets in turn.
func TestDF237ExportBreaksOff(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("lab"))
	m := df237Fixture(rand.New(rand.NewPCG(11, 237)), "gff", 30000)
	data := m.bytes()
	_, err := s.PutObject("lab", "genes.gff3", data, "", nil)
	mustOK(t, err)
	tree := newUUIDv7()
	gff := IntervalsLayout{Preset: "gff"}
	must2(s.IntervalsChange(context.Background(), IntervalsChange{Version: intervalsAPI, Tree: tree, Create: true, Layout: &gff, Source: &ComposeSource{Bucket: "lab", Key: "genes.gff3"}}))
	packs, err := filepath.Glob(filepath.Join(dir, "packs", "*.pack"))
	mustOK(t, err)
	if len(packs) != 1 {
		t.Fatalf("%d packs", len(packs))
	}
	f, err := os.OpenFile(packs[0], os.O_RDWR, 0)
	mustOK(t, err)
	defer f.Close()
	fi, err := f.Stat()
	mustOK(t, err)
	broken, refused := 0, 0
	for _, frac := range []float64{0.5, 0.75, 0.95} {
		at := int64(frac * float64(fi.Size()))
		var b [1]byte
		must2(f.ReadAt(b[:], at))
		must2(f.WriteAt([]byte{b[0] ^ 0x5a}, at))
		resp, err := cfg.signAndDoStream(context.Background(), "GET", zeros3IntervalsPath+"/export?"+url.Values{"tree": {tree}}.Encode(), nil, nil)
		mustOK(t, err)
		got, rerr := io.ReadAll(resp.Body)
		resp.Body.Close()
		switch {
		case resp.StatusCode != 200:
			refused++
		case rerr != nil:
			broken++
		case !bytes.Equal(got, data):
			t.Fatalf("a byte changed at %d of the pack: a complete 200 answer of other bytes: %s", at, df237Differ(got, data))
		}
		must2(f.WriteAt(b[:], at))
	}
	t.Logf("%d answers refused, %d broken off", refused, broken)
	if broken == 0 {
		t.Fatal("no changed byte broke an answer off: the case is not exercised")
	}
}
