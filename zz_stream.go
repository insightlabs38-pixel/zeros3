package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"math/bits"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// =============================================================================
// 16zg. Ordered streams: append, selected reads, pins and retention (`zeros3 stream`, DF177)
//
// A stream is a sequence of lines in the order they were appended. That order, a byte offset, is its only identity:
// event times and series are read out of the lines by a declared rule and only select, they never order. So late,
// repeated and undated lines stay where they are, and the segments in name order are the stream, for any reader:
//
//	PREFIX/log/<offset>   the bytes from that offset on, a segment (an object grown by appends, section 10a-bis)
//	PREFIX/idx/<offset>   what the blocks of that segment hold, appended after the bytes it speaks of
//	PREFIX/catalog        JSON lines: the rule, then every closed segment, pin and retention step, in order
//
// All three are ordinary objects, written through the server's public API; no store format knows of streams.
//
// Closing. A segment is closed when it has segment_bytes or more, and never otherwise. An append names the size it
// extends, so nobody can add to a closed segment, whatever a writer that stood still believes.
//
// Index. A block is whole lines, block_bytes or a little more. Its entry has the SHA-256 of the bytes, up to four
// intervals that hold every event time (PostgreSQL's BRIN minmax-multi: one late line does not widen the block to all
// the time between), and a Golomb-coded set of the series. An entry can only say too much, so a reader checks each line
// again. Frames of entries are chained by SHA-256 from the stream's rule and the segment's offset; the catalog keeps the
// last link. Who trusts the catalog, or a pin's digest, needs to trust nothing else.
//
// Failure. The index follows the bytes: after a crash it is short, never wrong, and readers scan what it does not
// cover. The next writer continues it. A lost index can be made again byte for byte (stream verify -repair).
//
// Lines the rule does not match go on with the record before them (a stack trace), also across blocks and segments.
// Lines before the first record have no time; no selection returns them and every export does.
// =============================================================================

const (
	streamCatalogVersion = 1
	streamFrameBlocks    = 8       // blocks of an index frame
	streamMaxLine        = 4 << 20 // a longer line is refused before it is sent
	streamMaxSeries      = 1 << 10 // a longer series name is cut here, when it is indexed and when it is asked for
	streamIntervals      = 4
	streamIndexMagic     = "ZSI1"
	streamFetchBytes     = 1 << 20 // of one ranged read
	streamFetchGap       = 64 << 10
	streamAhead          = 8 // requests under way in a read
)

var (
	errStreamIndex    = errors.New("stream: the index does not match its segment or the catalog")
	errStreamCatalog  = errors.New("stream: damaged catalog")
	errStreamConflict = errors.New("stream: somebody else changed it")
	errStreamBytes    = errors.New("stream: the bytes are not those the index speaks of")
)

// ---- the rule: what a line says of itself ----

// streamRule says how a line gives its event time and its series. Match is a regular expression with the groups time
// and, optionally, series; or Time and Series name fields of JSON lines, with dots for nesting.
type streamRule struct {
	Match      string `json:"match,omitempty"`
	Time       string `json:"time,omitempty"`
	Series     string `json:"series,omitempty"`
	TimeFormat string `json:"time_format,omitempty"` // "" (RFC 3339, also with a space or without a zone: UTC), unix, unix_ms, unix_us, unix_ns, or a Go layout
}

type streamParser struct {
	rule         streamRule
	re           *regexp.Regexp
	time, series int // groups
	tpath, spath []string
}

func newStreamParser(r streamRule) (*streamParser, error) {
	p := &streamParser{rule: r, series: -1}
	switch {
	case (r.Match == "") == (r.Time == "") || r.Match != "" && r.Series != "":
		return nil, errors.New("stream: the rule is either a pattern with a group called time, or the JSON fields of time and series")
	case r.Match != "":
		var err error
		if p.re, err = regexp.Compile(r.Match); err != nil {
			return nil, fmt.Errorf("stream: %w", err)
		}
		if p.time, p.series = p.re.SubexpIndex("time"), p.re.SubexpIndex("series"); p.time < 0 {
			return nil, errors.New("stream: the pattern has no group (?P<time>...)")
		}
	default:
		p.tpath = strings.Split(r.Time, ".")
		if r.Series != "" {
			p.spath = strings.Split(r.Series, ".")
		}
	}
	return p, nil
}

func (p *streamParser) hasSeries() bool { return p.series >= 0 || p.spath != nil }

// streamMark is the time (microseconds since 1970, UTC) and series of a record. set is false before the first one.
type streamMark struct {
	set    bool
	time   int64
	series []byte
}

// line reads the mark of a line, without its newline. ok is false when it starts no record.
func (p *streamParser) line(b []byte) (m streamMark, ok bool) {
	var ts []byte
	if p.re != nil {
		at := p.re.FindSubmatchIndex(b)
		if at == nil || at[2*p.time] < 0 {
			return m, false
		}
		ts = b[at[2*p.time]:at[2*p.time+1]]
		if p.series >= 0 && at[2*p.series] >= 0 {
			m.series = b[at[2*p.series]:at[2*p.series+1]]
		}
	} else {
		if ts = streamJSON(b, p.tpath); ts == nil {
			return m, false
		}
		if p.spath != nil {
			m.series = streamJSON(b, p.spath)
		}
	}
	m.series = m.series[:min(len(m.series), streamMaxSeries)]
	m.time, m.set = streamTime(ts, p.rule.TimeFormat)
	return m, m.set
}

// streamJSON is the value at path: the text of a string, anything else as it is written. nil when there is none.
func streamJSON(b []byte, path []string) []byte {
	for _, name := range path {
		var o map[string]json.RawMessage
		if json.Unmarshal(b, &o) != nil {
			return nil
		}
		if b = o[name]; b == nil {
			return nil
		}
	}
	if len(b) > 0 && b[0] == '"' {
		var s string
		if json.Unmarshal(b, &s) != nil {
			return nil
		}
		return append([]byte{}, s...)
	}
	if string(b) == "null" {
		return nil
	}
	return b
}

