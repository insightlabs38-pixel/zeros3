package main

import (
	"bytes"
	"context"
	"fmt"
	"math/rand/v2"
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
