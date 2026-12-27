package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

// =============================================================================
// 16zj10. Interval collections: records on coordinates as generations of a file tree (`zeros3 intervals`, DF237)
//
// Annotations and variant calls are text files of records that name a stretch of a sequence: BED, GFF3 and GTF, VCF, and other
// tab-separated layouts. Readers want the records that overlap a region, the same ones that tabix gives for a sorted file, and
// releases of a catalog differ in a few records out of millions. The store kept such a file as bytes only: a region was a GET
// of the whole object, or of a bgzip copy and its tabix index kept beside it, which any change rewrote.
//
// Root. A collection is a file tree (section 16za), and a generation of it one generation of the tree:
//
//	intervals.json     head: the layout, contigs, header and trailer, the pages in order, the items
//	data/<SHA-256>     items: the imported file byte for byte, taken by reference, and files of lines that changes added
//
// So retention, transfer, captures, owners, archives and collection need nothing new; no store feature, root kind or record is new.
//
// Records. A line is a comment if it is empty or begins with the layout's meta string (and, in BED, with "track" or "browser").
// The comments before the first record are the header, those after the last one the trailer, and any other comment belongs to the
// record after it. Coordinates are tabix's: a record covers [begin, end) counted from 0. BED gives both; GFF and GTF columns 4 and 5,
// from 1, both ends inside; VCF POS and, as htslib takes it, END of INFO if it is past POS-1, or else POS-1 plus the length of REF;
// tsv the columns that the layout names. A record overlaps a query [b, e) if begin < e and end > b, literally: an empty record
// overlaps only a query that holds it strictly inside, as with tabix. Records are sorted: a contig's records are one run, in
// order of their first appearance, and begins do not go down within it. An unsorted file is refused with its first offending line.
//
// Pages. Records follow each other in pages. A page ends at the end of a contig, after a record whose line (with its terminator)
// hashed by FNV-1a 64, modulo ivPageTarget, is below its length, or once it holds ivPageMaxRecords records or ivPageMaxBytes bytes.
// A page is described in the head by its contig, the begin of its first and last records, the largest end, its records, bytes and
// SHA-256, and the runs of items that its bytes are, in order. A query reads only the pages of the contig whose first begin is before
// the query's end and whose largest end is past its begin, and checks each line. Since an end depends on nothing before the last one,
// a change rewrites the pages that it falls in, and the following ones only until an end of the new pages is an end of the old.
//
// The root of a generation is the SHA-256 of
//
//	"zeros3-intervals 1\n" "layout " JSON "\n" "header " SHA-256 " " bytes "\n", for each contig "contig " length ":" name "\n",
//	for each page "page " contig first last max_end records bytes SHA-256 "\n", then "trailer " SHA-256 " " bytes "\n"
//
// The pages are a function of the bytes that the generation exports, so the root is too: a generation that changes made has the root
// of a fresh import of its own export (code/verify.py computes it without this program). Runs are layout and not in the root.
//
// Changes add lines (inline, or a file of another root taken by reference), remove lines given exactly or every record overlapping
// a region, and may replace the header. An added record goes after every record of its contig whose begin is not greater, a comment
// goes with the record that it precedes, and the bytes of removed records stay in their items until no run names them.
//
//	POST /_zeros3/v1/intervals                                     IntervalsChange: import (source) or changes of the head
//	GET  /_zeros3/v1/intervals?tree=[&generation=]&region=R...[&header=1][&count=1]   the lines that overlap, region by region
//	GET  /_zeros3/v1/intervals/export | show | verify | diff?tree=[&generation=]...
//
// Prior art: tabix (htslib's index of a bgzip file: bins and a linear index of 16 kb windows, read by ranges); htsget (a server that
// answers a region with ranges of such files); GA4GH refget names sequences by digests (not used: contigs are named as the file
// names them); Parquet tables with sorted begins, whose row-group bounds cannot exclude long features. Not done: unsorted input,
// GFF3's ##FASTA part, compressed input (decompress it first), BAM/CRAM, and a tabix index of an export.
// =============================================================================

const (
	zeros3IntervalsPath = "/_zeros3/v1/intervals"
	intervalsAPI        = 1
	ivFormat            = "zeros3-intervals"
	ivHead              = "intervals.json"
	ivData              = "data/"
	ivRootV             = "zeros3-intervals 1\n"
	ivLineMax           = 64 << 20  // bytes of one line, and of the comments before one record
	ivInlineMax         = 16 << 20  // bytes of lines in one request
	ivAddMax            = 256 << 20 // bytes of lines that one change adds
	ivRegionsMax        = 4096
	ivRemoveMax         = 1 << 20 // lines one change removes by their text
)

// Bounds; variables so that tests can move them.
var (
	ivPageTarget     = int64(64 << 10) // a page ends after a line whose hash modulo this is below its length
	ivPageMaxBytes   = int64(1 << 20)
	ivPageMaxRecords = 8192
)

var errNoSuchIntervals = fmt.Errorf("%w: no such interval collection", errNoSuchFileTree)

func ivErr(format string, a ...any) error {
	return fmt.Errorf("%w: intervals: "+format, append([]any{errVolumeArgument}, a...)...)
}

// IntervalsLayout says where a line names its interval.
type IntervalsLayout struct {
	Preset string `json:"preset"`               // bed, gff (GFF3 and GTF), vcf or tsv
	Seq    int    `json:"seq,omitempty"`        // tsv: columns, counted from 1
	Begin  int    `json:"begin,omitempty"`      //
	End    int    `json:"end,omitempty"`        // 0: the record covers one position
	Zero   bool   `json:"zero_based,omitempty"` // tsv: begin counts from 0 and end is outside, as in BED
	Meta   string `json:"meta"`                 // a line that begins with this is a comment
}

func (l *IntervalsLayout) check() error {
	l.Meta = cmp.Or(l.Meta, "#")
	switch l.Preset {
	case "bed", "gff", "vcf":
		if l.Seq != 0 || l.Begin != 0 || l.End != 0 || l.Zero {
			return ivErr("the preset %s names its own columns", l.Preset)
		}
	case "tsv":
		if l.Seq < 1 || l.Begin < 1 || l.End < 0 || l.Seq > 64 || l.Begin > 64 || l.End > 64 || l.Seq == l.Begin || l.End == l.Seq || l.End == l.Begin {
			return ivErr("a tsv layout names distinct columns of 1 to 64 for seq and begin, and maybe end")
		}
	default:
		return ivErr("layout %q is none of bed, gff, vcf and tsv", l.Preset)
	}
	if len(l.Meta) > 16 || strings.ContainsAny(l.Meta, "\t\r\n") {
		return ivErr("meta is up to 16 bytes, without tabs or line ends")
	}
	return nil
}

// parseIntervalsLayout reads bed, gff, gtf, gff3, vcf, or tsv:SEQ,BEGIN[,END][,0].
func parseIntervalsLayout(x string) (l IntervalsLayout, err error) {
	switch x {
	case "bed", "gff", "vcf":
		l.Preset = x
	case "gtf", "gff3":
		l.Preset = "gff"
	default:
		rest, ok := strings.CutPrefix(x, "tsv:")
		if !ok {
			return l, ivErr("layout %q is none of bed, gff, gtf, vcf and tsv:SEQ,BEGIN[,END][,0]", x)
		}
		l.Preset = "tsv"
		f := strings.Split(rest, ",")
		if n := len(f); n > 1 && f[n-1] == "0" && n > 2 {
			l.Zero, f = true, f[:n-1]
		}
		if len(f) < 2 || len(f) > 3 {
			return l, ivErr("tsv:SEQ,BEGIN[,END][,0]")
		}
		var c [3]int
		for i, s := range f {
			if c[i], err = strconv.Atoi(s); err != nil {
				return l, ivErr("tsv:SEQ,BEGIN[,END][,0]")
			}
		}
		l.Seq, l.Begin, l.End = c[0], c[1], c[2]
	}
	return l, l.check()
}

// cols returns the 1-based columns of seq, begin and end (0: none) and whether they count from 0.
func (l *IntervalsLayout) cols() (seq, beg, end int, zero bool) {
	switch l.Preset {
	case "bed":
		return 1, 2, 3, true
	case "gff":
		return 1, 4, 5, false
	case "vcf":
		return 1, 2, 0, false
	}
	return l.Seq, l.Begin, l.End, l.Zero
}

// comment says whether a line (without its terminator) is no record.
func (l *IntervalsLayout) comment(b []byte) bool {
	if len(b) == 0 || bytes.HasPrefix(b, []byte(l.Meta)) {
		return true
	}
	return l.Preset == "bed" && (bytes.HasPrefix(b, []byte("track")) || bytes.HasPrefix(b, []byte("browser")))
}

// ivField returns the 1-based column k of a line split by tabs.
func ivField(b []byte, k int) ([]byte, bool) {
	for i := 1; i < k; i++ {
		j := bytes.IndexByte(b, '\t')
		if j < 0 {
			return nil, false
		}
		b = b[j+1:]
	}
	if j := bytes.IndexByte(b, '\t'); j >= 0 {
		b = b[:j]
	}
	return b, true
}