func streamTime(b []byte, format string) (int64, bool) {
	s := string(b)
	unit := 0.0
	switch format {
	case "":
		layout := "2006-01-02T15:04:05"
		if len(s) > 10 && s[10] == ' ' {
			layout = "2006-01-02 15:04:05"
		}
		if len(s) > 19 && (s[len(s)-1] == 'Z' || strings.ContainsAny(s[19:], "+-")) {
			layout += "Z07:00"
		}
		t, err := time.Parse(layout, s)
		return t.UnixMicro(), err == nil
	case "unix":
		unit = 1e6
	case "unix_ms":
		unit = 1e3
	case "unix_us":
		unit = 1
	case "unix_ns":
		unit = 1e-3
	default:
		t, err := time.Parse(format, s)
		return t.UnixMicro(), err == nil
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil { // exact where it can be
		switch hi, lo := bits.Mul64(uint64(max(n, -n)), uint64(max(unit, 1))); {
		case unit < 1:
			return n / 1000, true
		case hi == 0 && lo < 1<<60 && n != math.MinInt64:
			return n * int64(unit), true
		}
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if f = math.Floor(f*unit + 0.5); err != nil || !(math.Abs(f) < 1<<60) {
		return 0, false
	}
	return int64(f), true
}

// ---- intervals and sets ----

type streamSpan struct{ lo, hi int64 } // both ends belong to it

// streamCover puts sorted spans together until streamIntervals are left, closing the smallest gaps. Gaps below an
// eighth of the whole stay closed: they would hardly ever keep a block out.
func streamCover(in []streamSpan) []streamSpan {
	if len(in) == 0 {
		return nil
	}
	var gaps []int // i: between in[i-1] and in[i]
	hi := in[0].hi
	reach := make([]int64, len(in)) // the highest time before span i
	for i := 1; i < len(in); i++ {
		reach[i] = hi
		if in[i].lo > hi {
			gaps = append(gaps, i)
		}
		hi = max(hi, in[i].hi)
	}
	gap := func(i int) uint64 { return uint64(in[i].lo - reach[i]) }
	least := uint64(hi-in[0].lo) / 8
	gaps = slices.DeleteFunc(gaps, func(i int) bool { return gap(i) <= least })
	slices.SortStableFunc(gaps, func(a, b int) int { return cmp.Compare(gap(b), gap(a)) })
	gaps = gaps[:min(len(gaps), streamIntervals-1)]
	slices.Sort(gaps)
	var out []streamSpan
	lo := in[0].lo
	for _, i := range gaps {
		out = append(out, streamSpan{lo, reach[i]})
		lo = in[i].lo
	}
	return append(out, streamSpan{lo, hi})
}

func streamHash(series []byte) uint64 {
	h := uint64(14695981039346656037) // FNV-1a, then a finalizer: the set wants all bits
	for _, c := range series {
		h = (h ^ uint64(c)) * 1099511628211
	}
	h ^= h >> 32
	h *= 0xd6e8feb86659fd93
	return h ^ h>>32
}

// streamSet is a Golomb-coded set of n hashes: they are mapped to [0, n<<p), sorted, and their differences written with
// p low bits after a unary quotient. It holds every member, and another value with probability 2^-p.
type streamSet struct {
	n    int
	p    uint
	bits []byte
}

// newStreamSet codes sorted, distinct hashes in at most limit bytes; ok is false when they do not fit.
func newStreamSet(hashes []uint64, limit int) (s streamSet, ok bool) {
	n := uint64(len(hashes))
	for p := uint(10); p >= 3; p-- {
		if n*uint64(p+1)/8 > uint64(limit) {
			continue
		}
		var out []byte
		var acc uint64
		var have uint
		put := func(v uint64, k uint) {
			for ; k > 0; k-- {
				acc = acc<<1 | v>>(k-1)&1
				if have++; have == 8 {
					out, acc, have = append(out, byte(acc)), 0, 0
				}
			}
		}
		last := uint64(0)
		for _, h := range hashes {
			v, _ := bits.Mul64(h, n<<p)
			d := v - last
			last = v
			for q := d >> p; q > 0; q-- {
				put(1, 1)
			}
			put(0, 1)
			put(d, p)
		}
		if have > 0 {
			put(0, 8-have)
		}
		if len(out) <= limit {
			return streamSet{len(hashes), p, out}, true
		}
	}
	return s, false
}

// has reports whether a value may belong to the set. A damaged set answers yes.
func (s streamSet) has(h uint64) bool {
	if s.n == 0 {
		return false
	}
	want, _ := bits.Mul64(h, uint64(s.n)<<s.p)
	at, end := 0, 8*len(s.bits)
	v := uint64(0)
	for range s.n {
		for {
			if at >= end {
				return true
			}
			one := s.bits[at/8]>>(7-at%8)&1 == 1
			if at++; !one {
				break
			}
			v += 1 << s.p
		}
		if at+int(s.p) > end {
			return true
		}
		low := uint64(0)
		for range s.p {
			low = low<<1 | uint64(s.bits[at/8]>>(7-at%8)&1)
			at++
		}
		if v += low; v >= want {
			return v == want
		}
	}
	return false
}

// ---- the index ----

// streamBlock is an index entry. off and size are in the segment.
type streamBlock struct {
	off, size int64
	records   int64
	begin     streamMark // of the record that the first line goes on with; unset when a record starts there, or none has
	undated   bool       // has lines before the first record
	spans     []streamSpan
	any       bool // the set of series was too large to keep
	set       streamSet
	sum       [32]byte
}

// streamIndexer makes the index of a segment from its bytes, in whole lines.
type streamIndexer struct {
	p         *streamParser
	blockSize int64
	chain     [32]byte
	mark      streamMark // of the last record
	done      int64      // bytes of the segment that frames cover
	blocks    []streamBlock
	buf       []byte // of the block being filled
	cur       streamBlock
	times     []int64
	hashes    map[uint64]struct{}
	frames    [][]byte
	records   int64
	spans     []streamSpan // of the frames' blocks, for the catalog
	undated   bool
}

// streamChain is the chain's start for a segment: a frame belongs to one rule, stream and offset.
func (h *streamHeader) chain(base int64) [32]byte {
	b, _ := json.Marshal(h)
	return sha256.Sum256(fmt.Appendf(nil, "zeros3 stream index\n%s\n%d", b, base))
}

func (h *streamHeader) indexer(p *streamParser, base int64, mark streamMark) *streamIndexer {
	return &streamIndexer{p: p, blockSize: h.Block, chain: h.chain(base), mark: mark, hashes: map[uint64]struct{}{}}
}

func (x *streamIndexer) note(m streamMark) {
	x.times = append(x.times, m.time)
	if x.p.hasSeries() {
		x.hashes[streamHash(m.series)] = struct{}{}
	}
}

// add takes the next bytes, which end with a line.
func (x *streamIndexer) add(b []byte) {
	for len(b) > 0 {
		n := bytes.IndexByte(b, '\n') + 1
		if n == 0 {
			n = len(b)
		}
		line := b[:n]
		b = b[n:]
		m, ok := x.p.line(bytes.TrimSuffix(line, []byte("\n")))
		switch {
		case ok:
			m.series = bytes.Clone(m.series)
			x.mark = m
			x.cur.records++
			x.note(m)
		case !x.mark.set:
			x.cur.undated = true
		case len(x.buf) == 0:
			x.cur.begin = x.mark
			x.note(x.mark)
		}
		if x.buf = append(x.buf, line...); int64(len(x.buf)) >= x.blockSize {
			x.endBlock()
		}
	}
}

func (x *streamIndexer) endBlock() {
	if len(x.buf) == 0 {
		return
	}
	k := x.cur
	k.off, k.size, k.sum = x.done, int64(len(x.buf)), sha256.Sum256(x.buf)
	for _, b := range x.blocks {
		k.off += b.size
	}
	slices.Sort(x.times)
	x.times = slices.Compact(x.times)
	at := make([]streamSpan, len(x.times))
	for i, t := range x.times {
		at[i] = streamSpan{t, t}
	}
	k.spans = streamCover(at)
	if x.p.hasSeries() {
		hs := make([]uint64, 0, len(x.hashes))
		for h := range x.hashes {
			hs = append(hs, h)
		}
		slices.Sort(hs)
		set, ok := newStreamSet(hs, len(x.buf)/32+8)
		k.set, k.any = set, !ok
	}
	x.blocks = append(x.blocks, k)
	x.buf, x.times, x.cur = x.buf[:0], x.times[:0], streamBlock{}
	clear(x.hashes)
	if len(x.blocks) == streamFrameBlocks {
		x.endFrame()
	}
}

func (x *streamIndexer) endFrame() {
	if len(x.blocks) == 0 {
		return
	}
	b := streamAppendFrame(nil, x.done, x.blocks, x.mark, &x.chain)
	x.frames = append(x.frames, b)
	x.took(x.blocks)
	x.blocks = nil
}

func (x *streamIndexer) took(blocks []streamBlock) {
	for _, k := range blocks {
		x.done += k.size
		x.records += k.records
		x.undated = x.undated || k.undated
		x.spans = append(x.spans, k.spans...)
	}
	x.spans = streamJoin(x.spans)
}

// finish ends the last block and frame of a closed segment.
func (x *streamIndexer) finish() {
	x.endBlock()
	x.endFrame()
}

func streamJoin(spans []streamSpan) []streamSpan {
	slices.SortFunc(spans, func(a, b streamSpan) int { return cmp.Or(cmp.Compare(a.lo, b.lo), cmp.Compare(a.hi, b.hi)) })
	return streamCover(spans)
}

func streamAppendMark(b []byte, m streamMark) []byte {
	if !m.set {
		return append(b, 0)
	}
	b = binary.AppendVarint(append(b, 1), m.time)
	return append(binary.AppendUvarint(b, uint64(len(m.series))), m.series...)
}

// streamAppendFrame codes blocks that start at off as the next frame of a chain: magic, length of what follows, off, the
// blocks, the mark after them, and the SHA-256 of the chain so far and all of that.
func streamAppendFrame(b []byte, off int64, blocks []streamBlock, end streamMark, chain *[32]byte) []byte {
	p := binary.AppendUvarint(nil, uint64(off))
	p = append(p, byte(len(blocks)))
	for _, k := range blocks {
		p = binary.AppendUvarint(p, uint64(k.size))
		p = binary.AppendUvarint(p, uint64(k.records))
		flags := byte(len(k.spans))
		if k.undated {
			flags |= 16
		}
		if k.any {
			flags |= 32
		}
		p = streamAppendMark(append(p, flags), k.begin)
		last := int64(0)
		for _, s := range k.spans {
			p = binary.AppendUvarint(binary.AppendVarint(p, s.lo-last), uint64(s.hi-s.lo))
			last = s.hi
		}
		p = append(binary.AppendUvarint(p, uint64(k.set.n)), byte(k.set.p))
		p = append(binary.AppendUvarint(p, uint64(len(k.set.bits))), k.set.bits...)
		p = append(p, k.sum[:]...)
	}
	p = streamAppendMark(p, end)
	b = append(b, streamIndexMagic...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(p)+32))
	*chain = sha256.Sum256(append(chain[:], p...))
	return append(append(b, p...), chain[:]...)
}

// streamDecoder reads a frame's payload; a wrong length anywhere sets bad.
type streamDecoder struct {
	b   []byte
	bad bool
}

func (d *streamDecoder) take(n uint64) []byte {
	if n > uint64(len(d.b)) {
		d.b, d.bad = nil, true
		return nil
	}
	p := d.b[:n:n]
	d.b = d.b[n:]
	return p
}

func (d *streamDecoder) byte() byte {
	if p := d.take(1); p != nil {
		return p[0]
	}
	return 0
}

func (d *streamDecoder) uvarint() uint64 {
	v, n := binary.Uvarint(d.b)
	if d.bad = d.bad || n <= 0; d.bad {
		return 0
	}
	d.b = d.b[n:]
	return v
}

func (d *streamDecoder) varint() int64 {
	u := d.uvarint()
	return int64(u>>1) ^ -int64(u&1)
}

func (d *streamDecoder) mark() (m streamMark) {
	switch d.byte() {
	case 0:
	case 1:
		m = streamMark{true, d.varint(), nil}
		n := d.uvarint()
		d.bad = d.bad || n > streamMaxSeries
		m.series = d.take(n)
	default:
		d.bad = true
	}
	return m
}

// streamFrames reads an index: its blocks up to the byte limit of the segment (-1: all). It checks the chain, and returns
// where the frames end in the index and in the segment, the last link and the mark there.
func streamFrames(b []byte, chain [32]byte, limit int64) (blocks []streamBlock, at int, done int64, link [32]byte, end streamMark, err error) {
	bad := func() ([]streamBlock, int, int64, [32]byte, streamMark, error) {
		return nil, at, done, chain, end, fmt.Errorf("%w: a damaged frame at %d", errStreamIndex, at)
	}
	for at < len(b) && (limit < 0 || done < limit) {
		rest := b[at:]
		if len(rest) < 8 || string(rest[:4]) != streamIndexMagic {
			return bad()
		}
		n := uint64(binary.LittleEndian.Uint32(rest[4:]))
		if n < 32 || n > uint64(len(rest)-8) {
			return bad()
		}
		p := rest[8 : 8+n-32]
		sum := sha256.Sum256(append(chain[:], p...))
		if !bytes.Equal(sum[:], rest[8+n-32:8+n]) {
			return bad()
		}
		d := &streamDecoder{b: p}
		if d.uvarint() != uint64(done) {
			return bad()
		}
		for range d.byte() {
			k := streamBlock{off: done}
			size, records := d.uvarint(), d.uvarint()
			flags := d.byte()
			k.begin = d.mark()
			if size == 0 || size > 1<<40 || records > size || flags&15 > streamIntervals {
				return bad()
			}
			k.size, k.records, k.undated, k.any = int64(size), int64(records), flags&16 != 0, flags&32 != 0
			last := int64(0)
			for range flags & 15 {
				lo := last + d.varint()
				hi := lo + int64(d.uvarint())
				if hi < lo {
					return bad()
				}
				k.spans, last = append(k.spans, streamSpan{lo, hi}), hi
			}
			set := d.uvarint()
			k.set.p = uint(d.byte())
			k.set.bits = d.take(d.uvarint())
			copy(k.sum[:], d.take(32))
			if d.bad || set > 8*uint64(len(k.set.bits)) || k.set.p > 32 {
				return bad()
			}
			k.set.n = int(set)
			blocks = append(blocks, k)
			done += k.size
		}
		if end = d.mark(); d.bad || len(d.b) > 0 {
			return bad()
		}
		chain = sum
		at += 8 + int(n)
	}
	return blocks, at, done, chain, end, nil
}

// ---- the catalog ----

type streamHeader struct {
	Version int        `json:"zeros3_stream"`
	ID      string     `json:"id"`
	Rule    streamRule `json:"rule"`
	Segment int64      `json:"segment_bytes"`
	Block   int64      `json:"block_bytes"`
}

// streamSegment is a closed segment. Index is the last link of its index's chain, which covers every byte.
type streamSegment struct {
	Base    int64       `json:"base"`
	Size    int64       `json:"size"`
	Records int64       `json:"records"`
	Index   string      `json:"index"`
	Times   [][2]int64  `json:"times,omitempty"` // microseconds
	Undated bool        `json:"undated,omitempty"`
	Last    *streamLast `json:"last,omitempty"` // the record that the next segment may go on with
}

type streamLast struct {
	Time   int64  `json:"time"`
	Series []byte `json:"series,omitempty"`
}

func (l *streamLast) mark() streamMark {
	if l == nil {
		return streamMark{}
	}
	return streamMark{true, l.Time, l.Series}
}

// streamPin keeps [Start, End) and proves it: what lies in closed segments by their rows, the rest by a link of the open
// one's chain that covers Covered bytes of it, and the SHA-256 of the bytes after those.
type streamPin struct {
	Name    string `json:"name"`
	Start   int64  `json:"start"`
	End     int64  `json:"end"`
	Covered int64  `json:"covered,omitempty"`
	Link    string `json:"link,omitempty"`
	Rest    string `json:"rest,omitempty"`
	Digest  string `json:"digest"`
}

type streamRow struct {
	Segment *streamSegment `json:"segment,omitempty"`
	Pin     *streamPin     `json:"pin,omitempty"`
	Unpin   string         `json:"unpin,omitempty"`
	Start   *int64         `json:"start,omitempty"` // what lies before is gone, or going
	Last    *streamLast    `json:"last,omitempty"`  // with Start: the record that the line there may go on with
}

type streamCatalog struct {
	streamHeader
	parser *streamParser
	start  int64
	begin  streamMark // of the record that the first line may go on with
	end    int64      // of the closed segments: the open one's offset
	segs   []streamSegment
	pins   []streamPin
	size   int64 // of the object
	etag   string
}

func parseStreamCatalog(b []byte) (*streamCatalog, error) {
	bad := func(n int, why any) (*streamCatalog, error) {
		return nil, fmt.Errorf("%w: line %d: %v", errStreamCatalog, n, why)
	}
	c := &streamCatalog{size: int64(len(b))}
	n := 0
	for len(b) > 0 {
		n++
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			return bad(n, "it has no end")
		}
		d := json.NewDecoder(bytes.NewReader(b[:i]))
		d.DisallowUnknownFields()
		b = b[i+1:]
		if n == 1 {
			if err := d.Decode(&c.streamHeader); err != nil {
				return bad(n, err)
			}
			if c.Version != streamCatalogVersion {
				return nil, fmt.Errorf("stream: the catalog has version %d; this program reads %d", c.Version, streamCatalogVersion)
			}
			if err := c.streamHeader.check(); err != nil {
				return bad(n, err)
			}
			var err error
			if c.parser, err = newStreamParser(c.Rule); err != nil {
				return bad(n, err)
			}
			continue
		}
		var r streamRow
		if err := d.Decode(&r); err != nil {
			return bad(n, err)
		}
		if err := c.apply(r); err != nil {
			return bad(n, err)
		}
	}
	if n == 0 {
		return bad(0, "empty")
	}
	return c, nil
}

func (h *streamHeader) check() error {
	if h.Block < 1<<10 || h.Block > 16<<20 || h.Segment < h.Block || h.Segment > 1<<30 {
		return errors.New("blocks have 1 KiB to 16 MiB, segments a block to 1 GiB")
	}
	return nil
}

func (c *streamCatalog) apply(r streamRow) error {
	switch {
	case r.Segment != nil:
		s := *r.Segment
		if s.Size < c.Segment || s.Size > 1<<40 || len(s.Index) != 64 {
			return errors.New("not a closed segment")
		}
		if s.Base != c.end {
			return fmt.Errorf("segment %d does not follow %d", s.Base, c.end)
		}
		c.segs, c.end = append(c.segs, s), s.Base+s.Size
	case r.Pin != nil:
		if c.pin(r.Pin.Name) != nil || r.Pin.Start > r.Pin.End || r.Pin.Start < c.start {
			return errors.New("not a pin")
		}
		c.pins = append(c.pins, *r.Pin)
	case r.Unpin != "":
		c.pins = slices.DeleteFunc(c.pins, func(p streamPin) bool { return p.Name == r.Unpin })
	case r.Start != nil:
		if *r.Start < c.start {
			return errors.New("the start goes back")
		}
		c.start, c.begin = *r.Start, r.Last.mark()
		c.end = max(c.end, c.start)
	default:
		return errors.New("an empty row")
	}
	return nil
}

func (c *streamCatalog) pin(name string) *streamPin {
	for i := range c.pins {
		if c.pins[i].Name == name {
			return &c.pins[i]
		}
	}
	return nil
}

// live is the closed segments that retention has left.
func (c *streamCatalog) live() []streamSegment {
	i, _ := slices.BinarySearchFunc(c.segs, c.start, func(s streamSegment, at int64) int { return cmp.Compare(s.Base, at) })
	return c.segs[i:]
}

// before is the mark that the bytes at base, where a segment begins, go on with.
func (c *streamCatalog) before(base int64) streamMark {
	for i := range c.segs {
		if c.segs[i].Base+c.segs[i].Size == base {
			return c.segs[i].Last.mark()
		}
	}
	return c.begin
}

// digest names what a pin holds, whatever became of the catalog since.
func (c *streamCatalog) digest(p streamPin) string {
	h := sha256.New()
	head, _ := json.Marshal(c.streamHeader)
	fmt.Fprintf(h, "zeros3 stream pin\n%s\n%d %d\n", head, p.Start, p.End)
	for _, s := range c.segs {
		if s.Base >= p.Start && s.Base+s.Size <= p.End {
			fmt.Fprintf(h, "%d %d %s\n", s.Base, s.Size, s.Index)
		}
	}
	fmt.Fprintf(h, "%d %s %s\n", p.Covered, p.Link, p.Rest)
	return hex.EncodeToString(h.Sum(nil))
}

// ---- requests ----