// ivNum reads a decimal number of at most 15 digits.
func ivNum(b []byte) (int64, bool) {
	if len(b) == 0 || len(b) > 15 {
		return 0, false
	}
	var n int64
	for _, c := range b {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	return n, true
}

// parse finds a record's contig and interval in a line without its terminator.
func (l *IntervalsLayout) parse(b []byte) (contig []byte, beg, end int64, err error) {
	sc, bc, ec, zero := l.cols()
	contig, ok := ivField(b, sc)
	if !ok || len(contig) == 0 {
		return nil, 0, 0, errors.New("no sequence name")
	}
	f, ok := ivField(b, bc)
	if !ok {
		return nil, 0, 0, errors.New("no begin")
	}
	if beg, ok = ivNum(f); !ok {
		return nil, 0, 0, fmt.Errorf("begin %q is no number", f)
	}
	if !zero {
		if beg < 1 {
			return nil, 0, 0, errors.New("a position counted from 1 is at least 1")
		}
		beg--
	}
	switch {
	case l.Preset == "vcf":
		ref, ok := ivField(b, 4)
		if !ok {
			return nil, 0, 0, errors.New("no REF")
		}
		end = beg + int64(len(ref))
		if info, ok := ivField(b, 8); ok {
			for kv := range bytes.SplitSeq(info, []byte(";")) {
				if v, ok := bytes.CutPrefix(kv, []byte("END=")); ok {
					if e, ok := ivNum(v); ok && e > beg { // htslib ignores an END that is not past POS-1
						end = e
					}
					break
				}
			}
		}
	case ec == 0:
		end = beg + 1
	default:
		f, ok := ivField(b, ec)
		if !ok {
			return nil, 0, 0, errors.New("no end")
		}
		if end, ok = ivNum(f); !ok {
			return nil, 0, 0, fmt.Errorf("end %q is no number", f)
		}
		if end < beg {
			return nil, 0, 0, errors.New("it ends before it begins")
		}
	}
	return contig, beg, end, nil
}

// ivLine strips a line's terminator.
func ivLine(b []byte) []byte {
	b = bytes.TrimSuffix(b, []byte("\n"))
	return bytes.TrimSuffix(b, []byte("\r"))
}

// ivEnds says whether a page ends after a line (with its terminator).
func ivEnds(line []byte) bool {
	h := uint64(14695981039346656037)
	for _, c := range line {
		h = (h ^ uint64(c)) * 1099511628211
	}
	return h%uint64(ivPageTarget) < uint64(len(line))
}

// ---- generations ------------------------------------------------------------------------

// IntervalsRun is a range of an item: its index in the head's items, offset and length.
type IntervalsRun [3]int64

// IntervalsBlock is bytes of the export: what they hash to, and where they lie.
type IntervalsBlock struct {
	SHA256 string         `json:"sha256"`
	Bytes  int64          `json:"bytes"`
	Runs   []IntervalsRun `json:"runs"`
}

// IntervalsPage is one page as the head lists it.
type IntervalsPage struct {
	Contig  int   `json:"contig"`
	First   int64 `json:"first"`   // begin of its first record
	Last    int64 `json:"last"`    // and of its last
	MaxEnd  int64 `json:"max_end"` // the largest end
	Records int   `json:"records"`
	IntervalsBlock
}

// IntervalsContig is a sequence the records name, in their order.
type IntervalsContig struct {
	Name    string `json:"name"`
	Length  int64  `json:"length,omitempty"` // as a VCF header declares it
	Records int64  `json:"records"`
	Page    int    `json:"page"` // its first page
	Pages   int    `json:"pages"`
}

// IntervalsItem is a file of the generation's data/.
type IntervalsItem struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// IntervalsRef names a generation of a collection and what it is to another.
type IntervalsRef struct {
	Tree       string `json:"tree"`
	Generation uint64 `json:"generation"`
	Root       string `json:"root,omitempty"`
	Relation   string `json:"relation,omitempty"` // base, or declared
}

// IntervalsHeadFile is intervals.json.
type IntervalsHeadFile struct {
	Format     string            `json:"format"`
	Version    int               `json:"version"`
	Root       string            `json:"root"`
	Layout     IntervalsLayout   `json:"layout"`
	Records    int64             `json:"records"`
	Bytes      int64             `json:"bytes"`              // of the export
	Open       bool              `json:"open_end,omitempty"` // its last line has no terminator
	Contigs    []IntervalsContig `json:"contigs"`
	Header     IntervalsBlock    `json:"header"`
	Trailer    IntervalsBlock    `json:"trailer"`
	Pages      []IntervalsPage   `json:"pages"`
	Items      []IntervalsItem   `json:"items"`
	Source     *ComposeSource    `json:"source,omitempty"` // of the import
	Parents    []IntervalsRef    `json:"parents,omitempty"`
	Derivation map[string]string `json:"derivation,omitempty"`
}

func ivRoot(h *IntervalsHeadFile) string {
	x := sha256.New()
	lj, _ := json.Marshal(&h.Layout)
	fmt.Fprintf(x, "%slayout %s\nheader %s %d\n", ivRootV, lj, h.Header.SHA256, h.Header.Bytes)
	for _, c := range h.Contigs {
		fmt.Fprintf(x, "contig %d:%s\n", len(c.Name), c.Name)
	}
	for _, p := range h.Pages {
		fmt.Fprintf(x, "page %d %d %d %d %d %d %s\n", p.Contig, p.First, p.Last, p.MaxEnd, p.Records, p.Bytes, p.SHA256)
	}
	fmt.Fprintf(x, "trailer %s %d\n", h.Trailer.SHA256, h.Trailer.Bytes)
	return hex.EncodeToString(x.Sum(nil))
}

var ivEmptySHA = hex.EncodeToString(func() []byte { s := sha256.Sum256(nil); return s[:] }())

// ivAppend adds a run, joined to the last one where it continues it.
func ivAppend(l []IntervalsRun, r IntervalsRun) []IntervalsRun {
	if r[2] == 0 {
		return l
	}
	if n := len(l); n > 0 && l[n-1][0] == r[0] && l[n-1][1]+l[n-1][2] == r[1] {
		l[n-1][2] += r[2]
		return l
	}
	return append(l, r)
}

// ivSlice returns the runs of bytes [a, b) of what runs are, in order.
func ivSlice(runs []IntervalsRun, a, b int64) (out []IntervalsRun) {
	at := int64(0)
	for _, r := range runs {
		lo, hi := max(a, at), min(b, at+r[2])
		if lo < hi {
			out = ivAppend(out, IntervalsRun{r[0], r[1] + lo - at, hi - lo})
		}
		if at += r[2]; at >= b {
			break
		}
	}
	return out
}

// ---- the cutter: records into pages ------------------------------------------------------

// ivRec is a record with the comments before it: its bytes, and where they lie.
type ivRec struct {
	contig   int
	beg, end int64
	data     []byte // comments and the line, with its terminator; only while it is cut
	line     int    // where the line begins in data
	runs     []IntervalsRun
}

type ivCutter struct {
	pages  []IntervalsPage
	cur    IntervalsPage
	h      hash.Hash
	open   bool // a page is begun
	noNL   bool // the last record has no terminator
	before *ivRec
}

func (c *ivCutter) add(r *ivRec) error {
	if c.noNL {
		return ivErr("a line without a line end can only be the last one")
	}
	if c.open && r.contig != c.cur.Contig {
		c.cut()
	}
	if !c.open {
		c.cur, c.open = IntervalsPage{Contig: r.contig, First: r.beg}, true
		c.h = sha256.New()
	}
	p := &c.cur
	p.Last, p.MaxEnd, p.Records, p.Bytes = r.beg, max(p.MaxEnd, r.end), p.Records+1, p.Bytes+int64(len(r.data))
	for _, x := range r.runs {
		p.Runs = ivAppend(p.Runs, x)
	}
	c.h.Write(r.data)
	c.noNL = !bytes.HasSuffix(r.data, []byte("\n"))
	if ivEnds(r.data[r.line:]) || p.Records >= ivPageMaxRecords || p.Bytes >= ivPageMaxBytes {
		c.cut()
	}
	return nil
}

func (c *ivCutter) cut() {
	if c.open {
		c.cur.SHA256 = hex.EncodeToString(c.h.Sum(nil))
		c.pages = append(c.pages, c.cur)
		c.open = false
	}
}

// ---- reading a source ---------------------------------------------------------------------

// ivScanner reads a sorted file of one item: its header, records and trailer.
type ivScanner struct {
	l       *IntervalsLayout
	item    int64
	contigs *ivContigs
	header  bool // comments at the beginning are the header
	sorted  bool // records must be in order (an import), or may come in any order (lines to add)

	hdr      []IntervalsRun
	hdrHash  hash.Hash
	pending  []byte // comments since the last record
	pendAt   int64
	trailer  []IntervalsRun
	trailerB []byte
	lastC    int
	lastBeg  int64
	lines    int64
	lengths  map[string]int64 // of contigs, from a VCF header
}

// ivContigs numbers contig names in order of appearance.
type ivContigs struct {
	names []string
	idx   map[string]int
	done  map[int]bool // contigs whose run of records ended (an import)
}

func newIvContigs(l []IntervalsContig) *ivContigs {
	c := &ivContigs{idx: map[string]int{}, done: map[int]bool{}}
	for _, x := range l {
		c.add(x.Name)
	}
	return c
}

func (c *ivContigs) add(name string) int {
	if i, ok := c.idx[name]; ok {
		return i
	}
	c.idx[name] = len(c.names)
	c.names = append(c.names, name)
	return len(c.names) - 1
}

// scan reads r, calling rec for each record in its order.
func (sc *ivScanner) scan(r io.Reader, rec func(*ivRec) error) error {
	br := bufio.NewReaderSize(r, 1<<20)
	var off int64
	var long []byte
	sc.lastC = -1
	sc.hdrHash = sha256.New()
	for {
		b, err := br.ReadSlice('\n')
		if err == bufio.ErrBufferFull || long != nil && len(b) > 0 {
			long = append(long, b...)
			if int64(len(long)) > ivLineMax {
				return ivErr("line %d is longer than %d bytes", sc.lines+1, ivLineMax)
			}
			if err == bufio.ErrBufferFull {
				continue
			}
			b = long
		}
		if len(b) == 0 && err == io.EOF {
			break
		}
		if err != nil && err != io.EOF {
			return err
		}
		sc.lines++
		at := off
		off += int64(len(b))
		line := ivLine(b)
		switch {
		case sc.l.comment(line) && sc.header:
			sc.hdr = ivAppend(sc.hdr, IntervalsRun{sc.item, at, int64(len(b))})
			sc.hdrHash.Write(b)
			sc.headerLine(line)
		case sc.l.comment(line):
			if sc.pending == nil {
				sc.pendAt = at
			}
			if sc.pending = append(sc.pending, b...); len(sc.pending) > ivLineMax {
				return ivErr("more than %d bytes of comments follow line %d", ivLineMax, sc.lines)
			}
		default:
			sc.header = false
			name, beg, end, perr := sc.l.parse(line)
			if perr == nil && !utf8.Valid(name) {
				perr = errors.New("the sequence name is not UTF-8")
			}
			if perr != nil {
				return ivErr("line %d: %v", sc.lines, perr)
			}
			ci, seen := sc.contigs.idx[string(name)]
			if !seen {
				ci = sc.contigs.add(string(name))
			}
			if sc.sorted {
				switch {
				case ci != sc.lastC && sc.contigs.done[ci]:
					return ivErr("line %d: the records of %s are not one run; sort the file (as for tabix: sort -k1,1 -k2,2n)", sc.lines, name)
				case ci == sc.lastC && beg < sc.lastBeg:
					return ivErr("line %d: %s:%d begins before the record above it; sort the file", sc.lines, name, beg)
				}
				if ci != sc.lastC && sc.lastC >= 0 {
					sc.contigs.done[sc.lastC] = true
				}
			}
			sc.lastC, sc.lastBeg = ci, beg
			x := &ivRec{contig: ci, beg: beg, end: end}
			start := at
			if sc.pending != nil {
				x.data, x.line, start = append(sc.pending, b...), len(sc.pending), sc.pendAt
				sc.pending = nil
			} else {
				x.data = b
			}
			x.runs = []IntervalsRun{{sc.item, start, off - start}}
			if err := rec(x); err != nil {
				return err
			}
		}
		long = nil
		if err == io.EOF {
			break
		}
	}
	if sc.pending != nil {
		sc.trailer, sc.trailerB = []IntervalsRun{{sc.item, sc.pendAt, int64(len(sc.pending))}}, sc.pending
	}
	return nil
}

// headerLine takes the length of a contig from a VCF header.
func (sc *ivScanner) headerLine(b []byte) {
	rest, ok := bytes.CutPrefix(b, []byte("##contig=<"))
	if !ok || sc.l.Preset != "vcf" {
		return
	}
	rest = bytes.TrimSuffix(rest, []byte(">"))
	var id string
	var n int64 = -1
	for kv := range bytes.SplitSeq(rest, []byte(",")) {
		k, v, _ := bytes.Cut(kv, []byte("="))
		switch string(k) {
		case "ID":
			id = string(v)
		case "length":
			if x, ok := ivNum(v); ok {
				n = x
			}
		}
	}
	if id != "" && n >= 0 {
		if sc.lengths == nil {
			sc.lengths = map[string]int64{}
		}
		sc.lengths[id] = n
	}
}

// ---- an open generation ---------------------------------------------------------------------

type ivGen struct {
	s     *Store
	rd    *FileTreeReader
	root  *FileTreeRoot
	head  IntervalsHeadFile
	raw   []byte
	names map[string]int
	mu    sync.Mutex
	files map[int]*FileTreeFileReader
}

func (g *ivGen) close() {
	if g != nil {
		g.rd.Close()
	}
}

// ivHeads keeps parsed heads by the commitment of their generation.
var ivHeads struct {
	sync.Mutex
	m     map[[32]byte]*IntervalsHeadFile
	order [][32]byte
}

func (s *Store) ivOpen(tree string, gen uint64) (*ivGen, error) {
	rd, err := s.FileTreeOpenReader(tree, gen)
	if err != nil {
		return nil, err
	}
	g := &ivGen{s: s, rd: rd, root: rd.root, files: map[int]*FileTreeFileReader{}}
	ivHeads.Lock()
	h := ivHeads.m[g.root.commit]
	ivHeads.Unlock()
	if h != nil {
		g.head = *h
	} else {
		if g.raw, err = treeReadAll(rd, ivHead, 256<<20); errors.Is(err, fs.ErrNotExist) {
			err = fmt.Errorf("%w: %s@%d has no %s", errNoSuchIntervals, tree, rd.root.Gen, ivHead)
		}
		if err == nil {
			err = json.Unmarshal(g.raw, &g.head)
		}
		if err == nil && (g.head.Format != ivFormat || g.head.Version != 1) {
			err = fmt.Errorf("%w: %s@%d: %s is no interval collection of version 1", errVolumeConflict, tree, rd.root.Gen, ivHead)
		}
		if err == nil {
			err = g.head.check()
		}
		if err != nil {
			rd.Close()
			return nil, err
		}
		ivHeads.Lock()
		if ivHeads.m == nil {
			ivHeads.m = map[[32]byte]*IntervalsHeadFile{}
		}
		if len(ivHeads.order) >= 32 {
			delete(ivHeads.m, ivHeads.order[0])
			ivHeads.order = ivHeads.order[1:]
		}
		hc := g.head
		ivHeads.m[g.root.commit], ivHeads.order = &hc, append(ivHeads.order, g.root.commit)
		ivHeads.Unlock()
	}
	g.names = map[string]int{}
	for i, c := range g.head.Contigs {
		g.names[c.Name] = i
	}
	return g, nil
}

// check proves that the head is consistent in itself: its root, pages, contigs and runs.
func (h *IntervalsHeadFile) check() error {
	bad := func(why string, a ...any) error {
		return fmt.Errorf("%w: intervals.json: "+why, append([]any{errVolumeConflict}, a...)...)
	}
	if err := h.Layout.check(); err != nil {
		return bad("%v", err)
	}
	if ivRoot(h) != h.Root {
		return bad("its pages do not give its root")
	}
	runs := func(b *IntervalsBlock) error {
		var n int64
		for _, r := range b.Runs {
			if r[0] < 0 || r[0] >= int64(len(h.Items)) || r[1] < 0 || r[2] <= 0 || r[1]+r[2] > h.Items[r[0]].Size {
				return bad("a run is outside its item")
			}
			n += r[2]
		}
		if n != b.Bytes {
			return bad("runs of %d bytes are said to be %d", n, b.Bytes)
		}
		return nil
	}
	total := h.Header.Bytes + h.Trailer.Bytes
	if err := cmp.Or(runs(&h.Header), runs(&h.Trailer)); err != nil {
		return err
	}
	var recs int64
	for i, c := range h.Contigs {
		if c.Pages < 1 || c.Page < 0 || c.Page+c.Pages > len(h.Pages) || i > 0 && c.Page != h.Contigs[i-1].Page+h.Contigs[i-1].Pages {
			return bad("contig %s has no run of pages", c.Name)
		}
		var n int64
		for k := c.Page; k < c.Page+c.Pages; k++ {
			p := &h.Pages[k]
			if p.Contig != i || p.Records < 1 || k > c.Page && p.First < h.Pages[k-1].Last || p.Last < p.First {
				return bad("page %d of %s is out of order", k, c.Name)
			}
			if err := runs(&p.IntervalsBlock); err != nil {
				return err
			}
			n, total = n+int64(p.Records), total+p.Bytes
		}
		if n != c.Records {
			return bad("contig %s has %d records, not %d", c.Name, n, c.Records)
		}
		recs += n
	}
	if len(h.Contigs) > 0 && h.Contigs[len(h.Contigs)-1].Page+h.Contigs[len(h.Contigs)-1].Pages != len(h.Pages) || len(h.Contigs) == 0 && len(h.Pages) > 0 {
		return bad("pages belong to no contig")
	}
	if recs != h.Records || total != h.Bytes {
		return bad("it has %d records of %d bytes, not %d of %d", recs, total, h.Records, h.Bytes)
	}
	return nil
}

func (g *ivGen) file(i int) (*FileTreeFileReader, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if f := g.files[i]; f != nil {
		return f, nil
	}
	f, err := g.rd.Open(g.head.Items[i].Path)
	if err == nil && f.Info.Size != g.head.Items[i].Size {
		err = fmt.Errorf("%w: %s has %d bytes, the head says %d", errVolumeConflict, g.head.Items[i].Path, f.Info.Size, g.head.Items[i].Size)
	}
	if err != nil {
		return nil, err
	}
	g.files[i] = f
	return f, nil
}

// read returns the bytes of a block, checked against its SHA-256.
func (g *ivGen) read(b *IntervalsBlock) ([]byte, error) {
	out := make([]byte, b.Bytes)
	at := int64(0)
	for _, r := range b.Runs {
		f, err := g.file(int(r[0]))
		if err != nil {
			return nil, err
		}
		if _, err := f.ReadAt(out[at:at+r[2]], r[1]); err != nil && err != io.EOF {
			return nil, err
		}
		at += r[2]
	}
	if sum := sha256.Sum256(out); hex.EncodeToString(sum[:]) != b.SHA256 {
		return nil, fmt.Errorf("%w: bytes of a page or block are not those its SHA-256 names", errVolumeConflict)
	}
	return out, nil
}

// records parses a page: its records with the comments before each, and their runs.
func (g *ivGen) records(i int) ([]*ivRec, error) {
	p := &g.head.Pages[i]
	b, err := g.read(&p.IntervalsBlock)
	if err != nil {
		return nil, err
	}
	return ivRecords(&g.head.Layout, p, b, g.head.Contigs[p.Contig].Name)
}

func ivRecords(l *IntervalsLayout, p *IntervalsPage, b []byte, contig string) ([]*ivRec, error) {
	var out []*ivRec
	start := int64(0)
	for at := int64(0); at < int64(len(b)); {
		e := int64(len(b))
		if j := bytes.IndexByte(b[at:], '\n'); j >= 0 {
			e = at + int64(j) + 1
		}
		line := ivLine(b[at:e])
		if !l.comment(line) {
			name, beg, end, err := l.parse(line)
			if err != nil || string(name) != contig {
				return nil, fmt.Errorf("%w: a page holds a line that is not one of its records", errVolumeConflict)
			}
			out = append(out, &ivRec{contig: p.Contig, beg: beg, end: end, data: b[start:e], line: int(at - start), runs: ivSlice(p.Runs, start, e)})
			start = e
		}
		at = e
	}
	if start != int64(len(b)) || len(out) != p.Records || len(out) > 0 && (out[0].beg != p.First || out[len(out)-1].beg != p.Last) {
		return nil, fmt.Errorf("%w: a page is not the records its head names", errVolumeConflict)
	}
	return out, nil
}

// ---- import and changes ---------------------------------------------------------------------

// IntervalsChange makes the next generation: of a source, or of the head with lines added and removed.
type IntervalsChange struct {
	Version    int               `json:"intervals_version"`
	Tree       string            `json:"tree"`
	Create     bool              `json:"create,omitempty"`
	Expect     uint64            `json:"expect,omitempty"` // the head it must follow
	Layout     *IntervalsLayout  `json:"layout,omitempty"` // an import: how lines name intervals
	Source     *ComposeSource    `json:"source,omitempty"` // an import: a sorted file, byte for byte; replaces all
	Add        [][]byte          `json:"add,omitempty"`    // lines to add, each a file of lines (base64)
	AddFrom    []ComposeSource   `json:"add_from,omitempty"`
	Remove     []string          `json:"remove,omitempty"` // lines to remove, exactly, one each
	RemoveIn   []string          `json:"remove_regions,omitempty"`
	Header     *[]byte           `json:"header,omitempty"` // a new header: comment lines
	Parents    []IntervalsRef    `json:"parents,omitempty"`
	Derivation map[string]string `json:"derivation,omitempty"`
	DryRun     bool              `json:"dry_run,omitempty"`
}

// IntervalsChanged is the answer.
type IntervalsChanged struct {
	Status       string `json:"status"` // committed, unchanged, planned
	Tree         string `json:"tree"`
	Generation   uint64 `json:"generation,omitempty"`
	Commitment   string `json:"commitment,omitempty"`
	Base         uint64 `json:"base,omitempty"`
	Root         string `json:"root"`
	Records      int64  `json:"records"`
	Bytes        int64  `json:"bytes"`
	Contigs      int    `json:"contigs"`
	Pages        int    `json:"pages"`
	PagesRead    int    `json:"pages_read"`    // of the base, to change them
	PagesWritten int    `json:"pages_written"` // new pages
	Added        int64  `json:"added"`
	Removed      int64  `json:"removed"`
	HeadBytes    int64  `json:"head_bytes"`
	ItemBytes    int64  `json:"item_bytes"` // of items new in this generation
	Items        int    `json:"items"`
}

type ivBuild struct {
	s       *Store
	q       IntervalsChange
	base    *ivGen
	h       IntervalsHeadFile
	res     IntervalsChanged
	items   []IntervalsItem
	from    map[int]*ComposeSource // new items composed of a source
	data    map[int][]byte         // new items put
	bytesOf map[int][]byte         // bytes of new items
}

// IntervalsChange carries out a change.
func (s *Store) IntervalsChange(ctx context.Context, q IntervalsChange) (*IntervalsChanged, error) {
	if q.Version != intervalsAPI {
		return nil, ivErr("intervals_version is %d", intervalsAPI)
	}
	if !validSnapshotUUID(q.Tree) {
		return nil, ivErr("tree %q is no tree ID", q.Tree)
	}
	b := &ivBuild{s: s, q: q, from: map[int]*ComposeSource{}, data: map[int][]byte{}, bytesOf: map[int][]byte{}}
	b.res.Tree = q.Tree
	var err error
	if b.base, err = s.ivOpen(q.Tree, 0); errors.Is(err, errNoSuchIntervals) {
		return nil, fmt.Errorf("%w: tree %s is no interval collection", errVolumeConflict, q.Tree)
	} else if err != nil && !errors.Is(err, errNoSuchFileTree) {
		return nil, err
	}
	defer b.base.close()
	if b.base != nil && q.Create {
		return nil, fmt.Errorf("%w: tree %s exists", errVolumeConflict, q.Tree)
	}
	if b.base != nil && q.Expect != 0 && b.base.root.Gen != q.Expect {
		return nil, fmt.Errorf("%w: the head of %s is generation %d, not %d", errVolumeConflict, q.Tree, b.base.root.Gen, q.Expect)
	}
	if q.Source != nil {
		if len(q.Add)+len(q.AddFrom)+len(q.Remove)+len(q.RemoveIn) > 0 || q.Header != nil {
			return nil, ivErr("an import has a source and nothing else to change")
		}
		if q.Layout == nil {
			if b.base == nil {
				return nil, ivErr("an import names its layout")
			}
			l := b.base.head.Layout
			q.Layout = &l
		}
		if err = q.Layout.check(); err == nil {
			err = b.importSource(ctx)
		}
	} else {
		if b.base == nil {
			return nil, fmt.Errorf("%w: %s is no collection yet: import a source first", errNoSuchIntervals, q.Tree)
		}
		if q.Layout != nil {
			return nil, ivErr("a change keeps the layout; import again to change it")
		}
		err = b.change(ctx)
	}
	if err != nil {
		return nil, err
	}
	return &b.res, b.commit()
}

// item adds an item of the new generation.
func (b *ivBuild) item(sum [32]byte, size int64) int {
	sha := hex.EncodeToString(sum[:])
	for i, it := range b.items {
		if it.SHA256 == sha {
			return i
		}
	}
	b.items = append(b.items, IntervalsItem{Path: ivData + sha, SHA256: sha, Size: size})
	return len(b.items) - 1
}

// importSource reads a sorted file whole into pages.
func (b *ivBuild) importSource(ctx context.Context) error {
	h := b.s.rootSources()
	defer h.held.close()
	in, res, err := h.held.open(b.q.Source)
	if err != nil {
		return err
	}
	src := *b.q.Source
	if src.Bucket != "" && src.Version == "" {
		src.Version = res.Version // the version read, so that the compose takes these bytes
	}
	rc := in.open(0, in.size)
	defer rc.Close()
	sum := sha256.New()
	sc := &ivScanner{l: b.q.Layout, item: 0, contigs: newIvContigs(nil), header: true, sorted: true}
	var cut ivCutter
	b.items = []IntervalsItem{{}} // its place; the digest is known at the end
	n := 0
	if err := sc.scan(io.TeeReader(rc, sum), func(r *ivRec) error {
		if n++; n%4096 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		return cut.add(r)
	}); err != nil {
		return err
	}
	cut.cut()
	var d [32]byte
	sum.Sum(d[:0])
	b.items[0] = IntervalsItem{Path: ivData + hex.EncodeToString(d[:]), SHA256: hex.EncodeToString(d[:]), Size: in.size}
	b.from[0] = &src
	b.h = IntervalsHeadFile{Layout: *b.q.Layout, Pages: cut.pages, Open: cut.noNL, Source: &src}
	b.h.Header = IntervalsBlock{SHA256: hex.EncodeToString(sc.hdrHash.Sum(nil)), Runs: sc.hdr}
	for _, r := range sc.hdr {
		b.h.Header.Bytes += r[2]
	}
	b.h.Trailer = ivBlock(sc.trailer, sc.trailerB)
	b.contigs(sc.contigs.names, sc.lengths)
	b.res.PagesWritten = len(cut.pages)
	b.res.Added = b.h.Records
	if b.base != nil {
		b.res.Removed = b.base.head.Records
	}
	return nil
}

func ivBlock(runs []IntervalsRun, data []byte) IntervalsBlock {
	sum := sha256.Sum256(data)
	return IntervalsBlock{SHA256: hex.EncodeToString(sum[:]), Bytes: int64(len(data)), Runs: runs}
}

// contigs numbers the contigs of the pages, in order, and counts their records.
func (b *ivBuild) contigs(names []string, lengths map[string]int64) {
	h := &b.h
	h.Contigs, h.Records, h.Bytes = nil, 0, h.Header.Bytes+h.Trailer.Bytes
	renum := map[int]int{}
	for i := range h.Pages {
		p := &h.Pages[i]
		if k, ok := renum[p.Contig]; ok {
			p.Contig = k
		} else {
			renum[p.Contig] = len(h.Contigs)
			h.Contigs = append(h.Contigs, IntervalsContig{Name: names[p.Contig], Length: lengths[names[p.Contig]], Page: i})
			p.Contig = len(h.Contigs) - 1
		}
		c := &h.Contigs[p.Contig]
		c.Pages, c.Records = c.Pages+1, c.Records+int64(p.Records)
		h.Records, h.Bytes = h.Records+int64(p.Records), h.Bytes+p.Bytes
	}
	if h.Contigs == nil {
		h.Contigs = []IntervalsContig{}
	}
	if h.Pages == nil {
		h.Pages = []IntervalsPage{}
	}
}

// ivRegion is a query or a removal: [Beg, End) of a contig.
type ivRegion struct {
	Contig   string
	Beg, End int64
}

// parseIvRegion reads NAME, NAME:BEGIN or NAME:BEGIN-END, positions counted from 1 and both ends inside, as tabix and samtools do.
// A name that has a colon may be written {NAME}.
func parseIvRegion(x string) (ivRegion, error) {
	r := ivRegion{Contig: x, End: 1 << 62}
	if n, ok := strings.CutPrefix(x, "{"); ok {
		name, rest, ok := strings.Cut(n, "}")
		if !ok {
			return r, ivErr("region %q has no closing brace", x)
		}
		r.Contig, x = name, rest
		if x == "" {
			return r, nil
		}
		if x, ok = strings.CutPrefix(x, ":"); !ok {
			return r, ivErr("region %q", x)
		}
	} else if i := strings.LastIndexByte(x, ':'); i >= 0 {
		r.Contig, x = x[:i], x[i+1:]
	} else {
		return r, nil
	}
	x = strings.ReplaceAll(x, ",", "")
	a, z, two := strings.Cut(x, "-")
	beg, ok := ivNum([]byte(a))
	if !ok || beg < 1 {
		return r, ivErr("region %q: a position counted from 1", x)
	}
	r.Beg = beg - 1
	if two {
		end, ok := ivNum([]byte(z))
		if !ok || end < beg {
			return r, ivErr("region %q: an end at or after the begin", x)
		}
		r.End = end
	}
	if r.Contig == "" {
		return r, ivErr("region %q has no sequence name", x)
	}
	return r, nil
}

func (r *ivRegion) meets(beg, end int64) bool { return beg < r.End && end > r.Beg }

// change applies lines added and removed to the head's pages.
func (b *ivBuild) change(ctx context.Context) error {
	q, base := &b.q, b.base
	bh := &base.head
	b.h = IntervalsHeadFile{Layout: bh.Layout, Header: bh.Header, Trailer: bh.Trailer}
	b.items = slices.Clone(bh.Items) // runs of kept pages name these; unused ones go at the end
	contigs := newIvContigs(bh.Contigs)
	lengths := map[string]int64{}
	for _, c := range bh.Contigs {
		if c.Length > 0 {
			lengths[c.Name] = c.Length
		}
	}
	// Lines to add, each file an item.
	var adds []*ivRec
	h := b.s.rootSources()
	defer h.held.close()
	var inline int64
	addFile := func(r io.Reader, item int) error {
		sc := &ivScanner{l: &bh.Layout, item: int64(item), contigs: contigs}
		var buf []*ivRec
		err := sc.scan(r, func(x *ivRec) error {
			x.data = bytes.Clone(x.data)
			buf = append(buf, x)
			return nil
		})
		if err == nil && sc.pending != nil {
			err = ivErr("lines to add end with comments, which belong to no record")
		}
		adds = append(adds, buf...)
		return err
	}
	var addBytes int64
	for _, d := range q.Add {
		if inline += int64(len(d)); inline > ivInlineMax {
			return ivErr("more than %d bytes of lines in a request: name a file with add_from", ivInlineMax)
		}
		if len(d) > 0 && d[len(d)-1] != '\n' {
			d = append(slices.Clip(d), '\n')
		}
		it := b.item(sha256.Sum256(d), int64(len(d)))
		b.data[it], b.bytesOf[it] = d, d
		if err := addFile(bytes.NewReader(d), it); err != nil {
			return err
		}
		addBytes += int64(len(d))
	}
	for i := range q.AddFrom {
		src := q.AddFrom[i]
		in, res, err := h.held.open(&src)
		if err != nil {
			return fmt.Errorf("add_from %d: %w", i, err)
		}
		if addBytes += in.size; addBytes > ivAddMax {
			return ivErr("more than %d bytes of lines to add in one change", ivAddMax)
		}
		if src.Bucket != "" && src.Version == "" {
			src.Version = res.Version
		}
		rc := in.open(0, in.size)
		sum := sha256.New()
		data, err := io.ReadAll(io.TeeReader(rc, sum))
		rc.Close()
		if err != nil {
			return err
		}
		var d [32]byte
		sum.Sum(d[:0])
		it := b.item(d, in.size)
		b.from[it], b.bytesOf[it] = &src, data
		if err := addFile(bytes.NewReader(data), it); err != nil {
			return fmt.Errorf("add_from %d: %w", i, err)
		}
	}
	// New contigs follow the old ones in order of their first appearance; records of one contig go by begin, in the order given.
	slices.SortStableFunc(adds, func(x, y *ivRec) int { return cmp.Or(cmp.Compare(x.contig, y.contig), cmp.Compare(x.beg, y.beg)) })
	// Lines to remove, by contig.
	if len(q.Remove) > ivRemoveMax || len(q.RemoveIn) > ivRegionsMax {
		return ivErr("at most %d lines and %d regions to remove", ivRemoveMax, ivRegionsMax)
	}
	type rmLine struct {
		beg  int64
		line string
	}
	rmLines := map[int]map[string]int{}
	rmAt := map[int][]int64{}
	for _, x := range q.Remove {
		line := ivLine([]byte(x))
		if b.h.Layout.comment(line) {
			return ivErr("%q is a comment, not a record", x)
		}
		name, beg, _, err := bh.Layout.parse(line)
		if err != nil {
			return ivErr("line to remove %q: %v", x, err)
		}
		ci, ok := contigs.idx[string(name)]
		if !ok || ci >= len(bh.Contigs) {
			return ivErr("no record of %s is %q", name, x)
		}
		if rmLines[ci] == nil {
			rmLines[ci] = map[string]int{}
		}
		rmLines[ci][string(line)]++
		rmAt[ci] = append(rmAt[ci], beg)
	}
	rmIn := map[int][]ivRegion{}
	for _, x := range q.RemoveIn {
		r, err := parseIvRegion(x)
		if err != nil {
			return err
		}
		if ci, ok := contigs.idx[r.Contig]; ok && ci < len(bh.Contigs) {
			rmIn[ci] = append(rmIn[ci], r)
		}
	}
	if q.Header != nil {
		d := *q.Header
		if len(d) > 0 && d[len(d)-1] != '\n' {
			d = append(slices.Clip(d), '\n')
		}
		for l := range bytes.SplitAfterSeq(d, []byte("\n")) {
			if len(l) > 0 && !bh.Layout.comment(ivLine(l)) {
				return ivErr("a header has comment lines only, not %q", ivLine(l))
			}
		}
		if len(d) > 0 {
			it := b.item(sha256.Sum256(d), int64(len(d)))
			b.data[it], b.bytesOf[it] = d, d
			b.h.Header = ivBlock([]IntervalsRun{{int64(it), 0, int64(len(d))}}, d)
		} else {
			b.h.Header = ivBlock(nil, nil)
		}
	}
	// Which pages change: per contig, the pages that a record goes into, that hold a line to remove, or meet a region.
	touch := make([]bool, len(bh.Pages))
	ins := map[int][]*ivRec{} // page -> records to insert, in order
	var extra []*ivRec        // of new contigs
	for _, r := range adds {
		if r.contig >= len(bh.Contigs) {
			extra = append(extra, r)
			continue
		}
		c := &bh.Contigs[r.contig]
		pg := bh.Pages[c.Page : c.Page+c.Pages]
		k := c.Page + max(0, sort.Search(len(pg), func(i int) bool { return pg[i].First > r.beg })-1)
		touch[k] = true
		ins[k] = append(ins[k], r)
	}
	for ci, l := range rmAt {
		c := &bh.Contigs[ci]
		for k := c.Page; k < c.Page+c.Pages; k++ {
			for _, beg := range l {
				if p := &bh.Pages[k]; p.First <= beg && beg <= p.Last {
					touch[k] = true
				}
			}
		}
	}
	for ci, l := range rmIn {
		c := &bh.Contigs[ci]
		for k := c.Page; k < c.Page+c.Pages; k++ {
			for _, r := range l {
				if p := &bh.Pages[k]; r.meets(p.First, p.MaxEnd) && p.First < r.End {
					touch[k] = true
				}
			}
		}
	}
	// The pages again, in order: those untouched while nothing is being cut are kept, the others read and cut anew.
	var cut ivCutter
	var nRead int
	feed := func(r *ivRec) error {
		if l := rmLines[r.contig]; l != nil {
			if k := string(ivLine(r.data[r.line:])); l[k] > 0 {
				l[k]--
				b.res.Removed++
				return nil
			}
		}
		for _, x := range rmIn[r.contig] {
			if x.meets(r.beg, r.end) {
				b.res.Removed++
				return nil
			}
		}
		if len(cut.pages) == 0 && !cut.open {
			if err := b.lead(r); err != nil {
				return err
			}
		}
		return cut.add(r)
	}
	for ci := range bh.Contigs {
		c := &bh.Contigs[ci]
		for k := c.Page; k < c.Page+c.Pages; k++ {
			if !touch[k] && !cut.open && len(cut.pages) > 0 { // the first page may begin with comments that are now the header's
				if cut.noNL {
					return ivErr("a line without a line end can only be the last one")
				}
				cut.pages = append(cut.pages, bh.Pages[k])
				cut.noNL = bh.Open && k == len(bh.Pages)-1
				continue
			}
			if nRead++; nRead%64 == 0 && ctx.Err() != nil {
				return ctx.Err()
			}
			l, err := base.records(k)
			if err != nil {
				return err
			}
			add := ins[k]
			i := 0
			for _, r := range l {
				for i < len(add) && add[i].beg < r.beg {
					if err := feed(add[i]); err != nil {
						return err
					}
					i++
				}
				if err := feed(r); err != nil {
					return err
				}
			}
			for ; i < len(add); i++ {
				if err := feed(add[i]); err != nil {
					return err
				}
			}
			b.res.Added += int64(len(add))
		}
		cut.cut()
	}
	for _, r := range extra {
		if err := feed(r); err != nil {
			return err
		}
	}
	b.res.Added += int64(len(extra))
	cut.cut()
	for ci, l := range rmLines {
		for line, n := range l {
			if n > 0 {
				return ivErr("%s has no record %q to remove", contigs.names[ci], line)
			}
		}
	}
	b.res.PagesRead = nRead
	b.h.Pages, b.h.Open = cut.pages, cut.noNL
	if b.h.Open && b.h.Trailer.Bytes > 0 {
		return ivErr("a line without a line end can only be the last one")
	}
	kept := map[string]bool{}
	for _, p := range bh.Pages {
		kept[p.SHA256] = true
	}
	for _, p := range cut.pages {
		if !kept[p.SHA256] {
			b.res.PagesWritten++
		}
	}
	if len(cut.pages) == 0 && b.h.Trailer.Bytes > 0 { // no record: all comments are the header
		hb, err := b.readNew(&b.h.Header)
		if err != nil {
			return err
		}
		tb, err := b.readNew(&b.h.Trailer)
		if err != nil {
			return err
		}
		runs := slices.Clone(b.h.Header.Runs)
		for _, x := range b.h.Trailer.Runs {
			runs = ivAppend(runs, x)
		}
		b.h.Header, b.h.Trailer = ivBlock(runs, append(hb, tb...)), ivBlock(nil, nil)
	}
	b.contigs(contigs.names, lengths)
	b.h.Parents = []IntervalsRef{{q.Tree, base.root.Gen, bh.Root, "base"}}
	b.res.Base = base.root.Gen
	return nil
}

// readNew reads a block whose runs name items of the new generation.
func (b *ivBuild) readNew(x *IntervalsBlock) ([]byte, error) {
	out := make([]byte, 0, x.Bytes)
	for _, r := range x.Runs {
		if d, ok := b.bytesOf[int(r[0])]; ok {
			out = append(out, d[r[1]:r[1]+r[2]]...)
			continue
		}
		if b.base == nil || int(r[0]) >= len(b.base.head.Items) {
			return nil, fmt.Errorf("%w: a block names an item that is not at hand", errVolumeConflict)
		}
		f, err := b.base.file(int(r[0]))
		if err != nil {
			return nil, err
		}
		buf := make([]byte, r[2])
		if _, err := f.ReadAt(buf, r[1]); err != nil && err != io.EOF {
			return nil, err
		}
		out = append(out, buf...)
	}
	return out, nil
}

// lead moves the comments before the first record of the generation into the header, as an import of the export would see them.
func (b *ivBuild) lead(r *ivRec) error {
	if r.line == 0 {
		return nil
	}
	hb, err := b.readNew(&b.h.Header)
	if err != nil {
		return err
	}
	hb = append(hb, r.data[:r.line]...)
	runs := slices.Clone(b.h.Header.Runs)
	for _, x := range ivSlice(r.runs, 0, int64(r.line)) {
		runs = ivAppend(runs, x)
	}
	b.h.Header = ivBlock(runs, hb)
	r.runs, r.data, r.line = ivSlice(r.runs, int64(r.line), int64(len(r.data))), r.data[r.line:], 0
	return nil
}

// commit writes the generation: its head, and the items that are new in it, as one generation of the tree.
func (b *ivBuild) commit() error {
	s, q, h := b.s, &b.q, &b.h
	h.Format, h.Version, h.Derivation = ivFormat, 1, q.Derivation
	for _, p := range q.Parents {
		g, err := s.ivOpen(p.Tree, p.Generation)
		if err != nil {
			return fmt.Errorf("parent %s@%d: %w", p.Tree, p.Generation, err)
		}
		if p.Root != "" && p.Root != g.head.Root {
			g.close()
			return fmt.Errorf("%w: parent %s@%d has root %s, not %s", errVolumeConflict, p.Tree, p.Generation, g.head.Root, p.Root)
		}
		h.Parents = append(h.Parents, IntervalsRef{p.Tree, g.root.Gen, g.head.Root, "declared"})
		g.close()
	}
	// Items: those that a run names, numbered in order of their first use. Runs are copied: those of kept pages are the base's.
	used := map[int]int{}
	h.Items = []IntervalsItem{}
	remap := func(l []IntervalsRun) []IntervalsRun {
		l = slices.Clone(l)
		for i := range l {
			k := int(l[i][0])
			n, ok := used[k]
			if !ok {
				n, used[k] = len(h.Items), len(h.Items)
				h.Items = append(h.Items, b.items[k])
			}
			l[i][0] = int64(n)
		}
		return l
	}
	h.Header.Runs = remap(h.Header.Runs)
	for i := range h.Pages {
		h.Pages[i].Runs = remap(h.Pages[i].Runs)
	}
	h.Trailer.Runs = remap(h.Trailer.Runs)
	if h.Header.SHA256 == "" {
		h.Header.SHA256 = ivEmptySHA
	}
	h.Root = ivRoot(h)
	head, err := json.Marshal(h)
	if err != nil {
		return err
	}
	head = append(head, '\n')
	b.res.Root, b.res.Records, b.res.Bytes, b.res.Contigs, b.res.Pages = h.Root, h.Records, h.Bytes, len(h.Contigs), len(h.Pages)
	b.res.HeadBytes, b.res.Items = int64(len(head)), len(h.Items)
	had := map[string]bool{}
	if b.base != nil {
		for _, it := range b.base.head.Items {
			had[it.Path] = true
		}
		if h.Root == b.base.head.Root && slices.Equal(h.Items, b.base.head.Items) && slices.EqualFunc(h.Pages, b.base.head.Pages, func(x, y IntervalsPage) bool {
			return slices.Equal(x.Runs, y.Runs)
		}) && slices.Equal(h.Header.Runs, b.base.head.Header.Runs) && slices.Equal(h.Trailer.Runs, b.base.head.Trailer.Runs) {
			b.res.Status, b.res.Generation, b.res.Commitment = "unchanged", b.base.root.Gen, hex.EncodeToString(b.base.root.commit[:])
			return nil
		}
	}
	var ops []FileTreeOp
	now := map[string]bool{}
	for _, it := range h.Items {
		now[it.Path] = true
	}
	for p := range had {
		if !now[p] {
			ops = append(ops, FileTreeOp{Op: "remove", Path: p})
		}
	}
	slices.SortFunc(ops, func(x, y FileTreeOp) int { return strings.Compare(x.Path, y.Path) })
	ops = append(ops, FileTreeOp{Op: "mkdir", Path: "data", All: true})
	for k := range used {
		it := b.items[k]
		if had[it.Path] {
			continue
		}
		b.res.ItemBytes += it.Size
		if src := b.from[k]; src != nil {
			ops = append(ops, FileTreeOp{Op: "compose", Path: it.Path, From: src, SHA256: it.SHA256, All: true, least: tableChunk})
		} else if d, ok := b.data[k]; ok {
			ops = append(ops, FileTreeOp{Op: "put", Path: it.Path, Data: d})
		} else {
			return fmt.Errorf("%w: item %s has no bytes", errVolumeConflict, it.Path)
		}
	}
	slices.SortStableFunc(ops[1:], func(x, y FileTreeOp) int {
		if x.Op == "mkdir" || y.Op == "mkdir" || x.Op == "remove" || y.Op == "remove" {
			return 0
		}
		return strings.Compare(x.Path, y.Path)
	})
	ops = append(ops, FileTreeOp{Op: "put", Path: ivHead, Data: head})
	if q.DryRun {
		b.res.Status = "planned"
		return nil
	}
	opt := FileTreeApplyOptions{Create: b.base == nil && (q.Create || !s.treeExists(q.Tree))}
	if b.base != nil {
		opt.Expect, opt.Commitment = b.base.root.Gen, b.base.root.commit
	} else if !opt.Create {
		opt.Expect = q.Expect
	}
	res, err := s.FileTreeApply(q.Tree, opt, func(fn func(n int, op *FileTreeOp) error) error {
		for i := range ops {
			op := ops[i] // Apply changes some fields
			if err := fn(i+1, &op); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	b.res.Status, b.res.Generation, b.res.Commitment = res.Status, res.Root.Gen, hex.EncodeToString(res.Root.commit[:])
	return nil
}

// ---- reading ----------------------------------------------------------------------------------

// IntervalsQuery asks for the records that overlap regions.
type IntervalsQuery struct {
	Tree       string
	Generation uint64
	Commitment string
	Regions    []string
	Header     bool // the header first
	Count      bool // no lines: how many there are
}

// IntervalsQueried says what a query read.
type IntervalsQueried struct {
	Tree       string                 `json:"tree"`
	Generation uint64                 `json:"generation"`
	Root       string                 `json:"root"`
	Records    int64                  `json:"records"`
	Regions    []IntervalsRegionCount `json:"regions"`
	PagesRead  int                    `json:"pages_read"`
	BytesRead  int64                  `json:"bytes_read"`
	Bytes      int64                  `json:"bytes"` // of the lines given
}

type IntervalsRegionCount struct {
	Region  string `json:"region"`
	Records int64  `json:"records"`
}

func (g *ivGen) commitment(want string) error {
	if want != "" && want != hex.EncodeToString(g.root.commit[:]) {
		return fmt.Errorf("%w: %s@%d has another commitment", errVolumeConflict, g.root.Tree, g.root.Gen)
	}
	return nil
}

// IntervalsQuery writes the lines of the records that overlap each region, region by region, as tabix does.
func (s *Store) IntervalsQuery(ctx context.Context, q IntervalsQuery, w io.Writer) (*IntervalsQueried, error) {
	if len(q.Regions) == 0 || len(q.Regions) > ivRegionsMax {
		return nil, ivErr("a query has 1 to %d regions", ivRegionsMax)
	}
	regions := make([]ivRegion, len(q.Regions))
	for i, x := range q.Regions {
		var err error
		if regions[i], err = parseIvRegion(x); err != nil {
			return nil, err
		}
	}
	g, err := s.ivOpen(q.Tree, q.Generation)
	if err != nil {
		return nil, err
	}
	defer g.close()
	if err := g.commitment(q.Commitment); err != nil {
		return nil, err
	}
	res := &IntervalsQueried{Tree: g.root.Tree, Generation: g.root.Gen, Root: g.head.Root}
	h := &g.head
	if q.Header && !q.Count && w != nil {
		b, err := g.read(&h.Header)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(b); err != nil {
			return nil, err
		}
		res.Bytes += int64(len(b))
	}
	lastPage, lastData := -1, []byte(nil)
	for i, r := range regions {
		rc := IntervalsRegionCount{Region: q.Regions[i]}
		ci, ok := g.names[r.Contig]
		if !ok {
			res.Regions = append(res.Regions, rc)
			continue
		}
		c := &h.Contigs[ci]
		for k := c.Page; k < c.Page+c.Pages; k++ {
			p := &h.Pages[k]
			if p.First >= r.End {
				break
			}
			if p.MaxEnd <= r.Beg {
				continue
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			data := lastData
			if k != lastPage {
				if data, err = g.read(&p.IntervalsBlock); err != nil {
					return nil, err
				}
				lastPage, lastData = k, data
				res.PagesRead++
				res.BytesRead += int64(len(data))
			}
			for at := 0; at < len(data); {
				e := len(data)
				if j := bytes.IndexByte(data[at:], '\n'); j >= 0 {
					e = at + j + 1
				}
				line := ivLine(data[at:e])
				if !h.Layout.comment(line) {
					_, beg, end, perr := h.Layout.parse(line)
					if perr != nil {
						return nil, fmt.Errorf("%w: a page holds a line that is not one of its records", errVolumeConflict)
					}
					if beg >= r.End {
						break
					}
					if r.meets(beg, end) {
						rc.Records++
						if !q.Count && w != nil {
							out := data[at:e]
							if out[len(out)-1] != '\n' {
								out = append(slices.Clip(out), '\n')
							}
							if _, err := w.Write(out); err != nil {
								return nil, err
							}
							res.Bytes += int64(len(out))
						}
					}
				}
				at = e
			}
		}
		res.Records += rc.Records
		res.Regions = append(res.Regions, rc)
	}
	return res, nil
}

// IntervalsExport writes the generation's export: the header, every page and the trailer, each checked against its SHA-256.
func (s *Store) IntervalsExport(ctx context.Context, tree string, gen uint64, commitment string, w io.Writer, started func()) (*IntervalsHeadFile, error) {
	g, err := s.ivOpen(tree, gen)
	if err != nil {
		return nil, err
	}
	defer g.close()
	if err := g.commitment(commitment); err != nil {
		return nil, err
	}
	h := &g.head
	if started != nil {
		started()
	}
	blocks := append(append([]*IntervalsBlock{&h.Header}, func() (l []*IntervalsBlock) {
		for i := range h.Pages {
			l = append(l, &h.Pages[i].IntervalsBlock)
		}
		return l
	}()...), &h.Trailer)
	for i, x := range blocks {
		if i%64 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		b, err := g.read(x)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(b); err != nil {
			return nil, err
		}
	}
	return h, nil
}

// IntervalsShown is a generation's head, without its pages unless asked.
type IntervalsShown struct {
	Tree       string            `json:"tree"`
	Generation uint64            `json:"generation"`
	Commitment string            `json:"commitment"`
	Root       string            `json:"root"`
	Layout     IntervalsLayout   `json:"layout"`
	Records    int64             `json:"records"`
	Bytes      int64             `json:"bytes"`
	HeaderB    int64             `json:"header_bytes"`
	Contigs    []IntervalsContig `json:"contigs"`
	Pages      int               `json:"pages"`
	PageList   []IntervalsPage   `json:"page_list,omitempty"`
	Items      []IntervalsItem   `json:"items"`
	HeadBytes  int64             `json:"head_bytes"`
	Source     *ComposeSource    `json:"source,omitempty"`
	Parents    []IntervalsRef    `json:"parents,omitempty"`
	Derivation map[string]string `json:"derivation,omitempty"`
}

func (s *Store) IntervalsShow(tree string, gen uint64, pages bool) (*IntervalsShown, error) {
	g, err := s.ivOpen(tree, gen)
	if err != nil {
		return nil, err
	}
	defer g.close()
	h := &g.head
	out := &IntervalsShown{Tree: g.root.Tree, Generation: g.root.Gen, Commitment: hex.EncodeToString(g.root.commit[:]), Root: h.Root, Layout: h.Layout,
		Records: h.Records, Bytes: h.Bytes, HeaderB: h.Header.Bytes, Contigs: h.Contigs, Pages: len(h.Pages), Items: h.Items, Source: h.Source,
		Parents: h.Parents, Derivation: h.Derivation}
	if f, err := g.rd.Stat(ivHead); err == nil {
		out.HeadBytes = f.Size
	}
	if pages {
		out.PageList = h.Pages
	}
	return out, nil
}

// IntervalsVerified is what verify found.
type IntervalsVerified struct {
	Tree       string   `json:"tree"`
	Generation uint64   `json:"generation"`
	Root       string   `json:"root"`
	OK         bool     `json:"ok"`
	Records    int64    `json:"records"`
	Pages      int      `json:"pages"`
	Items      int      `json:"items"`
	Bytes      int64    `json:"bytes_read"`
	Problems   []string `json:"problems,omitempty"`
}

// IntervalsVerify reads every item and page: digests, records, order, and that the pages are cut where the rule says.
func (s *Store) IntervalsVerify(ctx context.Context, tree string, gen uint64) (*IntervalsVerified, error) {
	g, err := s.ivOpen(tree, gen)
	if err != nil {
		return nil, err
	}
	defer g.close()
	h := &g.head
	v := &IntervalsVerified{Tree: g.root.Tree, Generation: g.root.Gen, Root: h.Root, Pages: len(h.Pages), Items: len(h.Items)}
	bad := func(f string, a ...any) {
		if len(v.Problems) < 100 {
			v.Problems = append(v.Problems, fmt.Sprintf(f, a...))
		}
	}
	for i, it := range h.Items {
		f, err := g.file(i)
		if err != nil {
			bad("item %s: %v", it.Path, err)
			continue
		}
		x := sha256.New()
		if _, err := io.Copy(x, io.NewSectionReader(f, 0, it.Size)); err != nil {
			bad("item %s: %v", it.Path, err)
			continue
		}
		if hex.EncodeToString(x.Sum(nil)) != it.SHA256 {
			bad("item %s has other bytes than its SHA-256 names", it.Path)
		}
		v.Bytes += it.Size
	}
	for _, x := range []struct {
		name string
		b    *IntervalsBlock
	}{{"header", &h.Header}, {"trailer", &h.Trailer}} {
		d, err := g.read(x.b)
		if err != nil {
			bad("%s: %v", x.name, err)
			continue
		}
		for l := range bytes.SplitAfterSeq(d, []byte("\n")) {
			if len(l) > 0 && !h.Layout.comment(ivLine(l)) {
				bad("the %s holds a record", x.name)
				break
			}
		}
	}
	var cut ivCutter
	prev := int64(-1)
	for k := range h.Pages {
		if k%64 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		p := &h.Pages[k]
		l, err := g.records(k)
		if err != nil {
			bad("page %d: %v", k, err)
			cut.cut()
			continue
		}
		maxEnd := int64(0)
		for i, r := range l {
			if k > 0 && i == 0 && h.Pages[k-1].Contig == p.Contig && r.beg < prev || i > 0 && r.beg < l[i-1].beg {
				bad("page %d: a record begins before the one above it", k)
			}
			maxEnd = max(maxEnd, r.end)
			if k == 0 && i == 0 && r.line > 0 {
				bad("comments before the first record are not in the header")
			}
			if err := cut.add(r); err != nil {
				bad("page %d: %v", k, err)
			}
		}
		if maxEnd != p.MaxEnd {
			bad("page %d: the largest end is %d, the head says %d", k, maxEnd, p.MaxEnd)
		}
		prev = p.Last
		if len(cut.pages) != k+1 || cut.open {
			if k+1 == len(h.Pages) || h.Pages[k+1].Contig != p.Contig {
				cut.cut()
			}
		}
		if len(cut.pages) != k+1 || cut.open {
			bad("page %d does not end where the rule ends pages", k)
			cut = ivCutter{pages: make([]IntervalsPage, k+1)}
			continue
		}
		if c := cut.pages[k]; c.SHA256 != p.SHA256 || c.Records != p.Records || c.First != p.First || c.Last != p.Last {
			bad("page %d is not the page its records make", k)
		}
		v.Records += int64(len(l))
		v.Bytes += p.Bytes
	}
	v.OK = len(v.Problems) == 0
	return v, nil
}

// IntervalsDiff lists records added and removed between two generations, contig by contig, reading only pages that differ.
type IntervalsDiff struct {
	From      IntervalsRef     `json:"from"`
	To        IntervalsRef     `json:"to"`
	Added     int64            `json:"added"`
	Removed   int64            `json:"removed"`
	Header    bool             `json:"header_changed,omitempty"`
	PagesRead int              `json:"pages_read"`
	Lines     []IntervalsDelta `json:"lines,omitempty"`
	More      bool             `json:"more,omitempty"`
}

type IntervalsDelta struct {
	Op     string `json:"op"` // + or -
	Contig string `json:"contig"`
	Begin  int64  `json:"begin"`
	Line   string `json:"line"`
}

func (s *Store) IntervalsDiff(ctx context.Context, a, b IntervalsRef, limit int) (*IntervalsDiff, error) {
	ga, err := s.ivOpen(a.Tree, a.Generation)
	if err != nil {
		return nil, err
	}
	defer ga.close()
	gb, err := s.ivOpen(b.Tree, b.Generation)
	if err != nil {
		return nil, err
	}
	defer gb.close()
	d := &IntervalsDiff{From: IntervalsRef{Tree: ga.root.Tree, Generation: ga.root.Gen, Root: ga.head.Root}, To: IntervalsRef{Tree: gb.root.Tree, Generation: gb.root.Gen, Root: gb.head.Root},
		Header: ga.head.Header.SHA256 != gb.head.Header.SHA256}
	names := map[string]bool{}
	var order []string
	for _, g := range []*ivGen{ga, gb} {
		for _, c := range g.head.Contigs {
			if !names[c.Name] {
				names[c.Name] = true
				order = append(order, c.Name)
			}
		}
	}
	type key struct {
		beg  int64
		line string
	}
	for _, name := range order {
		count := map[string]int{}
		var pa, pb []int
		for _, x := range []struct {
			g  *ivGen
			to *[]int
			n  int
		}{{ga, &pa, 1}, {gb, &pb, -1}} {
			if ci, ok := x.g.names[name]; ok {
				c := &x.g.head.Contigs[ci]
				for k := c.Page; k < c.Page+c.Pages; k++ {
					count[x.g.head.Pages[k].SHA256] += x.n
					*x.to = append(*x.to, k)
				}
			}
		}
		lines := map[key]int{}
		for _, x := range []struct {
			g     *ivGen
			pages []int
			n     int
		}{{ga, pa, 1}, {gb, pb, -1}} {
			for _, k := range x.pages {
				if c := count[x.g.head.Pages[k].SHA256]; c == 0 || c*x.n < 0 {
					continue // the page is in both
				}
				if ctx.Err() != nil {
					return nil, ctx.Err()
				}
				l, err := x.g.records(k)
				if err != nil {
					return nil, err
				}
				d.PagesRead++
				for _, r := range l {
					lines[key{r.beg, string(ivLine(r.data[r.line:]))}] += x.n
				}
			}
		}
		keys := slices.SortedFunc(func(yield func(key) bool) {
			for k, n := range lines {
				if n != 0 && !yield(k) {
					return
				}
			}
		}, func(x, y key) int { return cmp.Or(cmp.Compare(x.beg, y.beg), strings.Compare(x.line, y.line)) })
		for _, k := range keys {
			n := lines[k]
			op := "+"
			if n > 0 {
				op, d.Removed = "-", d.Removed+int64(n)
			} else {
				n, d.Added = -n, d.Added+int64(-n)
			}
			for range n {
				if len(d.Lines) >= limit {
					d.More = true
					break
				}
				d.Lines = append(d.Lines, IntervalsDelta{op, name, k.beg, k.line})
			}
		}
	}
	return d, nil
}

// ---- the server -----------------------------------------------------------------------------

func (srv *Server) handleIntervals(w http.ResponseWriter, r *http.Request, rawPath, rawQuery string, check payloadCheck, release func()) {
	s := srv.store
	sub := strings.TrimPrefix(rawPath, zeros3IntervalsPath)
	o := ownScope(r)
	if r.Method == http.MethodPost && sub == "" {
		body, ok := readBufferedBodyLimit(w, r, rawPath, check, 3*ivInlineMax)
		if !ok {
			return
		}
		var q IntervalsChange
		err := volJSON(body, &q)
		claim := false
		if err == nil && o != nil { // below an owner's prefix: the collection and every root it reads are the owner's; a new one becomes its
			if !s.treeExists(q.Tree) {
				claim = true
			} else {
				err = s.ownHas(o, "tree", q.Tree, errNoSuchFileTree)
			}
			srcs := slices.Clone(q.AddFrom)
			if q.Source != nil {
				srcs = append(srcs, *q.Source)
			}
			if err == nil {
				err = s.ownSources(o, srcs)
			}
			for _, p := range q.Parents {
				if err == nil {
					err = s.ownHas(o, "tree", p.Tree, errNoSuchFileTree)
				}
			}
		}
		var res *IntervalsChanged
		if err == nil {
			res, err = s.IntervalsChange(r.Context(), q)
		}
		if err == nil && claim && res.Status == "committed" {
			err = s.ownClaims([]ownClaim{{o, ownKey{"tree", res.Tree}}})
		}
		if err != nil {
			writeVolumeError(w, err)
			return
		}
		writeSyncJSON(w, http.StatusOK, res)
		return
	}
	if r.Method != http.MethodGet {
		writeVolumeError(w, ivErr("%s %s is not served", r.Method, rawPath))
		return
	}
	v, err := url.ParseQuery(rawQuery)
	if err != nil {
		writeVolumeError(w, ivErr("malformed query"))
		return
	}
	for k := range v {
		if strings.HasPrefix(k, "X-Amz-") { // a presigned URL
			v.Del(k)
		}
	}
	regions := v["region"]
	v.Del("region")
	p := parseVolQuery(v.Encode(), "tree", "generation", "commitment", "header", "count", "pages", "with", "with_generation", "limit")
	tree, gen := p.q.Get("tree"), uint64(p.num("generation", false))
	if p.err != nil {
		writeVolumeError(w, p.err)
		return
	}
	var res any
	switch sub {
	case "":
		q := IntervalsQuery{Tree: tree, Generation: gen, Commitment: p.q.Get("commitment"), Regions: regions, Header: p.flag("header"), Count: p.flag("count")}
		if p.err != nil {
			writeVolumeError(w, p.err)
			return
		}
		if q.Count {
			res, err = s.IntervalsQuery(r.Context(), q, nil)
			break
		}
		out := &firstWrite{w: w, start: func() {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
		}}
		bw := bufio.NewWriterSize(out, 256<<10)
		var got *IntervalsQueried
		if got, err = s.IntervalsQuery(r.Context(), q, bw); err == nil {
			if !out.begun && bw.Buffered() == 0 { // no line: an empty answer, not an error
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.Header().Set("Content-Length", "0")
				w.WriteHeader(http.StatusOK)
				return
			}
			err = bw.Flush()
			_ = got
		}
		if err != nil && out.begun {
			panic(http.ErrAbortHandler) // an answer that breaks off is not a shorter one
		} else if err != nil {
			writeVolumeError(w, err)
		}
		return
	case "/export":
		begun := false
		bw := bufio.NewWriterSize(w, 1<<20)
		_, err = s.IntervalsExport(r.Context(), tree, gen, p.q.Get("commitment"), bw, nil)
		if err == nil {
			// The head is read before the first byte: an export is streamed from a generation that the reader holds.
			begun = true
			err = bw.Flush()
		}
		if err != nil && begun {
			panic(http.ErrAbortHandler)
		} else if err != nil {
			writeVolumeError(w, err)
		}
		return
	case "/show":
		res, err = s.IntervalsShow(tree, gen, p.flag("pages"))
	case "/verify":
		res, err = s.IntervalsVerify(r.Context(), tree, gen)
	case "/diff":
		res, err = s.IntervalsDiff(r.Context(), IntervalsRef{Tree: tree, Generation: gen},
			IntervalsRef{Tree: cmp.Or(p.q.Get("with"), tree), Generation: uint64(p.num("with_generation", false))}, cmp.Or(int(p.num("limit", false)), 1000))
	default:
		err = ivErr("%s is not served", rawPath)
	}
	if err == nil {
		err = p.err
	}
	if err != nil {
		writeVolumeError(w, err)
		return
	}
	writeSyncJSON(w, http.StatusOK, res)
}

// ---- the command ----------------------------------------------------------------------------

const intervalsUsage = `usage: zeros3 intervals COMMAND [-endpoint URL | -store DIR] ...
  import [-create] -layout bed|gff|gtf|vcf|tsv:SEQ,BEGIN[,END][,0] [-meta STR] [-parent TREE@G]... [-derive K=V]... TREE SOURCE
        the next generation: SOURCE, a sorted file, byte for byte; SOURCE is BUCKET/KEY, tree:ID[@G]/PATH or snapshot:ID/KEY
  change [-add FILE]... [-add-from SOURCE]... [-remove FILE] [-remove-region REGION]... [-header FILE] [-expect G] TREE
        the next generation: the head with lines added and removed (FILE: lines, one each to remove)
  query [-header] [-count] TREE[@G] REGION...    the lines that overlap each region (NAME, NAME:BEGIN or NAME:BEGIN-END, from 1)
  export [-out FILE] TREE[@G]                    the generation's file, byte for byte
  show [-pages] TREE[@G]
  verify TREE[@G]                                every item and page against what names it, and the pages' cuts
  diff [-limit N] TREE[@G] [TREE@]G              records added and removed`

func ivSourceArg(x string) (ComposeSource, error) {
	if rest, ok := strings.CutPrefix(x, "tree:"); ok {
		id, p, ok := strings.Cut(rest, "/")
		t, g, err := corpusArg(id)
		if err != nil || !ok || p == "" {
			return ComposeSource{}, fmt.Errorf("%q is not tree:ID[@G]/PATH", x)
		}
		return ComposeSource{Tree: t, Generation: g, Path: p}, nil
	}
	if rest, ok := strings.CutPrefix(x, "snapshot:"); ok {
		id, k, ok := strings.Cut(rest, "/")
		if !ok || k == "" {
			return ComposeSource{}, fmt.Errorf("%q is not snapshot:ID/KEY", x)
		}
		return ComposeSource{Snapshot: id, Key: k}, nil
	}
	b, k, ok := strings.Cut(x, "/")
	if !ok || b == "" || k == "" {
		return ComposeSource{}, fmt.Errorf("%q is not BUCKET/KEY, tree:ID[@G]/PATH or snapshot:ID/KEY", x)
	}
	return ComposeSource{Bucket: b, Key: k}, nil
}

func runIntervals(args []string) {
	cmds := []string{"import", "change", "query", "export", "show", "verify", "diff"}
	if len(args) == 0 || !slices.Contains(cmds, args[0]) {
		fmt.Fprintln(os.Stderr, intervalsUsage)
		os.Exit(2)
	}
	cmd := args[0]
	f := flag.NewFlagSet("intervals "+cmd, flag.ExitOnError)
	f.Usage = func() { fmt.Fprintln(f.Output(), intervalsUsage) }
	dir := f.String("store", "", "")
	create, header, count, pages := f.Bool("create", false, ""), f.Bool("header", false, ""), f.Bool("count", false, ""), f.Bool("pages", false, "")
	layout, meta, out, hdrFile, rmFile := f.String("layout", "", ""), f.String("meta", "", ""), f.String("out", "", ""), f.String("header-file", "", ""), f.String("remove", "", "")
	expect, limit := f.Uint64("expect", 0, ""), f.Int("limit", 1000, "")
	var adds, addFrom, rmIn, parents, derive stringsFlag
	f.Var(&adds, "add", "")
	f.Var(&addFrom, "add-from", "")
	f.Var(&rmIn, "remove-region", "")
	f.Var(&parents, "parent", "")
	f.Var(&derive, "derive", "")
	online := snapshotExportFlags(f)
	f.Parse(args[1:])
	cfg, _ := online()
	res, err := func() (res any, err error) {
		if f.NArg() < 1 {
			f.Usage()
			os.Exit(2)
		}
		tree, gen, err := corpusArg(f.Arg(0))
		if err != nil {
			return nil, err
		}
		var s *Store
		if *dir != "" {
			var done func() error
			if s, done, err = captureOpen(*dir, nil, cmd == "import" || cmd == "change"); err != nil {
				return nil, err
			}
			defer func() { err = errors.Join(err, done()) }()
			cfg = s.viewClient()
		} else if d, err := discoverZeroS3(cfg); err != nil {
			return nil, err
		} else if d.Intervals < intervalsAPI {
			return nil, errors.New("the server knows no interval collections")
		}
		q := url.Values{"tree": {tree}}
		if gen > 0 {
			q.Set("generation", fmt.Sprint(gen))
		}
		switch cmd {
		case "import", "change":
			if gen != 0 {
				return nil, errors.New(cmd + " names a collection, not a generation")
			}
			c := IntervalsChange{Version: intervalsAPI, Tree: tree, Create: *create, Expect: *expect}
			for _, x := range parents {
				t, g, err := corpusArg(x)
				if err != nil || g == 0 {
					return nil, fmt.Errorf("-parent %q is not TREE@G", x)
				}
				c.Parents = append(c.Parents, IntervalsRef{Tree: t, Generation: g})
			}
			for _, x := range derive {
				k, v, ok := strings.Cut(x, "=")
				if !ok {
					return nil, fmt.Errorf("-derive %q is not KEY=VALUE", x)
				}
				if c.Derivation == nil {
					c.Derivation = map[string]string{}
				}
				c.Derivation[k] = v
			}
			if cmd == "import" {
				if f.NArg() != 2 {
					return nil, errors.New("import names a collection and a source")
				}
				if *layout != "" {
					l, err := parseIntervalsLayout(*layout)
					if err != nil {
						return nil, err
					}
					l.Meta = cmp.Or(*meta, l.Meta)
					c.Layout = &l
				}
				src, err := ivSourceArg(f.Arg(1))
				if err != nil {
					return nil, err
				}
				c.Source = &src
			} else {
				for _, x := range adds {
					d, err := os.ReadFile(x)
					if err != nil {
						return nil, err
					}
					c.Add = append(c.Add, d)
				}
				for _, x := range addFrom {
					src, err := ivSourceArg(x)
					if err != nil {
						return nil, err
					}
					c.AddFrom = append(c.AddFrom, src)
				}
				if *rmFile != "" {
					d, err := os.ReadFile(*rmFile)
					if err != nil {
						return nil, err
					}
					for l := range bytes.SplitSeq(d, []byte("\n")) {
						if l = ivLine(l); len(l) > 0 {
							c.Remove = append(c.Remove, string(l))
						}
					}
				}
				c.RemoveIn = rmIn
				if *hdrFile != "" {
					d, err := os.ReadFile(*hdrFile)
					if err != nil {
						return nil, err
					}
					c.Header = &d
				}
			}
			if s != nil {
				return s.IntervalsChange(context.Background(), c)
			}
			body, err := json.Marshal(c)
			if err != nil {
				return nil, err
			}
			r := &IntervalsChanged{}
			return r, viewSend(cfg, http.MethodPost, zeros3IntervalsPath, body, r)
		case "query", "export":
			sub := ""
			if cmd == "query" {
				if f.NArg() < 2 {
					return nil, errors.New("query names a collection and regions")
				}
				q["region"] = f.Args()[1:]
				if *header {
					q.Set("header", "1")
				}
				if *count {
					q.Set("count", "1")
					r := &IntervalsQueried{}
					return r, viewSend(cfg, http.MethodGet, zeros3IntervalsPath+"?"+q.Encode(), nil, r)
				}
			} else {
				sub = "/export"
			}
			resp, err := cfg.signAndDoStream(context.Background(), http.MethodGet, zeros3IntervalsPath+sub+"?"+q.Encode(), nil, nil)
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				b, _ := readAllLimited(resp.Body, 64<<10)
				return nil, nativeError(resp, b)
			}
			var dst io.Writer = os.Stdout
			if *out != "" {
				fh, err := os.Create(*out)
				if err != nil {
					return nil, err
				}
				defer func() { err = errors.Join(err, fh.Close()) }()
				dst = fh
			}
			n, err := io.Copy(dst, resp.Body)
			if err != nil || *out == "" {
				return nil, err
			}
			return map[string]any{"out": *out, "bytes": n}, nil
		case "show":
			if *pages {
				q.Set("pages", "1")
			}
			r := &IntervalsShown{}
			return r, viewSend(cfg, http.MethodGet, zeros3IntervalsPath+"/show?"+q.Encode(), nil, r)
		case "verify":
			r := &IntervalsVerified{}
			if err := viewSend(cfg, http.MethodGet, zeros3IntervalsPath+"/verify?"+q.Encode(), nil, r); err != nil {
				return nil, err
			}
			if !r.OK {
				volPrint(r)
				return nil, errors.New("the collection is damaged")
			}
			return r, nil
		case "diff":
			t, g, err := corpusArg(f.Arg(1))
			if err != nil {
				if g, err = strconv.ParseUint(f.Arg(1), 10, 64); err != nil {
					return nil, fmt.Errorf("%q is not [TREE@]G", f.Arg(1))
				}
				t = tree
			}
			q.Set("with", t)
			q.Set("with_generation", fmt.Sprint(g))
			q.Set("limit", fmt.Sprint(*limit))
			r := &IntervalsDiff{}
			return r, viewSend(cfg, http.MethodGet, zeros3IntervalsPath+"/diff?"+q.Encode(), nil, r)
		}
		return nil, nil
	}()
	if err != nil {
		fmt.Fprintln(os.Stderr, "zeros3 intervals:", err)
		os.Exit(1)
	}
	if res != nil {
		volPrint(res)
	}
}