// StreamStats counts what a command asked of the server and what it used.
type StreamStats struct {
	Requests     int64 `json:"requests"`
	CatalogBytes int64 `json:"catalog_bytes"`
	IndexBytes   int64 `json:"index_bytes"`
	DataBytes    int64 `json:"data_bytes"` // fetched from segments
	Segments     int64 `json:"segments"`   // whose index was read
	Blocks       int64 `json:"blocks"`     // read
	BlocksUnused int64 `json:"blocks_unused"`
	Unindexed    int64 `json:"unindexed_bytes"` // scanned without an index
	Records      int64 `json:"records"`
	Bytes        int64 `json:"bytes"` // written out
	Start        int64 `json:"start"`
	End          int64 `json:"end"`
}

type streamClient struct {
	cfg    syncClientConfig // Bucket set, Key empty
	prefix string           // ends with /, or is empty
	ops    bool             // the server keeps operation receipts
	window int
	stats  StreamStats
}

func newStreamClient(cfg syncClientConfig, uri string) (*streamClient, error) {
	rest, ok := strings.CutPrefix(uri, "s3://")
	bucket, prefix, _ := strings.Cut(rest, "/")
	if !ok || bucket == "" || prefix == "" {
		return nil, fmt.Errorf("stream: %q is not s3://BUCKET/STREAM", uri)
	}
	cfg.Bucket = bucket
	return &streamClient{cfg: cfg, prefix: strings.TrimSuffix(prefix, "/") + "/"}, nil
}

func (c *streamClient) key(kind string, base int64) string {
	return fmt.Sprintf("%s%s/%020d", c.prefix, kind, base)
}

// writes asks the server for what writing needs.
func (c *streamClient) writes() error {
	d, err := discoverZeroS3Sync(c.cfg)
	if err != nil {
		return err
	}
	if !d.AppendWriteOffset {
		return errors.New("stream: the server does not announce appends (append_write_offset), so nothing was sent")
	}
	c.ops, c.window = d.OperationWindow > 0, d.AppendWindow
	return nil
}

// get reads an object, or n bytes of it from off on (n < 0: all). size is the whole object's; a missing object, and a range
// that starts at or after the end, give no bytes and ok false.
func (c *streamClient) get(ctx context.Context, key string, off, n int64, count *int64) (b []byte, size int64, etag string, ok bool, err error) {
	h := map[string]string{}
	if n >= 0 {
		h["Range"] = fmt.Sprintf("bytes=%d-%d", off, off+n-1)
	}
	atomic.AddInt64(&c.stats.Requests, 1)
	resp, b, err := c.cfg.signAndDoLimit(ctx, http.MethodGet, syncObjectPath(c.cfg.Bucket, key), nil, h, 1<<30+1<<20)
	if err != nil {
		return nil, 0, "", false, err
	}
	size = int64(len(b))
	switch resp.StatusCode {
	case http.StatusNotFound:
		return nil, -1, "", false, nil
	case http.StatusRequestedRangeNotSatisfiable:
		return nil, 0, "", false, nil
	case http.StatusPartialContent:
		_, total, _ := strings.Cut(resp.Header.Get("Content-Range"), "/")
		if size, err = strconv.ParseInt(total, 10, 64); err != nil || int64(len(b)) != min(n, size-off) {
			return nil, 0, "", false, fmt.Errorf("stream: %s: a wrong range came back", key)
		}
	case http.StatusOK:
		if n >= 0 {
			return nil, 0, "", false, fmt.Errorf("stream: %s: the server ignores ranges", key)
		}
	default:
		return nil, 0, "", false, fmt.Errorf("stream: %s: %w", key, nativeError(resp, b))
	}
	atomic.AddInt64(count, int64(len(b)))
	return b, size, resp.Header.Get("Etag"), true, nil
}

// extend appends b to an object at off, once. etag is the object's ("" for a new one).
func (c *streamClient) extend(ctx context.Context, key string, off int64, etag string, b []byte) (string, error) {
	cfg := c.cfg
	cfg.Key = key
	h := map[string]string{appendOffsetHeader: strconv.FormatInt(off, 10)}
	if c.ops {
		h[operationIDHeader] = newUUIDv7()
	} else {
		h[appendIDHeader] = newUUIDv7()
	}
	if etag != "" {
		h["If-Match"] = etag
	} else {
		h["If-None-Match"] = "*"
	}
	q := url.Values{"bucket": {cfg.Bucket}, "key": {key}}
	atomic.AddInt64(&c.stats.Requests, 1)
	resp, data, err := cfg.signAndDo(ctx, http.MethodPut, zeros3AppendPath+"?"+strings.ReplaceAll(q.Encode(), "+", "%20"), b, h)
	if err != nil {
		return "", fmt.Errorf("stream: %s: outcome unknown (no reply): %w", key, err)
	}
	if resp.StatusCode == http.StatusPreconditionFailed || resp.StatusCode == http.StatusConflict || resp.StatusCode == http.StatusBadRequest && bytes.Contains(data, []byte("InvalidWriteOffset")) {
		return "", fmt.Errorf("%w: %s", errStreamConflict, key)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("stream: %s: %w", key, nativeError(resp, data))
	}
	return resp.Header.Get("Etag"), nil
}

var errNoStream = errors.New("stream: there is no such stream")

func (c *streamClient) catalog(ctx context.Context) (*streamCatalog, error) {
	b, _, etag, ok, err := c.get(ctx, c.prefix+"catalog", 0, -1, &c.stats.CatalogBytes)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: s3://%s/%s", errNoStream, c.cfg.Bucket, c.prefix)
	}
	cat, err := parseStreamCatalog(b)
	if err != nil {
		return nil, err
	}
	cat.etag = etag
	return cat, nil
}

func streamLine(v any) []byte {
	b, _ := json.Marshal(v)
	return append(b, '\n')
}

// commit appends the row that change makes from the current catalog, and looks again when somebody else was first. A nil
// row leaves it as it is.
func (c *streamClient) commit(ctx context.Context, change func(*streamCatalog) (*streamRow, error)) (*streamCatalog, error) {
	for try := 0; ; try++ {
		cat, err := c.catalog(ctx)
		if err != nil {
			return nil, err
		}
		row, err := change(cat)
		if err != nil || row == nil {
			return cat, err
		}
		line := streamLine(row)
		if err := cat.apply(*row); err != nil {
			return nil, fmt.Errorf("stream: this would not make a catalog: %w", err)
		}
		etag, err := c.extend(ctx, c.prefix+"catalog", cat.size, cat.etag, line)
		if err == nil {
			cat.size, cat.etag = cat.size+int64(len(line)), etag
			return cat, nil
		}
		if !errors.Is(err, errStreamConflict) || try >= 10 {
			return nil, err
		}
	}
}

// ---- appending ----

// StreamAppendConfig is one run of `zeros3 stream append`.
type StreamAppendConfig struct {
	Rule    streamRule
	Segment int64
	Block   int64
	Batch   int
	At      int64           // the stream must end here (-1: wherever it does)
	Acked   func(end int64) // called when the stream is durable up to end
}

// streamOpenLog is the segment that takes appends, as a writer keeps it.
type streamOpenLog struct {
	base, size int64
	etag       string
	x          *streamIndexer
	idxSize    int64
	idxTag     string
}

// open finds the open segment, closing full ones, and continues its index over what it does not cover yet.
func (c *streamClient) open(ctx context.Context, cat *streamCatalog) (*streamCatalog, *streamOpenLog, error) {
	for {
		o, err := c.openLog(ctx, cat)
		if err != nil {
			return nil, nil, err
		}
		if o.size < cat.Segment {
			return cat, o, nil
		}
		if cat, err = c.closeLog(ctx, cat, o); err != nil {
			return nil, nil, err
		}
	}
}

func (c *streamClient) openLog(ctx context.Context, cat *streamCatalog) (*streamOpenLog, error) {
	o := &streamOpenLog{base: cat.end, x: cat.indexer(cat.parser, cat.end, cat.before(cat.end))}
	idx, size, etag, _, err := c.get(ctx, c.key("idx", o.base), 0, -1, &c.stats.IndexBytes)
	if err != nil {
		return nil, err
	}
	o.idxSize, o.idxTag = max(size, 0), etag
	blocks, _, _, link, end, err := streamFrames(idx, o.x.chain, -1)
	if err != nil {
		return nil, fmt.Errorf("%w (zeros3 stream verify -repair makes it again)", err)
	}
	if len(blocks) > 0 {
		o.x.took(blocks)
		o.x.chain, o.x.mark = link, end
	}
	for o.size = o.x.done; ; {
		b, size, etag, ok, err := c.get(ctx, c.key("log", o.base), o.size, 4<<20, &c.stats.DataBytes)
		if err != nil {
			return nil, err
		}
		if !ok { // nothing after what is known; its ETag is still needed
			if o.size > 0 {
				if _, size, etag, ok, err = c.get(ctx, c.key("log", o.base), o.size-1, 1, &c.stats.DataBytes); err != nil {
					return nil, err
				} else if !ok || size != o.size {
					return nil, fmt.Errorf("%w: segment %d is shorter than its index", errStreamIndex, o.base)
				}
				o.etag = etag
			}
			break
		}
		if n := bytes.LastIndexByte(b, '\n') + 1; n < len(b) {
			if o.size+int64(len(b)) == size {
				return nil, fmt.Errorf("stream: segment %d does not end with a line", o.base)
			} else if n == 0 {
				return nil, fmt.Errorf("stream: a line of segment %d is longer than %d bytes", o.base, streamMaxLine)
			} else {
				b = b[:n]
			}
		}
		o.x.add(b)
		if o.size += int64(len(b)); o.size == size {
			o.etag = etag
			break
		}
	}
	return o, c.flush(ctx, o)
}

// flush appends the frames that are complete.
func (c *streamClient) flush(ctx context.Context, o *streamOpenLog) error {
	if len(o.x.frames) == 0 {
		return nil
	}
	b := bytes.Join(o.x.frames, nil)
	etag, err := c.extend(ctx, c.key("idx", o.base), o.idxSize, o.idxTag, b)
	if err != nil {
		return err
	}
	o.idxSize, o.idxTag, o.x.frames = o.idxSize+int64(len(b)), etag, nil
	return nil
}

// closeLog ends the index of a full segment and enters it into the catalog.
func (c *streamClient) closeLog(ctx context.Context, cat *streamCatalog, o *streamOpenLog) (*streamCatalog, error) {
	o.x.finish()
	if err := c.flush(ctx, o); err != nil {
		return nil, err
	}
	row := o.x.row(o.base)
	return c.commit(ctx, func(now *streamCatalog) (*streamRow, error) {
		if i := slices.IndexFunc(now.segs, func(s streamSegment) bool { return s.Base == o.base && s.Index == row.Index }); now.ID == cat.ID && i >= 0 {
			return nil, nil // another process did
		}
		if now.ID != cat.ID || now.end != o.base {
			return nil, fmt.Errorf("%w: segment %d is closed already", errStreamConflict, o.base)
		}
		return &streamRow{Segment: row}, nil
	})
}

func (x *streamIndexer) row(base int64) *streamSegment {
	s := &streamSegment{Base: base, Size: x.done, Records: x.records, Index: hex.EncodeToString(x.chain[:]), Undated: x.undated}
	for _, t := range x.spans {
		s.Times = append(s.Times, [2]int64{t.lo, t.hi})
	}
	if x.mark.set {
		s.Last = &streamLast{x.mark.time, x.mark.series}
	}
	return s
}

// streamSource hands out whole lines of in until a segment is full; then it says EOF, and goes on after more.
type streamSource struct {
	in    *bufio.Reader
	left  int64 // bytes until the segment is full: the line that reaches it is the last
	eof   bool  // of in
	err   error
	stray int // bytes after the last line
}

func (s *streamSource) Read(p []byte) (int, error) {
	if s.left <= 0 || s.eof {
		return 0, cmp.Or(s.err, io.EOF)
	}
	b, err := s.in.Peek(1)
	if len(b) > 0 {
		b, _ = s.in.Peek(min(s.in.Buffered(), len(p)))
	}
	if int64(len(b)) >= s.left {
		if i := bytes.IndexByte(b[s.left-1:], '\n'); i >= 0 {
			b = b[:s.left+int64(i)]
			n := copy(p, b)
			s.in.Discard(n)
			s.left = 0
			return n, io.EOF
		}
	}
	n := copy(p, b)
	s.in.Discard(n)
	s.left = max(1, s.left-int64(n))
	if n == 0 && err != nil {
		if s.eof = true; err != io.EOF {
			s.err = err
		}
		return 0, err
	}
	return n, nil
}

// streamAppend adds the lines of in to a stream, which the first call makes.
func (c *streamClient) append(ctx context.Context, in io.Reader, cfg StreamAppendConfig) (end int64, err error) {
	if err := c.writes(); err != nil {
		return 0, err
	}
	cat, err := c.catalog(ctx)
	if errors.Is(err, errNoStream) {
		h := streamHeader{streamCatalogVersion, newUUIDv7(), cfg.Rule, cmp.Or(cfg.Segment, 32<<20), cmp.Or(cfg.Block, 64<<10)}
		if _, err := newStreamParser(h.Rule); err != nil {
			return 0, err
		}
		if err := h.check(); err != nil {
			return 0, err
		}
		if _, err := c.extend(ctx, c.prefix+"catalog", 0, "", streamLine(h)); err != nil && !errors.Is(err, errStreamConflict) {
			return 0, err
		}
		cat, err = c.catalog(ctx)
	}
	if err != nil {
		return 0, err
	}
	if (cfg.Rule != streamRule{}) && cfg.Rule != cat.Rule || cfg.Segment != 0 && cfg.Segment != cat.Segment || cfg.Block != 0 && cfg.Block != cat.Block {
		return 0, fmt.Errorf("stream: it was made with %s; a stream keeps its rule and sizes", bytes.TrimSpace(streamLine(cat.streamHeader)))
	}
	cat, o, err := c.open(ctx, cat)
	if err != nil {
		return 0, err
	}
	if end = o.base + o.size; cfg.At >= 0 && cfg.At != end {
		return end, fmt.Errorf("stream: it ends at %d, not at %d: nothing was sent", end, cfg.At)
	}
	src := &streamSource{in: bufio.NewReaderSize(in, 256<<10)}
	for {
		src.left = cat.Segment - o.size
		if err := c.fill(ctx, cat, o, src, cfg); err != nil {
			return o.base + o.size, err
		}
		end = o.base + o.size
		if o.size < cat.Segment {
			return end, nil
		}
		if cat, err = c.closeLog(ctx, cat, o); err != nil {
			return end, err
		}
		o = &streamOpenLog{base: cat.end, x: cat.indexer(cat.parser, cat.end, cat.before(cat.end))}
	}
}

// fill appends what src gives to the open segment. The index follows on its own, and is complete, as far as whole frames
// go, when fill returns.
func (c *streamClient) fill(ctx context.Context, cat *streamCatalog, o *streamOpenLog, src io.Reader, cfg StreamAppendConfig) error {
	peer := c.cfg
	peer.Key = c.key("log", o.base)
	a := &appendClient{cfg: peer, size: o.size, etag: o.etag, run: newUUIDv7(), window: c.window, receipts: c.ops, lines: true}
	todo := make(chan []byte, 64)
	indexed := make(chan error, 1)
	go func() {
		var failed error
		for b := range todo {
			if failed == nil {
				o.x.add(b)
				failed = c.flush(ctx, o)
			}
		}
		indexed <- failed
	}()
	fresh := o.size == 0
	a.acked = func(b []byte) error {
		if fresh { // a writer that stood still for a whole segment may have made one that was closed and dropped since
			now, err := c.catalog(ctx)
			if err != nil {
				return err
			}
			if fresh = false; now.end != o.base || now.ID != cat.ID {
				return fmt.Errorf("%w: segment %d is not the open one; what was sent there is not in the stream", errStreamConflict, o.base)
			}
		}
		o.size += int64(len(b))
		todo <- b
		if cfg.Acked != nil {
			cfg.Acked(o.base + o.size)
		}
		return nil
	}
	err := a.stream(ctx, src, cmp.Or(cfg.Batch, 256<<10))
	close(todo)
	o.etag = a.etag
	return cmp.Or(err, <-indexed)
}

// ---- reading ----

// StreamQuery selects lines. A zero query is the whole stream.
type StreamQuery struct {
	From, To *int64 // event time in microseconds, From <= t < To
	Series   []string
	Pin      string
	Digest   string // the pin's, from outside
	Warn     func(string)
}

func (q *StreamQuery) selects() bool { return q.From != nil || q.To != nil || len(q.Series) > 0 }

func (q *StreamQuery) inTime(lo, hi int64) bool {
	return (q.To == nil || lo < *q.To) && (q.From == nil || hi >= *q.From)
}

func (q *StreamQuery) spans(s []streamSpan) bool {
	return slices.ContainsFunc(s, func(s streamSpan) bool { return q.inTime(s.lo, s.hi) })
}

func (q *StreamQuery) mark(m streamMark) bool {
	return m.set && q.inTime(m.time, m.time) && (len(q.Series) == 0 || slices.ContainsFunc(q.Series, func(s string) bool { return s == string(m.series) }))
}

// streamPiece is a part of a segment to read: blocks that lie together, or bytes without entries.
type streamPiece struct {
	base, off, size int64
	blocks          []streamBlock
	begin           streamMark // when there are no blocks
	sum             string     // hex, of a piece without blocks that a pin proves
	data            []byte     // read already
	whole           *streamSegment
}

// streamOrder runs jobs, at most ahead at once, and hands their results to emit in order.
func streamOrder[J, T any](ctx context.Context, ahead int, jobs func(yield func(J) bool), run func(context.Context, J) (T, error), emit func(T) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type result struct {
		v   T
		err error
	}
	queue := make(chan chan result, ahead-1)
	go func() {
		defer close(queue)
		jobs(func(j J) bool {
			r := make(chan result, 1)
			select {
			case queue <- r:
			case <-ctx.Done():
				return false
			}
			go func() {
				v, err := run(ctx, j)
				r <- result{v, err}
			}()
			return true
		})
	}()
	for r := range queue {
		v := <-r
		if v.err != nil {
			return v.err
		}
		if err := emit(v.v); err != nil {
			return err
		}
	}
	return ctx.Err()
}

// read writes the selected lines of a stream to w, in the stream's order. Every block is checked against its index entry
// and every index against the catalog; the end of the open segment, which no frame covers yet, is as the server gave it.
func (c *streamClient) read(ctx context.Context, w io.Writer, q StreamQuery) error {
	cat, err := c.catalog(ctx)
	if err != nil {
		return err
	}
	var pin *streamPin
	if q.Pin != "" {
		if pin = cat.pin(q.Pin); pin == nil {
			return fmt.Errorf("stream: there is no pin %q", q.Pin)
		}
		if d := cat.digest(*pin); d != pin.Digest || q.Digest != "" && q.Digest != d {
			return fmt.Errorf("stream: pin %q does not have its digest: the catalog was changed", q.Pin)
		}
	} else if q.Digest != "" {
		return errors.New("stream: a digest belongs to a pin")
	}
	var open []streamPiece
	for {
		o, found, err := c.openPieces(ctx, cat, pin, &q)
		if err != nil {
			return err
		}
		if open = o; found || pin != nil {
			break
		}
		// No open segment: there is none yet, or it was closed and dropped since the catalog was read.
		now, err := c.catalog(ctx)
		if err != nil {
			return err
		}
		if now.end == cat.end {
			break
		}
		cat = now
	}
	c.stats.Start = cat.start
	if pin != nil {
		c.stats.Start, c.stats.End = pin.Start, pin.End
	}
	segs := func(yield func(streamSegment) bool) {
		for _, s := range cat.live() {
			if pin != nil && (s.Base < pin.Start || s.Base+s.Size > pin.End) {
				continue
			}
			if q.selects() && !slices.ContainsFunc(s.Times, func(t [2]int64) bool { return q.inTime(t[0], t[1]) }) {
				continue
			}
			if !yield(s) {
				return
			}
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	pieces := make(chan streamPiece)
	planned := make(chan error, 1)
	go func() {
		defer close(pieces)
		send := func(ps []streamPiece) error {
			for _, p := range ps {
				select {
				case pieces <- p:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			return nil
		}
		err := streamOrder(ctx, streamAhead, segs, func(ctx context.Context, s streamSegment) ([]streamPiece, error) {
			return c.segmentPieces(ctx, cat, s, &q)
		}, send)
		if err == nil {
			err = send(open)
		}
		planned <- err
	}()
	out := bufio.NewWriterSize(w, 1<<20)
	err = streamOrder(ctx, streamAhead, func(yield func(streamPiece) bool) {
		for p := range pieces {
			if !yield(p) {
				return
			}
		}
	}, c.fetch, func(p streamPiece) error { return c.emit(out, cat, p, &q) })
	if err == nil {
		err = <-planned
	}
	return cmp.Or(err, out.Flush())
}

// pieces groups the blocks a query needs into ranged reads.
func (c *streamClient) pieces(base int64, blocks []streamBlock, q *StreamQuery) (out []streamPiece) {
	var want []uint64
	for _, s := range q.Series {
		want = append(want, streamHash([]byte(s)))
	}
	for i, k := range blocks {
		if q.selects() && !(q.spans(k.spans) && (k.any || want == nil || slices.ContainsFunc(want, k.set.has))) {
			continue
		}
		if n := len(out) - 1; n >= 0 {
			// What lies between is read too when that costs less than a request; it is checked like the rest.
			last := &out[n]
			if gap := k.off - last.off - last.size; gap <= streamFetchGap && last.size+gap+k.size <= streamFetchBytes {
				first := i - 1
				for first >= 0 && blocks[first].off >= last.off+last.size {
					first--
				}
				last.blocks = append(last.blocks, blocks[first+1:i+1]...)
				last.size += gap + k.size
				continue
			}
		}
		out = append(out, streamPiece{base: base, off: k.off, size: k.size, blocks: []streamBlock{k}})
	}
	return out
}

// segmentPieces plans the read of a closed segment. Without a usable index all of it is read, and proven whole.
func (c *streamClient) segmentPieces(ctx context.Context, cat *streamCatalog, s streamSegment, q *StreamQuery) ([]streamPiece, error) {
	atomic.AddInt64(&c.stats.Segments, 1)
	idx, _, _, _, err := c.get(ctx, c.key("idx", s.Base), 0, -1, &c.stats.IndexBytes)
	if err != nil {
		return nil, err
	}
	blocks, _, done, link, _, err := streamFrames(idx, cat.chain(s.Base), -1)
	if err != nil || done != s.Size || hex.EncodeToString(link[:]) != s.Index {
		if q.Warn != nil {
			q.Warn(fmt.Sprintf("segment %d has no usable index; it is read whole (zeros3 stream verify -repair makes the index again)", s.Base))
		}
		return []streamPiece{{base: s.Base, size: s.Size, whole: &s}}, nil
	}
	return c.pieces(s.Base, blocks, q), nil
}

// openPieces plans the read of the segment that no row covers: the open one, or the part of a segment that a pin ends in.
func (c *streamClient) openPieces(ctx context.Context, cat *streamCatalog, pin *streamPin, q *StreamQuery) (out []streamPiece, found bool, err error) {
	base, begin := cat.end, cat.before(cat.end)
	if pin != nil {
		base = pin.Start
		for _, s := range cat.live() {
			if s.Base == base && s.Base+s.Size <= pin.End {
				base += s.Size
			}
		}
		begin = cat.before(base)
		if base == pin.End {
			return nil, true, nil
		}
	}
	idx, _, _, _, err := c.get(ctx, c.key("idx", base), 0, -1, &c.stats.IndexBytes)
	if err != nil {
		return nil, false, err
	}
	limit := int64(-1)
	if pin != nil {
		limit = pin.Covered
	}
	blocks, _, done, link, end, err := streamFrames(idx, cat.chain(base), limit)
	if err == nil && pin != nil && (done != pin.Covered || hex.EncodeToString(link[:]) != pin.Link) {
		err = fmt.Errorf("%w: segment %d, pin %q", errStreamIndex, base, pin.Name)
	}
	if err != nil {
		return nil, false, err
	}
	if len(blocks) > 0 {
		c.stats.Segments++
		begin = end
	}
	out = c.pieces(base, blocks, q)
	rest := streamPiece{base: base, off: done, begin: begin}
	for at := done; pin == nil || at < pin.End-base; {
		n := int64(4 << 20)
		if pin != nil {
			n = min(n, pin.End-base-at)
		}
		b, size, _, ok, err := c.get(ctx, c.key("log", base), at, n, &c.stats.DataBytes)
		if err != nil {
			return nil, false, err
		}
		found = found || size >= 0
		if ok {
			rest.data = append(rest.data, b...)
			at += int64(len(b))
		}
		if c.stats.End = base + at; !ok || at == size {
			break
		}
	}
	if pin != nil {
		if rest.sum = pin.Rest; int64(len(rest.data)) != pin.End-base-done {
			return nil, false, fmt.Errorf("%w: segment %d is shorter than pin %q", errStreamBytes, base, pin.Name)
		}
	}
	if rest.size = int64(len(rest.data)); rest.size > 0 {
		c.stats.Unindexed += rest.size
		out = append(out, rest)
	}
	return out, found || done > 0, nil
}

func (c *streamClient) fetch(ctx context.Context, p streamPiece) (streamPiece, error) {
	if p.data != nil {
		return p, nil
	}
	b, _, _, ok, err := c.get(ctx, c.key("log", p.base), p.off, p.size, &c.stats.DataBytes)
	if err != nil {
		return p, err
	}
	if !ok || int64(len(b)) != p.size {
		return p, fmt.Errorf("stream: segment %d is gone or shorter than its index: retention may have dropped it since this read began", p.base)
	}
	p.data = b
	return p, nil
}

func (c *streamClient) emit(w io.Writer, cat *streamCatalog, p streamPiece, q *StreamQuery) error {
	if p.whole != nil {
		x := cat.indexer(cat.parser, p.base, cat.before(p.base))
		x.add(p.data)
		if x.finish(); x.done != p.size || hex.EncodeToString(x.chain[:]) != p.whole.Index {
			return fmt.Errorf("%w: segment %d", errStreamBytes, p.base)
		}
		c.stats.Unindexed += p.size
		return c.filter(w, cat.parser, p.data, cat.before(p.base), q)
	}
	if p.blocks == nil {
		if s := sha256.Sum256(p.data); p.sum != "" && hex.EncodeToString(s[:]) != p.sum {
			return fmt.Errorf("%w: segment %d at %d", errStreamBytes, p.base, p.off)
		}
		return c.filter(w, cat.parser, p.data, p.begin, q)
	}
	for _, k := range p.blocks {
		b := p.data[k.off-p.off:][:k.size]
		if sha256.Sum256(b) != k.sum {
			return fmt.Errorf("%w: segment %d at %d", errStreamBytes, p.base, k.off)
		}
		c.stats.Blocks++
		before := c.stats.Bytes
		if err := c.filter(w, cat.parser, b, k.begin, q); err != nil {
			return err
		}
		if c.stats.Bytes == before {
			c.stats.BlocksUnused++
		}
	}
	return nil
}

// filter writes the lines of b that q selects; m is the mark b begins with.
func (c *streamClient) filter(w io.Writer, p *streamParser, b []byte, m streamMark, q *StreamQuery) error {
	out := func(b []byte) error {
		c.stats.Bytes += int64(len(b))
		_, err := w.Write(b)
		return err
	}
	if !q.selects() {
		return out(b)
	}
	from, at := -1, 0 // of the selected lines that lie together
	sel := q.mark(m)
	for at < len(b) {
		n := bytes.IndexByte(b[at:], '\n') + 1
		if n == 0 {
			n = len(b) - at
		}
		if now, ok := p.line(bytes.TrimSuffix(b[at:at+n], []byte("\n"))); ok {
			if sel = q.mark(now); sel {
				c.stats.Records++
			}
		}
		if sel && from < 0 {
			from = at
		} else if !sel && from >= 0 {
			if err := out(b[from:at]); err != nil {
				return err
			}
			from = -1
		}
		at += n
	}
	if from >= 0 {
		return out(b[from:])
	}
	return nil
}

// ---- pins, retention, checks ----

// pin keeps everything from the segment that holds the first time from (nil: the start) up to the present end.
func (c *streamClient) pin(ctx context.Context, name string, from *int64) (*streamPin, error) {
	if err := c.writes(); err != nil {
		return nil, err
	}
	var p streamPin
	_, err := c.commit(ctx, func(cat *streamCatalog) (*streamRow, error) {
		if cat.pin(name) != nil {
			return nil, fmt.Errorf("stream: pin %q exists", name)
		}
		p = streamPin{Name: name, Start: cat.start, End: cat.end}
		if q := (&StreamQuery{From: from}); from != nil {
			p.Start = cat.end
			for _, s := range slices.Backward(cat.live()) {
				if slices.ContainsFunc(s.Times, func(t [2]int64) bool { return q.inTime(t[0], t[1]) }) {
					p.Start = s.Base
				}
			}
		}
		idx, _, _, _, err := c.get(ctx, c.key("idx", cat.end), 0, -1, &c.stats.IndexBytes)
		if err != nil {
			return nil, err
		}
		_, _, done, link, _, err := streamFrames(idx, cat.chain(cat.end), -1)
		if err != nil {
			return nil, err
		}
		h, size := sha256.New(), done
		for {
			b, total, _, ok, err := c.get(ctx, c.key("log", cat.end), size, 4<<20, &c.stats.DataBytes)
			if err != nil {
				return nil, err
			}
			if !ok {
				break
			}
			h.Write(b)
			if size += int64(len(b)); size == total {
				break
			}
		}
		if p.End += size; size > 0 {
			p.Covered, p.Link, p.Rest = done, hex.EncodeToString(link[:]), hex.EncodeToString(h.Sum(nil))
		}
		p.Digest = cat.digest(p)
		return &streamRow{Pin: &p}, nil
	})
	return &p, err
}

func (c *streamClient) unpin(ctx context.Context, name string) error {
	if err := c.writes(); err != nil {
		return err
	}
	_, err := c.commit(ctx, func(cat *streamCatalog) (*streamRow, error) {
		if cat.pin(name) == nil {
			return nil, fmt.Errorf("stream: there is no pin %q", name)
		}
		return &streamRow{Unpin: name}, nil
	})
	return err
}

// StreamRetention is what a retention step did, or would do.
type StreamRetention struct {
	Start    int64  `json:"start"`
	Segments int    `json:"segments"`
	Bytes    int64  `json:"bytes"`
	HeldBy   string `json:"held_by,omitempty"` // a pin without which more would go
}

// retain drops closed segments from the front: those whose every time is before before, or that leave keep bytes in
// closed ones. The new start is committed first, then the objects go, then the catalog forgets them; a step that was
// interrupted is ended by the next.
func (c *streamClient) retain(ctx context.Context, before *int64, keep int64, dry bool) (res StreamRetention, err error) {
	if err := c.writes(); err != nil {
		return res, err
	}
	cat, err := c.commit(ctx, func(cat *streamCatalog) (*streamRow, error) {
		res = StreamRetention{Start: cat.start}
		n, live := 0, cat.live()
		for i, s := range live {
			if before != nil && slices.ContainsFunc(s.Times, func(t [2]int64) bool { return t[1] >= *before }) || keep >= 0 && cat.end-s.Base-s.Size < keep {
				break
			}
			if len(s.Times) > 0 || keep >= 0 { // one without any time goes when a later one does
				n = i + 1
			}
		}
		for i, s := range live[:n] {
			if p := slices.IndexFunc(cat.pins, func(p streamPin) bool { return p.Start < s.Base+s.Size }); p >= 0 {
				n, res.HeldBy = i, cat.pins[p].Name
				break
			}
		}
		if n == 0 {
			return nil, nil
		}
		last := live[n-1]
		for _, s := range live[:n] {
			res.Bytes += s.Size
		}
		res.Segments, res.Start = n, last.Base+last.Size
		if dry {
			return nil, nil
		}
		return &streamRow{Start: &res.Start, Last: last.Last}, nil
	})
	if err != nil || dry {
		return res, err
	}
	for {
		gone := len(cat.segs) - len(cat.live())
		if gone == 0 {
			return res, nil
		}
		for _, s := range cat.segs[:gone] {
			for _, kind := range []string{"log", "idx"} {
				resp, b, err := c.cfg.signAndDo(ctx, http.MethodDelete, syncObjectPath(c.cfg.Bucket, c.key(kind, s.Base)), nil, nil)
				if err != nil {
					return res, err
				}
				if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
					return res, fmt.Errorf("stream: DELETE %s: %w", c.key(kind, s.Base), nativeError(resp, b))
				}
			}
		}
		resp, b, err := c.cfg.signAndDo(ctx, http.MethodPut, syncObjectPath(c.cfg.Bucket, c.prefix+"catalog"), cat.bytes(), map[string]string{"If-Match": cat.etag})
		if err != nil {
			return res, err
		}
		if resp.StatusCode == http.StatusOK {
			return res, nil
		}
		if resp.StatusCode != http.StatusPreconditionFailed && resp.StatusCode != http.StatusConflict {
			return res, fmt.Errorf("stream: catalog: %w", nativeError(resp, b))
		}
		if cat, err = c.catalog(ctx); err != nil {
			return res, err
		}
	}
}

// bytes is the catalog without what no longer counts.
func (c *streamCatalog) bytes() []byte {
	b := streamLine(c.streamHeader)
	if c.start > 0 {
		row := streamRow{Start: &c.start}
		if c.begin.set {
			row.Last = &streamLast{c.begin.time, c.begin.series}
		}
		b = append(b, streamLine(row)...)
	}
	for _, s := range c.live() {
		b = append(b, streamLine(streamRow{Segment: &s})...)
	}
	for _, p := range c.pins {
		b = append(b, streamLine(streamRow{Pin: &p})...)
	}
	return b
}

// StreamVerification is what stream verify found.
type StreamVerification struct {
	Segments int      `json:"segments"`
	Bytes    int64    `json:"bytes"`
	Indexed  int64    `json:"indexed_bytes"`
	Repaired int      `json:"repaired"`
	Problems []string `json:"problems,omitempty"`
}

// verify reads the whole stream, makes every index again and compares. repair stores the ones that are missing or wrong.
func (c *streamClient) verify(ctx context.Context, repair bool) (v StreamVerification, err error) {
	cat, err := c.catalog(ctx)
	if err != nil {
		return v, err
	}
	check := func(base int64, row *streamSegment) error {
		x := cat.indexer(cat.parser, base, cat.before(base))
		size := int64(0)
		var rest []byte
		for row == nil || size < row.Size {
			b, total, _, ok, err := c.get(ctx, c.key("log", base), size, 4<<20, &c.stats.DataBytes)
			if err != nil {
				return err
			}
			if !ok {
				break
			}
			size += int64(len(b))
			b = append(rest, b...)
			n := bytes.LastIndexByte(b, '\n') + 1
			x.add(b[:n])
			rest = bytes.Clone(b[n:])
			if size == total {
				break
			}
		}
		if row == nil && size == 0 {
			return nil
		}
		v.Segments++
		v.Bytes += size
		if row != nil {
			if x.finish(); len(rest) > 0 || size != row.Size || x.done != size || hex.EncodeToString(x.chain[:]) != row.Index {
				v.Problems = append(v.Problems, fmt.Sprintf("segment %d: its bytes are not those that were closed", base))
				return nil
			}
		}
		idx, _, _, _, err := c.get(ctx, c.key("idx", base), 0, -1, &c.stats.IndexBytes)
		if err != nil {
			return err
		}
		want := bytes.Join(x.frames, nil)
		if bytes.Equal(idx, want) || row == nil && bytes.HasPrefix(want, idx) {
			_, _, done, _, _, err := streamFrames(idx, cat.chain(base), -1)
			v.Indexed += done
			return err
		}
		if !repair {
			v.Problems = append(v.Problems, fmt.Sprintf("segment %d: its index is missing or damaged", base))
			return nil
		}
		resp, b, err := c.cfg.signAndDo(ctx, http.MethodPut, syncObjectPath(c.cfg.Bucket, c.key("idx", base)), want, nil)
		if err != nil {
			return err
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("stream: %s: %w", c.key("idx", base), nativeError(resp, b))
		}
		v.Repaired++
		v.Indexed += x.done
		return nil
	}
	for _, s := range cat.live() {
		if err := check(s.Base, &s); err != nil {
			return v, err
		}
	}
	if err := check(cat.end, nil); err != nil {
		return v, err
	}
	for _, p := range cat.pins {
		if cat.digest(p) != p.Digest {
			v.Problems = append(v.Problems, fmt.Sprintf("pin %q does not have its digest", p.Name))
		} else if err := (&streamClient{cfg: c.cfg, prefix: c.prefix}).read(ctx, io.Discard, StreamQuery{Pin: p.Name}); err != nil {
			v.Problems = append(v.Problems, fmt.Sprintf("pin %q: %v", p.Name, err))
		}
	}
	return v, nil
}

// StreamStatus describes a stream.
type StreamStatus struct {
	streamHeader
	Start    int64       `json:"start"`
	End      int64       `json:"end"`
	Closed   int         `json:"closed_segments"`
	Open     int64       `json:"open_segment"`
	Records  int64       `json:"closed_records"`
	Times    [][2]string `json:"closed_times,omitempty"`
	Pins     []streamPin `json:"pins,omitempty"`
	Unlisted int         `json:"segments_to_drop,omitempty"` // an interrupted retention step
}

func (c *streamClient) status(ctx context.Context) (*StreamStatus, error) {
	cat, err := c.catalog(ctx)
	if err != nil {
		return nil, err
	}
	s := &StreamStatus{streamHeader: cat.streamHeader, Start: cat.start, End: cat.end, Open: cat.end, Closed: len(cat.live()), Pins: cat.pins, Unlisted: len(cat.segs) - len(cat.live())}
	var spans []streamSpan
	for _, g := range cat.live() {
		s.Records += g.Records
		for _, t := range g.Times {
			spans = append(spans, streamSpan{t[0], t[1]})
		}
	}
	for _, t := range streamJoin(spans) {
		s.Times = append(s.Times, [2]string{streamPrint(t.lo), streamPrint(t.hi)})
	}
	_, size, _, ok, err := c.get(ctx, c.key("log", cat.end), 0, 1, &c.stats.DataBytes)
	if ok {
		s.End += size
	}
	return s, err
}

func streamPrint(t int64) string {
	return time.UnixMicro(t).UTC().Format("2006-01-02T15:04:05.999999Z")
}

// ---- command ----

const streamUsage = `usage: zeros3 stream COMMAND [flags] s3://BUCKET/STREAM
  append [-match RE | -time FIELD -series FIELD] [-time-format F] FILE|- s3://BUCKET/STREAM
                       add lines, in order; the first call makes the stream and its rule
  read [-from T] [-to T] [-series S]... [-pin NAME [-digest D]] [-o FILE]
                       write the lines, or those selected, in the order they were appended
  status               offsets, closed segments, times and pins
  pin NAME [-from T]   keep what the stream has now, and print a digest that proves it
  unpin NAME
  retain -before T | -keep-bytes N [-dry-run]
                       drop closed segments from the front
  verify [-repair]     read everything and compare it with the index
`

type streamList []string

func (l *streamList) String() string     { return strings.Join(*l, ",") }
func (l *streamList) Set(s string) error { *l = append(*l, s); return nil }

// streamWhen reads a time given by the user: as the stream writes it, or RFC 3339, or a date.
func streamWhen(s, format string) (*int64, error) {
	if s == "" {
		return nil, nil
	}
	for _, f := range []string{format, "", "2006-01-02"} {
		if t, ok := streamTime([]byte(s), f); ok {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("stream: %q is no time: write it as the stream does, or like 2006-01-02T15:04:05Z", s)
}

func runStream(args []string) {
	usage := func() {
		fmt.Fprint(os.Stderr, streamUsage)
		os.Exit(2)
	}
	if len(args) == 0 {
		usage()
	}
	cmd := args[0]
	fail := func(err error) {
		if err != nil {
			fmt.Fprintf(os.Stderr, "zeros3: %v\n", err)
			os.Exit(1)
		}
	}
	f := flag.NewFlagSet("stream "+cmd, flag.ExitOnError)
	endpoint, accessKey, secretKey, region := snapshotClientFlags(f)
	var a StreamAppendConfig
	var from, to, before, output string
	var q StreamQuery
	var acks, stats, dry, repair bool
	keep := int64(-1)
	operands := 1
	switch cmd {
	case "append":
		operands = 2
		f.StringVar(&a.Rule.Match, "match", "", "pattern that finds a record's time, and its series, in groups (?P<time>...) and (?P<series>...)")
		f.StringVar(&a.Rule.Time, "time", "", "JSON lines: the field with the time (a.b for nested ones)")
		f.StringVar(&a.Rule.Series, "series", "", "JSON lines: the field with the series")
		f.StringVar(&a.Rule.TimeFormat, "time-format", "", "unix, unix_ms, unix_us, unix_ns or a Go layout (default: RFC 3339; a space for T, or no zone, is accepted)")
		f.Int64Var(&a.Segment, "segment-bytes", 0, "size at which a segment is closed (default 32 MiB)")
		f.Int64Var(&a.Block, "block-bytes", 0, "size of an indexed block (default 64 KiB)")
		f.IntVar(&a.Batch, "batch-bytes", 256<<10, "most bytes one append carries, but for a longer line")
		f.Int64Var(&a.At, "at", -1, "send nothing unless the stream ends at this offset")
		f.BoolVar(&acks, "acks", false, "print the stream's end after every durable append")
	case "read":
		f.StringVar(&from, "from", "", "first event time")
		f.StringVar(&to, "to", "", "event time to stop before")
		f.Var((*streamList)(&q.Series), "series", "series to read (repeatable)")
		f.StringVar(&q.Pin, "pin", "", "read what this pin holds")
		f.StringVar(&q.Digest, "digest", "", "the pin must have this digest")
		f.StringVar(&output, "o", "", "write to this file (default: standard output)")
		f.BoolVar(&stats, "stats", false, "print what was read to standard error")
	case "pin":
		operands = 2
		f.StringVar(&from, "from", "", "begin with the first segment that holds this event time or a later one")
	case "unpin":
		operands = 2
	case "retain":
		f.StringVar(&before, "before", "", "drop segments whose every event time is before this")
		f.Int64Var(&keep, "keep-bytes", -1, "drop segments while this much is left in closed ones")
		f.BoolVar(&dry, "dry-run", false, "only say what would go")
	case "verify":
		f.BoolVar(&repair, "repair", false, "store missing or damaged indexes again")
	case "status":
	default:
		usage()
	}
	f.Parse(args[1:])
	applyCredentialEnvFallback(f, accessKey, secretKey, region)
	if f.NArg() != operands {
		usage()
	}
	c, err := newStreamClient(syncClientConfig{Endpoint: *endpoint, Region: *region, Creds: Credentials{AccessKeyID: *accessKey, SecretAccessKey: *secretKey}}, f.Arg(operands-1))
	fail(err)
	ctx := context.Background()
	format := ""
	if from+to+before != "" {
		cat, err := c.catalog(ctx)
		fail(err)
		format = cat.Rule.TimeFormat
	}
	q.From, err = streamWhen(from, format)
	fail(err)
	q.To, err = streamWhen(to, format)
	fail(err)
	switch cmd {
	case "append":
		in := os.Stdin
		if name := f.Arg(0); name != "-" {
			in, err = os.Open(name)
			fail(err)
		}
		if a.Batch < 1 || a.Batch > 64<<20 {
			usage()
		}
		if acks {
			a.Acked = func(end int64) { fmt.Println(end) }
		}
		end, err := c.append(ctx, in, a)
		fail(err)
		if !acks {
			fmt.Printf("s3://%s/%s ends at %d\n", c.cfg.Bucket, strings.TrimSuffix(c.prefix, "/"), end)
		}
	case "read":
		out := os.Stdout
		if output != "" {
			out, err = os.Create(output)
			fail(err)
		}
		q.Warn = func(s string) { fmt.Fprintf(os.Stderr, "zeros3: stream: %s\n", s) }
		err = c.read(ctx, out, q)
		if output != "" {
			err = cmp.Or(err, out.Close())
		}
		if stats {
			fmt.Fprintf(os.Stderr, "%s", streamLine(c.stats))
		}
		fail(err)
	case "status":
		s, err := c.status(ctx)
		fail(err)
		volPrint(s)
	case "pin":
		p, err := c.pin(ctx, f.Arg(0), q.From)
		fail(err)
		volPrint(p)
	case "unpin":
		fail(c.unpin(ctx, f.Arg(0)))
	case "retain":
		t, err := streamWhen(before, format)
		fail(err)
		if (t == nil) == (keep < 0) {
			usage()
		}
		res, err := c.retain(ctx, t, keep, dry)
		fail(err)
		volPrint(res)
	case "verify":
		v, err := c.verify(ctx, repair)
		fail(err)
		volPrint(v)
		if len(v.Problems) > 0 {
			os.Exit(1)
		}
	}
}
