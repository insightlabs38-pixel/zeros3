package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"math/bits"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// =============================================================================
// 16zh2. State of a stream: latest values by key and windows of event time, kept in generations (`zeros3 stream state`, DF225)
//
// A state is a function of an exact prefix of a stream (section 16zh): the lines from Start to End, in the order they were
// appended. Two kinds are defined, and nothing else runs:
//
//	latest   per key, the record that wins: the last in the stream (order stream), or the one with the latest event
//	         time, the later one in the stream among equal times (order time). A record whose op field says delete wins
//	         the same way and makes the key absent; it is kept, so a late record of an older time cannot bring it back.
//	window   per tumbling window of event time and key: records, numeric values, their exact decimal sum, least and
//	         greatest. With a lateness L, a record more than L older than the latest time before it in the stream is
//	         counted as late in its window, and nowhere else.
//
// A record is a line that the stream's rule dates; its key, value, id and op come from JSON fields or a pattern of the
// state. A record whose id a record before it in the prefix had changes nothing (a duplicate): that is the one boundary
// of "once", and it holds for the whole prefix, across builds, retention and compaction, not for what a reader of the
// stream does. Lines that are not records are counted, never lost: every value says the offset of the record that made it.
//
// Storage, under PREFIX/state/NAME/, ordinary objects as the stream's:
//
//	catalog        JSON lines: the stream's ID and the spec, then a row per generation and per retention step
//	run/<sha256>   an immutable run: sorted entries in blocks, an index of first keys and block digests, a set of ids
//
// A generation is a list of runs, newest first, with what it read: End, the SHA-256 of the source bytes from Start to End
// (its hash state goes on to the next generation, so a build reads only what came since), counters and the watermark.
// A build writes one run of what changed in the suffix, needing nothing of the older runs but the ids, and merges runs
// whose sizes are within a factor of two of each other (as differential dataflow's arrangements do): each entry is
// written O(log n) times. Runs are named by their digest and shared by generations; retention of generations drops the
// rows, then the runs that no kept generation names. The catalog proves the index, the index every block.
//
// A state can always be built again from the stream while the stream holds its prefix (verify does, and compares every
// entry). It does not pin the stream: if retention drops what a state has not read, the next build refuses, or with
// -skip-gap counts the bytes it never saw (gap) and goes on.
// =============================================================================

const (
	streamStateVersion = 1
	stateBlockBytes    = 32 << 10
	stateChunkBytes    = 8 << 20 // of the suffix, processed at once: its ids are looked up together
	stateMaxKey        = 4 << 10
	stateRunMagic      = "ZSR1"
	stateMaxExp        = 1000 // of a decimal value; beyond it a value is not a number here
)

var (
	errStateConflict = errors.New("stream state: another build was committed first")
	errStateGap      = errors.New("stream state: the stream dropped bytes this state has not read")
	errNoState       = errors.New("stream state: there is no such state")
)

// ---- the spec ----

// StreamStateSpec defines a state. Fields name JSON values (a.b for nested ones), or groups of Match.
type StreamStateSpec struct {
	Kind     string `json:"kind"`                  // latest | window
	Key      string `json:"key,omitempty"`         // the key; a window without one has a single key, ""
	Value    string `json:"value,omitempty"`       // latest: kept (default: the whole line); window: a number
	ID       string `json:"id,omitempty"`          // a record's identity: a later record with the same one is a duplicate
	Op       string `json:"op,omitempty"`          // latest: a record whose op is Delete deletes its key
	Delete   string `json:"delete,omitempty"`      // default "delete"
	Match    string `json:"match,omitempty"`       // a pattern with groups key, value, id, op, in place of JSON fields
	Order    string `json:"order,omitempty"`       // latest: stream (default) or time
	Width    int64  `json:"width_us,omitempty"`    // window: microseconds
	Lateness *int64 `json:"lateness_us,omitempty"` // window: microseconds
}

func (sp *StreamStateSpec) check() error {
	bad := func(s string) error { return errors.New("stream state: " + s) }
	switch sp.Kind {
	case "latest":
		if sp.Width != 0 || sp.Lateness != nil {
			return bad("a latest state has no window")
		}
		if sp.Order != "" && sp.Order != "stream" && sp.Order != "time" {
			return bad("order is stream or time")
		}
		if sp.Key == "" && sp.Match == "" {
			return bad("a latest state needs a key")
		}
	case "window":
		if sp.Width <= 0 || sp.Lateness != nil && *sp.Lateness < 0 || sp.Op != "" || sp.Order != "" {
			return bad("a window state has a positive width, a lateness that is not negative, and no op or order")
		}
	default:
		return bad("kind is latest or window")
	}
	if sp.Match != "" {
		if sp.Key+sp.Value+sp.ID+sp.Op != "" {
			return bad("fields come from JSON or from the pattern, not both")
		}
		re, err := regexp.Compile(sp.Match)
		if err != nil {
			return bad(err.Error())
		}
		if sp.Kind == "latest" && re.SubexpIndex("key") < 0 {
			return bad("the pattern has no group (?P<key>...)")
		}
	}
	return nil
}

func (sp *StreamStateSpec) byTime() bool { return sp.Order == "time" }

func (sp *StreamStateSpec) deleteWord() string { return cmp.Or(sp.Delete, "delete") }

// stateFields reads key, value, id and op of a record line.
type stateFields struct {
	re                        *regexp.Regexp
	key, value, id, op        int
	pkey, pvalue, pid, pop    []string
	wholeValue, hasKey, hasID bool
	top                       map[string]json.RawMessage
}

func newStateFields(sp *StreamStateSpec) *stateFields {
	f := &stateFields{key: -1, value: -1, id: -1, op: -1}
	split := func(s string) []string {
		if s == "" {
			return nil
		}
		return strings.Split(s, ".")
	}
	if sp.Match != "" {
		f.re = regexp.MustCompile(sp.Match)
		f.key, f.value, f.id, f.op = f.re.SubexpIndex("key"), f.re.SubexpIndex("value"), f.re.SubexpIndex("id"), f.re.SubexpIndex("op")
		f.hasKey, f.hasID = f.key >= 0, f.id >= 0
		f.wholeValue = sp.Kind == "latest" && f.value < 0
	} else {
		f.pkey, f.pvalue, f.pid, f.pop = split(sp.Key), split(sp.Value), split(sp.ID), split(sp.Op)
		f.hasKey, f.hasID = f.pkey != nil, f.pid != nil
		f.wholeValue = sp.Kind == "latest" && f.pvalue == nil
	}
	return f
}

// read returns the fields of line; a field that is absent is nil (with ok false for the key when the spec has one).
func (f *stateFields) read(line []byte) (key, value, id, op []byte, ok bool) {
	if f.re != nil {
		at := f.re.FindSubmatchIndex(line)
		group := func(g int) []byte {
			if at == nil || g < 0 || at[2*g] < 0 {
				return nil
			}
			return line[at[2*g]:at[2*g+1]]
		}
		key, value, id, op = group(f.key), group(f.value), group(f.id), group(f.op)
		if f.wholeValue {
			value = line
		}
		return key, value, id, op, !f.hasKey || key != nil
	}
	clear(f.top)
	if json.Unmarshal(line, &f.top) != nil {
		return nil, nil, nil, nil, !f.hasKey
	}
	get := func(path []string) []byte {
		if path == nil {
			return nil
		}
		b := f.top[path[0]]
		if b == nil {
			return nil
		}
		if len(path) > 1 {
			b = streamJSON(b, path[1:])
		} else {
			b = streamJSON(b, nil)
		}
		return b
	}
	key, value, id, op = get(f.pkey), get(f.pvalue), get(f.pid), get(f.pop)
	if f.wholeValue {
		value = line
	}
	return key, value, id, op, !f.hasKey || key != nil
}

// ---- exact decimals ----

// stateDec is m * 10^e. The zero value is 0.
type stateDec struct {
	m big.Int
	e int
}

var stateDecRE = regexp.MustCompile(`^[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?$`)

// parseStateDec reads a decimal number exactly; ok is false for anything else (and for exponents beyond stateMaxExp).
func parseStateDec(b []byte) (d stateDec, ok bool) {
	s := string(b)
	if len(s) > 400 || !stateDecRE.MatchString(s) {
		return d, false
	}
	mant, exp := s, 0
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		n, err := strconv.Atoi(s[i+1:])
		if err != nil || n > stateMaxExp || n < -stateMaxExp {
			return d, false
		}
		mant, exp = s[:i], n
	}
	if i := strings.IndexByte(mant, '.'); i >= 0 {
		exp -= len(mant) - i - 1
		mant = mant[:i] + mant[i+1:]
	}
	if _, ok := d.m.SetString(strings.TrimPrefix(mant, "+"), 10); !ok {
		return d, false
	}
	d.e = exp
	d.norm()
	return d, d.e <= stateMaxExp && d.e >= -2*stateMaxExp
}

var bigTen = big.NewInt(10)

func (d *stateDec) norm() {
	if d.m.Sign() == 0 {
		d.e = 0
		return
	}
	var q, r big.Int
	for {
		q.QuoRem(&d.m, bigTen, &r)
		if r.Sign() != 0 {
			return
		}
		d.m.Set(&q)
		d.e++
	}
}

// scaled is d's mantissa at exponent e <= d.e.
func (d *stateDec) scaled(e int) *big.Int {
	m := new(big.Int).Set(&d.m)
	if d.e > e {
		m.Mul(m, new(big.Int).Exp(bigTen, big.NewInt(int64(d.e-e)), nil))
	}
	return m
}

func (d *stateDec) add(o *stateDec) {
	e := min(d.e, o.e)
	m := d.scaled(e)
	m.Add(m, o.scaled(e))
	d.m.Set(m)
	d.e = e
	d.norm()
}

func (d *stateDec) cmp(o *stateDec) int {
	e := min(d.e, o.e)
	return d.scaled(e).Cmp(o.scaled(e))
}

// String writes d without an exponent: digits, a point only for a fraction.
func (d *stateDec) String() string {
	neg := d.m.Sign() < 0
	s := new(big.Int).Abs(&d.m).String()
	switch {
	case d.e > 0:
		s += strings.Repeat("0", d.e)
	case d.e < 0:
		if n := -d.e; len(s) <= n {
			s = "0." + strings.Repeat("0", n-len(s)) + s
		} else {
			s = s[:len(s)-n] + "." + s[len(s)-n:]
		}
	}
	if neg {
		s = "-" + s
	}
	return s
}

// ---- entries ----
//
// Keys: 'k' and the key (latest), 'w', the window's start as 8 bytes that sort as signed numbers, and the key (window),
// 'i' and an id. Values are what a run stores; stateMerge combines an older and a newer one of a key.

type stateLatest struct {
	off  int64
	time int64
	del  bool
	val  []byte
}

type stateWindow struct {
	count, values, late int64
	sum, min, max       stateDec
}

func stateWindowKey(start int64, key []byte) []byte {
	b := make([]byte, 9, 9+len(key))
	b[0] = 'w'
	binary.BigEndian.PutUint64(b[1:], uint64(start)^1<<63)
	return append(b, key...)
}

func stateWindowStart(t, width int64) int64 {
	s := t / width * width
	if t < 0 && s != t {
		s -= width
	}
	return s
}

func (l *stateLatest) encode() []byte {
	b := []byte{0}
	if l.del {
		b[0] = 1
	}
	b = binary.AppendUvarint(b, uint64(l.off))
	b = binary.AppendVarint(b, l.time)
	return append(b, l.val...)
}

func decodeStateLatest(b []byte) (l stateLatest, err error) {
	if len(b) < 1 || b[0] > 1 {
		return l, errStateRun
	}
	l.del = b[0] == 1
	d := streamDecoder{b: b[1:]}
	l.off, l.time = int64(d.uvarint()), d.varint()
	if d.bad || l.off < 0 {
		return l, errStateRun
	}
	l.val = d.b
	return l, nil
}

// wins reports whether n wins over o: the later in the stream, or (order time) the later event time.
func (l *stateLatest) wins(o *stateLatest, byTime bool) bool {
	if byTime && l.time != o.time {
		return l.time > o.time
	}
	return l.off > o.off
}

func (w *stateWindow) encode() []byte {
	b := binary.AppendUvarint(nil, uint64(w.count))
	b = binary.AppendUvarint(b, uint64(w.values))
	b = binary.AppendUvarint(b, uint64(w.late))
	if w.values > 0 {
		for _, d := range []*stateDec{&w.sum, &w.min, &w.max} {
			s := d.String()
			b = binary.AppendUvarint(b, uint64(len(s)))
			b = append(b, s...)
		}
	}
	return b
}

func decodeStateWindow(b []byte) (w stateWindow, err error) {
	d := streamDecoder{b: b}
	w.count, w.values, w.late = int64(d.uvarint()), int64(d.uvarint()), int64(d.uvarint())
	if w.values > 0 {
		for _, x := range []*stateDec{&w.sum, &w.min, &w.max} {
			n := d.uvarint()
			s := d.take(n)
			v, ok := parseStateDec(s)
			if d.bad || !ok {
				return w, errStateRun
			}
			*x = v
		}
	}
	if d.bad || len(d.b) != 0 || w.count < 0 || w.values < 0 || w.late < 0 || w.values > w.count {
		return w, errStateRun
	}
	return w, nil
}

func (w *stateWindow) addValue(v *stateDec) {
	if w.values == 0 {
		w.sum.m.Set(&v.m)
		w.sum.e = v.e
		w.min, w.max = stateDec{e: v.e}, stateDec{e: v.e}
		w.min.m.Set(&v.m)
		w.max.m.Set(&v.m)
	} else {
		w.sum.add(v)
		if v.cmp(&w.min) < 0 {
			w.min.m.Set(&v.m)
			w.min.e = v.e
		}
		if v.cmp(&w.max) > 0 {
			w.max.m.Set(&v.m)
			w.max.e = v.e
		}
	}
	w.values++
}

func (w *stateWindow) merge(o *stateWindow) {
	if o.values > 0 {
		if w.values == 0 {
			w.sum, w.min, w.max = stateDec{e: o.sum.e}, stateDec{e: o.min.e}, stateDec{e: o.max.e}
			w.sum.m.Set(&o.sum.m)
			w.min.m.Set(&o.min.m)
			w.max.m.Set(&o.max.m)
		} else {
			w.sum.add(&o.sum)
			if o.min.cmp(&w.min) < 0 {
				w.min.m.Set(&o.min.m)
				w.min.e = o.min.e
			}
			if o.max.cmp(&w.max) > 0 {
				w.max.m.Set(&o.max.m)
				w.max.e = o.max.e
			}
		}
	}
	w.count += o.count
	w.values += o.values
	w.late += o.late
}

// stateMerge combines two stored values of key k: old from an older run, nw from a newer one.
func stateMerge(sp *StreamStateSpec, k, old, nw []byte) ([]byte, error) {
	switch k[0] {
	case 'k':
		o, err := decodeStateLatest(old)
		if err != nil {
			return nil, err
		}
		n, err := decodeStateLatest(nw)
		if err != nil {
			return nil, err
		}
		if n.wins(&o, sp.byTime()) {
			return nw, nil
		}
		return old, nil
	case 'w':
		o, err := decodeStateWindow(old)
		if err != nil {
			return nil, err
		}
		n, err := decodeStateWindow(nw)
		if err != nil {
			return nil, err
		}
		o.merge(&n)
		return o.encode(), nil
	case 'i':
		return old, nil // the first one is the id's
	}
	return nil, errStateRun
}

// ---- runs ----

var errStateRun = errors.New("stream state: a run is damaged")

type stateBlockRef struct {
	off, size int64
	sum       [32]byte
	first     []byte
}

// stateRunWriter cuts sorted entries into blocks.
type stateRunWriter struct {
	buf     bytes.Buffer
	block   bytes.Buffer
	first   []byte
	last    []byte
	refs    []stateBlockRef
	ids     []uint64
	entries int64
}

func newStateRunWriter() *stateRunWriter {
	w := &stateRunWriter{}
	w.buf.WriteString(stateRunMagic)
	return w
}

func (w *stateRunWriter) add(k, v []byte) error {
	if w.last != nil && bytes.Compare(k, w.last) <= 0 {
		return errors.New("stream state: entries out of order")
	}
	w.last = append(w.last[:0], k...)
	if w.block.Len() == 0 {
		w.first = append([]byte{}, k...)
	}
	var n [binary.MaxVarintLen64]byte
	w.block.Write(n[:binary.PutUvarint(n[:], uint64(len(k)))])
	w.block.Write(k)
	w.block.Write(n[:binary.PutUvarint(n[:], uint64(len(v)))])
	w.block.Write(v)
	if k[0] == 'i' {
		w.ids = append(w.ids, streamHash(k[1:]))
	}
	w.entries++
	if w.block.Len() >= stateBlockBytes {
		w.endBlock()
	}
	return nil
}

func (w *stateRunWriter) endBlock() {
	if w.block.Len() == 0 {
		return
	}
	b := w.block.Bytes()
	w.refs = append(w.refs, stateBlockRef{off: int64(w.buf.Len()), size: int64(len(b)), sum: sha256.Sum256(b), first: w.first})
	w.buf.Write(b)
	w.block.Reset()
}

// finish returns the run's bytes and its row.
func (w *stateRunWriter) finish() ([]byte, stateRun) {
	w.endBlock()
	at := int64(w.buf.Len())
	x := binary.AppendUvarint(nil, uint64(len(w.refs)))
	for _, r := range w.refs {
		x = binary.AppendUvarint(x, uint64(r.size))
		x = append(x, r.sum[:]...)
		x = binary.AppendUvarint(x, uint64(len(r.first)))
		x = append(x, r.first...)
	}
	slices.Sort(w.ids)
	w.ids = slices.Compact(w.ids)
	set, _ := newStreamSet(w.ids, 1<<40)
	x = binary.AppendUvarint(x, uint64(set.n))
	x = append(x, byte(set.p))
	x = binary.AppendUvarint(x, uint64(len(set.bits)))
	x = append(x, set.bits...)
	w.buf.Write(x)
	b := w.buf.Bytes()
	sum, isum := sha256.Sum256(b), sha256.Sum256(x)
	return b, stateRun{Sum: hex.EncodeToString(sum[:]), Size: int64(len(b)), IndexAt: at, Index: hex.EncodeToString(isum[:]), Entries: w.entries, IDs: int64(len(w.ids))}
}

// stateRun is a run as a generation names it.
type stateRun struct {
	Written uint64 `json:"written"` // by the build of this generation, which names it
	Sum     string `json:"sum"`
	Size    int64  `json:"size"`
	IndexAt int64  `json:"index_at"`
	Index   string `json:"index"`
	Entries int64  `json:"entries"`
	IDs     int64  `json:"ids,omitempty"`
}

// stateRunIndex is a run's index, read and proved by its digest.
type stateRunIndex struct {
	run    stateRun
	blocks []stateBlockRef
	idN    uint64
	idP    uint
	idVals []uint64 // the set's mapped values, sorted
}

func parseStateRunIndex(r stateRun, x []byte) (*stateRunIndex, error) {
	if s := sha256.Sum256(x); hex.EncodeToString(s[:]) != r.Index || int64(len(x)) != r.Size-r.IndexAt {
		return nil, errStateRun
	}
	d := streamDecoder{b: x}
	ix := &stateRunIndex{run: r}
	n := d.uvarint()
	off := int64(len(stateRunMagic))
	for range min(n, uint64(len(x))) {
		var b stateBlockRef
		b.off, b.size = off, int64(d.uvarint())
		copy(b.sum[:], d.take(32))
		b.first = d.take(d.uvarint())
		if d.bad || b.size <= 0 || len(b.first) == 0 || len(ix.blocks) > 0 && bytes.Compare(b.first, ix.blocks[len(ix.blocks)-1].first) <= 0 {
			return nil, errStateRun
		}
		off += b.size
		ix.blocks = append(ix.blocks, b)
	}
	ix.idN = d.uvarint()
	ix.idP = uint(d.byte())
	bitsN := d.uvarint()
	set := streamSet{n: int(ix.idN), p: ix.idP, bits: d.take(bitsN)}
	if d.bad || len(d.b) != 0 || uint64(len(ix.blocks)) != n || off != r.IndexAt || ix.idN != uint64(r.IDs) || ix.idP > 10 {
		return nil, errStateRun
	}
	ix.idVals = set.values()
	if uint64(len(ix.idVals)) != ix.idN {
		return nil, errStateRun
	}
	return ix, nil
}

// values decodes every mapped value of the set, in order (fewer when it is damaged).
func (s streamSet) values() []uint64 {
	out := make([]uint64, 0, s.n)
	at, end := 0, 8*len(s.bits)
	v := uint64(0)
	for range s.n {
		for {
			if at >= end {
				return out
			}
			one := s.bits[at/8]>>(7-at%8)&1 == 1
			if at++; !one {
				break
			}
			v += 1 << s.p
		}
		if at+int(s.p) > end {
			return out
		}
		low := uint64(0)
		for range s.p {
			low = low<<1 | uint64(s.bits[at/8]>>(7-at%8)&1)
			at++
		}
		v += low
		out = append(out, v)
	}
	return out
}

// mayHaveID reports whether the run may hold id.
func (ix *stateRunIndex) mayHaveID(id []byte) bool {
	if ix.idN == 0 {
		return false
	}
	want, _ := bits.Mul64(streamHash(id), ix.idN<<ix.idP)
	_, found := slices.BinarySearch(ix.idVals, want)
	return found
}

// blockOf is the block that may hold k (-1: none).
func (ix *stateRunIndex) blockOf(k []byte) int {
	i, _ := slices.BinarySearchFunc(ix.blocks, k, func(b stateBlockRef, k []byte) int { return bytes.Compare(b.first, k) })
	if i < len(ix.blocks) && bytes.Equal(ix.blocks[i].first, k) {
		return i
	}
	return i - 1
}

// stateBlockEntries walks a block's entries.
func stateBlockEntries(b []byte, f func(k, v []byte) error) error {
	d := streamDecoder{b: b}
	var last []byte
	for len(d.b) > 0 {
		k := d.take(d.uvarint())
		v := d.take(d.uvarint())
		if d.bad || len(k) == 0 || last != nil && bytes.Compare(k, last) <= 0 {
			return errStateRun
		}
		last = k
		if err := f(k, v); err != nil {
			return err
		}
	}
	return nil
}

// ---- the catalog ----

type stateHeader struct {
	Version int             `json:"zeros3_state"`
	Stream  string          `json:"stream"` // the stream's ID
	Spec    StreamStateSpec `json:"spec"`
}

// StateCounts are what a generation's prefix held, from Start on.
type StateCounts struct {
	Lines      int64 `json:"lines"`
	Records    int64 `json:"records"`    // lines the stream's rule dates
	Applied    int64 `json:"applied"`    // records that went into the state
	Duplicates int64 `json:"duplicates"` // records with an id that came before
	Late       int64 `json:"late,omitempty"`
	Unkeyed    int64 `json:"unkeyed,omitempty"` // records without a key, or with a key or id longer than 4 KiB
}

type stateGen struct {
	Gen       uint64      `json:"generation"`
	Start     int64       `json:"start"`
	End       int64       `json:"end"`
	Source    string      `json:"source"`     // SHA-256 of the bytes read from Start to End
	HashState string      `json:"hash_state"` // of that SHA-256, for the next build
	Gap       int64       `json:"gap,omitempty"`
	Counts    StateCounts `json:"counts"`
	Watermark *int64      `json:"watermark,omitempty"`
	Runs      []stateRun  `json:"runs"`
	At        string      `json:"at"`
}

type stateRow struct {
	Gen  *stateGen `json:"gen,omitempty"`
	Drop []uint64  `json:"drop,omitempty"`
}

type stateCatalog struct {
	stateHeader
	gens []stateGen // kept, in order
	last uint64     // the newest generation's number
	size int64
	etag string
}

func parseStateCatalog(b []byte) (*stateCatalog, error) {
	c := &stateCatalog{size: int64(len(b))}
	n := 0
	for len(b) > 0 {
		n++
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			return nil, fmt.Errorf("stream state: damaged catalog: line %d has no end", n)
		}
		d := json.NewDecoder(bytes.NewReader(b[:i]))
		d.DisallowUnknownFields()
		line := b[:i]
		b = b[i+1:]
		if n == 1 {
			if err := d.Decode(&c.stateHeader); err != nil {
				return nil, fmt.Errorf("stream state: damaged catalog: %w", err)
			}
			if c.Version != streamStateVersion {
				return nil, fmt.Errorf("stream state: the catalog has version %d; this program reads %d", c.Version, streamStateVersion)
			}
			if err := c.Spec.check(); err != nil {
				return nil, err
			}
			continue
		}
		var r stateRow
		if err := d.Decode(&r); err != nil {
			return nil, fmt.Errorf("stream state: damaged catalog: line %d: %w", n, err)
		}
		if err := c.apply(r); err != nil {
			return nil, fmt.Errorf("stream state: damaged catalog: line %d: %v (%.80s)", n, err, line)
		}
	}
	if n == 0 {
		return nil, errors.New("stream state: damaged catalog: empty")
	}
	return c, nil
}

func (c *stateCatalog) apply(r stateRow) error {
	switch {
	case r.Gen != nil:
		g := *r.Gen
		if g.Gen != c.last+1 && !(c.last == 0 && g.Gen > 0) || len(g.Source) != 64 { // after retention, the first kept one
			return fmt.Errorf("generation %d does not follow %d", g.Gen, c.last)
		}
		if p := c.newest(); p != nil && (g.Start != p.Start || g.End < p.End) {
			return errors.New("a generation goes back")
		}
		for _, run := range g.Runs {
			if len(run.Sum) != 64 || len(run.Index) != 64 || run.IndexAt < int64(len(stateRunMagic)) || run.IndexAt > run.Size {
				return errors.New("not a run")
			}
		}
		c.gens, c.last = append(c.gens, g), g.Gen
	case len(r.Drop) > 0:
		for _, d := range r.Drop {
			if d == c.last {
				return errors.New("the newest generation is always kept")
			}
		}
		c.gens = slices.DeleteFunc(c.gens, func(g stateGen) bool { return slices.Contains(r.Drop, g.Gen) })
	default:
		return errors.New("an empty row")
	}
	return nil
}

func (c *stateCatalog) newest() *stateGen {
	if len(c.gens) == 0 || c.gens[len(c.gens)-1].Gen != c.last {
		return nil
	}
	return &c.gens[len(c.gens)-1]
}

func (c *stateCatalog) gen(n uint64) *stateGen {
	if n == 0 {
		return c.newest()
	}
	for i := range c.gens {
		if c.gens[i].Gen == n {
			return &c.gens[i]
		}
	}
	return nil
}

func (c *stateCatalog) bytes() []byte {
	b := streamLine(c.stateHeader)
	for i := range c.gens {
		b = append(b, streamLine(stateRow{Gen: &c.gens[i]})...)
	}
	return b
}

// ---- the client ----

type streamStateClient struct {
	s      *streamClient
	name   string
	prefix string
	stats  StateStats
	cache  map[string]*stateRunIndex
}

// StateStats is what a command of a state asked and did.
type StateStats struct {
	Requests    int64  `json:"requests"`
	SourceBytes int64  `json:"source_bytes"` // of the stream, read
	StateBytes  int64  `json:"state_bytes"`  // of runs and the catalog, read
	Written     int64  `json:"written_bytes"`
	RunsWritten int    `json:"runs_written"`
	RunsMerged  int    `json:"runs_merged"`
	BlocksRead  int64  `json:"blocks_read"`
	IDLookups   int64  `json:"id_lookups"`
	Records     int64  `json:"records"`
	Generation  uint64 `json:"generation"`
	End         int64  `json:"end"`
}

var stateNameRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

func newStreamStateClient(s *streamClient, name string) (*streamStateClient, error) {
	if !stateNameRE.MatchString(name) {
		return nil, fmt.Errorf("stream state: %q is no name (letters, digits, . _ -, up to 64)", name)
	}
	return &streamStateClient{s: s, name: name, prefix: s.prefix + "state/" + name + "/", cache: map[string]*stateRunIndex{}}, nil
}

func (c *streamStateClient) get(ctx context.Context, key string, off, n int64) ([]byte, string, bool, error) {
	b, _, etag, ok, err := c.s.get(ctx, key, off, n, &c.stats.StateBytes)
	c.stats.Requests++
	return b, etag, ok, err
}

func (c *streamStateClient) catalog(ctx context.Context) (*stateCatalog, error) {
	b, etag, ok, err := c.get(ctx, c.prefix+"catalog", 0, -1)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: %s", errNoState, c.name)
	}
	cat, err := parseStateCatalog(b)
	if err != nil {
		return nil, err
	}
	cat.etag = etag
	return cat, nil
}

func (c *streamStateClient) put(ctx context.Context, key string, b []byte, h map[string]string) (int, error) {
	c.stats.Requests++
	resp, data, err := c.s.cfg.signAndDo(ctx, http.MethodPut, syncObjectPath(c.s.cfg.Bucket, key), b, h)
	if err != nil {
		return 0, err
	}
	switch resp.StatusCode {
	case http.StatusOK:
		c.stats.Written += int64(len(b))
		return resp.StatusCode, nil
	case http.StatusPreconditionFailed, http.StatusConflict:
		return resp.StatusCode, errStateConflict
	}
	return resp.StatusCode, fmt.Errorf("stream state: PUT %s: %w", key, nativeError(resp, data))
}

// runKey names a run by the generation whose build wrote it and its digest. A later build writes only names of a later
// generation, so retention may delete any run of a generation up to the newest that no kept generation names.
func (c *streamStateClient) runKey(r stateRun) string {
	return fmt.Sprintf("%srun/%020d-%s", c.prefix, r.Written, r.Sum)
}

// index reads a run's index (once per client).
func (c *streamStateClient) index(ctx context.Context, r stateRun) (*stateRunIndex, error) {
	if ix := c.cache[r.Sum]; ix != nil {
		return ix, nil
	}
	b, _, ok, err := c.get(ctx, c.runKey(r), r.IndexAt, r.Size-r.IndexAt)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("stream state: run %.12s is gone (retention dropped its generations?)", r.Sum)
	}
	ix, err := parseStateRunIndex(r, b)
	if err != nil {
		return nil, fmt.Errorf("%w: %.12s", err, r.Sum)
	}
	c.cache[r.Sum] = ix
	return ix, nil
}

// block reads and proves block i of a run.
func (c *streamStateClient) block(ctx context.Context, ix *stateRunIndex, i int) ([]byte, error) {
	r := ix.blocks[i]
	b, _, ok, err := c.get(ctx, c.runKey(ix.run), r.off, r.size)
	if err != nil {
		return nil, err
	}
	if !ok || sha256.Sum256(b) != r.sum {
		return nil, fmt.Errorf("%w: %.12s block %d", errStateRun, ix.run.Sum, i)
	}
	c.stats.BlocksRead++
	return b, nil
}

// whole reads a run and proves it.
func (c *streamStateClient) whole(ctx context.Context, r stateRun) (*stateRunIndex, []byte, error) {
	b, _, ok, err := c.get(ctx, c.runKey(r), 0, -1)
	if err != nil {
		return nil, nil, err
	}
	if s := sha256.Sum256(b); !ok || hex.EncodeToString(s[:]) != r.Sum || int64(len(b)) != r.Size || !bytes.HasPrefix(b, []byte(stateRunMagic)) {
		return nil, nil, fmt.Errorf("%w: %.12s", errStateRun, r.Sum)
	}
	ix, err := parseStateRunIndex(r, b[r.IndexAt:])
	if err != nil {
		return nil, nil, err
	}
	c.cache[r.Sum] = ix
	return ix, b, nil
}

// ---- applying records ----

// stateApplier turns records into entries: what changed in a suffix, the counts and the watermark.
type stateApplier struct {
	sp        *StreamStateSpec
	parser    *streamParser
	fields    *stateFields
	counts    StateCounts
	watermark *int64
	delta     map[string][]byte // encoded entries of the suffix
	seen      func(ids [][]byte) (map[string]bool, error)
	pending   []stateRecord
	hash      interface {
		io.Writer
		encoding.BinaryMarshaler
		Sum([]byte) []byte
	}
	end     int64
	partial []byte // a line not yet ended
	held    int
}

type stateRecord struct {
	off            int64
	time           int64
	key, value, id []byte
	del            bool
}

func (a *stateApplier) Write(b []byte) (int, error) {
	a.hash.Write(b)
	n := len(b)
	for len(b) > 0 {
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			a.partial = append(a.partial, b...)
			break
		}
		line := b[:i]
		if len(a.partial) > 0 {
			line = append(a.partial, line...)
			a.partial = a.partial[:0]
		}
		a.line(line, a.end)
		a.end += int64(len(line)) + 1
		b = b[i+1:]
		if a.held >= stateChunkBytes {
			if err := a.flush(); err != nil {
				return 0, err
			}
		}
	}
	return n, nil
}

// line takes a whole line at off (without its newline).
func (a *stateApplier) line(b []byte, off int64) {
	a.counts.Lines++
	m, ok := a.parser.line(b)
	if !ok {
		return
	}
	a.counts.Records++
	key, value, id, op, ok := a.fields.read(b)
	if !ok || len(key) > stateMaxKey || len(id) > stateMaxKey {
		a.counts.Unkeyed++
		return
	}
	r := stateRecord{off: off, time: m.time, key: bytes.Clone(key), value: bytes.Clone(value), id: bytes.Clone(id)}
	if op != nil && string(op) == a.sp.deleteWord() {
		r.del, r.value = true, nil
	}
	a.pending = append(a.pending, r)
	a.held += len(r.key) + len(r.value) + len(r.id) + 64
}

// flush applies the pending records in order, once the ids among them are known.
func (a *stateApplier) flush() error {
	var ids [][]byte
	local := map[string]bool{}
	for _, r := range a.pending {
		if r.id != nil && !local[string(r.id)] {
			local[string(r.id)] = true
			if _, had := a.delta["i"+string(r.id)]; !had {
				ids = append(ids, r.id)
			}
		}
	}
	old := map[string]bool{}
	if len(ids) > 0 && a.seen != nil {
		var err error
		if old, err = a.seen(ids); err != nil {
			return err
		}
	}
	for i := range a.pending {
		r := &a.pending[i]
		if r.id != nil {
			ik := "i" + string(r.id)
			if _, had := a.delta[ik]; had || old[string(r.id)] {
				a.counts.Duplicates++
				continue
			}
			a.delta[ik] = binary.AppendUvarint(nil, uint64(r.off))
		}
		a.apply(r)
	}
	a.pending, a.held = a.pending[:0], 0
	return nil
}

func (a *stateApplier) apply(r *stateRecord) {
	if a.sp.Kind == "latest" {
		n := stateLatest{off: r.off, time: r.time, del: r.del, val: r.value}
		k := "k" + string(r.key)
		if cur, ok := a.delta[k]; ok {
			if o, err := decodeStateLatest(cur); err == nil && !n.wins(&o, a.sp.byTime()) {
				a.counts.Applied++
				return
			}
		}
		a.delta[k] = n.encode()
		a.counts.Applied++
		return
	}
	k := string(stateWindowKey(stateWindowStart(r.time, a.sp.Width), r.key))
	var w stateWindow
	if cur, ok := a.delta[k]; ok {
		w, _ = decodeStateWindow(cur)
	}
	if a.sp.Lateness != nil && a.watermark != nil && r.time < *a.watermark-*a.sp.Lateness {
		w.late++
		a.counts.Late++
	} else {
		w.count++
		if v, ok := parseStateDec(r.value); ok && r.value != nil {
			w.addValue(&v)
		}
		a.counts.Applied++
	}
	if a.watermark == nil || r.time > *a.watermark {
		t := r.time
		a.watermark = &t
	}
	a.delta[k] = w.encode()
}

// ---- building ----

// StreamStateBuild is one run of `zeros3 stream state build`.
type StreamStateBuild struct {
	Spec    *StreamStateSpec // for a new state
	SkipGap bool
	Compact bool // merge every run into one
}

// StateGeneration is what a build made, or what status says of a generation.
type StateGeneration struct {
	Name       string      `json:"name"`
	Generation uint64      `json:"generation"`
	Start      int64       `json:"start"`
	End        int64       `json:"end"`
	Source     string      `json:"source"`
	Gap        int64       `json:"gap,omitempty"`
	Counts     StateCounts `json:"counts"`
	Runs       int         `json:"runs"`
	Entries    int64       `json:"entries"` // in the runs, counted again where runs share a key
	Bytes      int64       `json:"bytes"`
	Behind     int64       `json:"behind,omitempty"` // of the stream's end, when status looked
}

func (c *streamStateClient) describe(g *stateGen) StateGeneration {
	d := StateGeneration{Name: c.name, Generation: g.Gen, Start: g.Start, End: g.End, Source: g.Source, Gap: g.Gap, Counts: g.Counts, Runs: len(g.Runs)}
	for _, r := range g.Runs {
		d.Entries += r.Entries
		d.Bytes += r.Size
	}
	return d
}

// build advances the state to the stream's end: one run of what came since, merged with runs of about its size.
func (c *streamStateClient) build(ctx context.Context, opt StreamStateBuild) (StateGeneration, error) {
	if err := c.s.writes(); err != nil {
		return StateGeneration{}, err
	}
	scat, err := c.s.catalog(ctx)
	if err != nil {
		return StateGeneration{}, err
	}
	cat, err := c.catalog(ctx)
	if errors.Is(err, errNoState) && opt.Spec != nil {
		if err = opt.Spec.check(); err != nil {
			return StateGeneration{}, err
		}
		h := stateHeader{Version: streamStateVersion, Stream: scat.ID, Spec: *opt.Spec}
		b := streamLine(h)
		etag, err := c.s.extend(ctx, c.prefix+"catalog", 0, "", b)
		if errors.Is(err, errStreamConflict) {
			return StateGeneration{}, errStateConflict
		} else if err != nil {
			return StateGeneration{}, err
		}
		cat = &stateCatalog{stateHeader: h, size: int64(len(b)), etag: etag}
	} else if err != nil {
		return StateGeneration{}, err
	} else if opt.Spec != nil && !stateSameSpec(opt.Spec, &cat.Spec) {
		return StateGeneration{}, errors.New("stream state: the state exists with another spec")
	}
	if cat.Stream != scat.ID {
		return StateGeneration{}, errors.New("stream state: the state belongs to another stream of this name")
	}
	prev := cat.newest()
	if prev == nil && cat.last > 0 {
		return StateGeneration{}, errors.New("stream state: the newest generation is missing from the catalog")
	}
	next := stateGen{Gen: cat.last + 1, Start: scat.start}
	h := sha256.New()
	if prev != nil {
		next = stateGen{Gen: prev.Gen + 1, Start: prev.Start, End: prev.End, Gap: prev.Gap, Counts: prev.Counts, Watermark: prev.Watermark, Runs: prev.Runs}
		st, err := base64.StdEncoding.DecodeString(prev.HashState)
		if err != nil || h.(encoding.BinaryUnmarshaler).UnmarshalBinary(st) != nil {
			return StateGeneration{}, errors.New("stream state: damaged catalog: hash state")
		}
	} else {
		next.End = scat.start
	}
	if scat.start > next.End {
		if !opt.SkipGap {
			return StateGeneration{}, fmt.Errorf("%w: [%d, %d) (build with -skip-gap to go on without them)", errStateGap, next.End, scat.start)
		}
		next.Gap += scat.start - next.End
		next.End = scat.start
	}
	a := &stateApplier{sp: &cat.Spec, parser: scat.parser, fields: newStateFields(&cat.Spec), counts: next.Counts,
		watermark: next.Watermark, delta: map[string][]byte{}, end: next.End}
	a.hash = h.(interface {
		io.Writer
		encoding.BinaryMarshaler
		Sum([]byte) []byte
	})
	a.seen = func(ids [][]byte) (map[string]bool, error) { return c.seenIDs(ctx, next.Runs, ids) }
	before := c.s.stats.DataBytes
	if err := c.s.read(ctx, a, StreamQuery{After: next.End}); err != nil {
		return StateGeneration{}, err
	}
	c.stats.SourceBytes += c.s.stats.DataBytes - before
	if len(a.partial) > 0 {
		return StateGeneration{}, errors.New("stream state: the stream does not end with a line")
	}
	if err := a.flush(); err != nil {
		return StateGeneration{}, err
	}
	next.End, next.Counts, next.Watermark = a.end, a.counts, a.watermark
	next.Source = hex.EncodeToString(a.hash.Sum(nil))
	st, _ := a.hash.MarshalBinary()
	next.HashState = base64.StdEncoding.EncodeToString(st)
	c.stats.Records = next.Counts.Records - c.statsBase(prev)
	if prev != nil && next.End == prev.End && next.Gap == prev.Gap && !opt.Compact {
		c.stats.Generation, c.stats.End = prev.Gen, prev.End
		return c.describe(prev), nil // nothing new
	}
	runs := slices.Clone(next.Runs)
	if len(a.delta) > 0 {
		keys := make([]string, 0, len(a.delta))
		for k := range a.delta {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		w := newStateRunWriter()
		for _, k := range keys {
			if err := w.add([]byte(k), a.delta[k]); err != nil {
				return StateGeneration{}, err
			}
		}
		b, row := w.finish()
		row.Written = next.Gen
		if err := c.putRun(ctx, b, row); err != nil {
			return StateGeneration{}, err
		}
		runs = append([]stateRun{row}, runs...)
	}
	// Runs of about the same size are merged, the newest first: sizes then grow by at least half from run to run.
	for len(runs) > 1 && (opt.Compact || runs[0].Size*2 >= runs[1].Size) {
		k := 2
		for opt.Compact && k < len(runs) {
			k++
		}
		m, err := c.merge(ctx, &cat.Spec, runs[:k], next.Gen)
		if err != nil {
			return StateGeneration{}, err
		}
		runs = append([]stateRun{m}, runs[k:]...)
		if opt.Compact {
			break
		}
	}
	next.Runs = runs
	next.At = time.Now().UTC().Format(time.RFC3339Nano)
	line := streamLine(stateRow{Gen: &next})
	if err := cat.apply(stateRow{Gen: &next}); err != nil {
		return StateGeneration{}, err
	}
	if _, err := c.s.extend(ctx, c.prefix+"catalog", cat.size, cat.etag, line); err != nil {
		if errors.Is(err, errStreamConflict) {
			return StateGeneration{}, errStateConflict
		}
		return StateGeneration{}, err
	}
	c.stats.Written += int64(len(line))
	c.stats.Generation, c.stats.End = next.Gen, next.End
	return c.describe(&next), nil
}

func (c *streamStateClient) statsBase(prev *stateGen) int64 {
	if prev == nil {
		return 0
	}
	return prev.Counts.Records
}

func stateSameSpec(a, b *StreamStateSpec) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

func (c *streamStateClient) putRun(ctx context.Context, b []byte, r stateRun) error {
	if _, err := c.put(ctx, c.runKey(r), b, nil); err != nil {
		return err
	}
	c.stats.RunsWritten++
	ix, err := parseStateRunIndex(r, b[r.IndexAt:])
	if err != nil {
		return err
	}
	c.cache[r.Sum] = ix
	return nil
}

// seenIDs says which of ids the runs hold: a run's set first, then the block its index points at.
func (c *streamStateClient) seenIDs(ctx context.Context, runs []stateRun, ids [][]byte) (map[string]bool, error) {
	out := map[string]bool{}
	for _, r := range runs {
		if r.IDs == 0 {
			continue
		}
		ix, err := c.index(ctx, r)
		if err != nil {
			return nil, err
		}
		want := map[int][][]byte{}
		for _, id := range ids {
			if !out[string(id)] && ix.mayHaveID(id) {
				k := append([]byte{'i'}, id...)
				if b := ix.blockOf(k); b >= 0 {
					want[b] = append(want[b], k)
				}
			}
		}
		for b, ks := range want {
			c.stats.IDLookups += int64(len(ks))
			data, err := c.block(ctx, ix, b)
			if err != nil {
				return nil, err
			}
			has := map[string]bool{}
			if err := stateBlockEntries(data, func(k, _ []byte) error {
				if k[0] == 'i' {
					has[string(k)] = true
				}
				return nil
			}); err != nil {
				return nil, err
			}
			for _, k := range ks {
				if has[string(k)] {
					out[string(k[1:])] = true
				}
			}
		}
	}
	return out, nil
}

// merge writes one run of runs (newest first), each key's values combined from the oldest on.
func (c *streamStateClient) merge(ctx context.Context, sp *StreamStateSpec, runs []stateRun, gen uint64) (stateRun, error) {
	type src struct {
		data []byte
		ix   *stateRunIndex
		bi   int
		ents [][2][]byte
		at   int
	}
	srcs := make([]*src, len(runs))
	for i, r := range runs {
		ix, b, err := c.whole(ctx, r)
		if err != nil {
			return stateRun{}, err
		}
		srcs[i] = &src{data: b, ix: ix, bi: -1}
	}
	next := func(s *src) ([]byte, []byte, error) { // the entry at s, loading blocks in turn
		for s.at >= len(s.ents) {
			if s.bi++; s.bi >= len(s.ix.blocks) {
				return nil, nil, nil
			}
			r := s.ix.blocks[s.bi]
			s.ents, s.at = s.ents[:0], 0
			if err := stateBlockEntries(s.data[r.off:r.off+r.size], func(k, v []byte) error {
				s.ents = append(s.ents, [2][]byte{k, v})
				return nil
			}); err != nil {
				return nil, nil, err
			}
		}
		e := s.ents[s.at]
		return e[0], e[1], nil
	}
	w := newStateRunWriter()
	for {
		var low []byte
		for _, s := range srcs {
			k, _, err := next(s)
			if err != nil {
				return stateRun{}, err
			}
			if k != nil && (low == nil || bytes.Compare(k, low) < 0) {
				low = k
			}
		}
		if low == nil {
			break
		}
		low = bytes.Clone(low)
		var val []byte
		for i := len(srcs) - 1; i >= 0; i-- { // the oldest first
			s := srcs[i]
			if k, v, _ := next(s); k != nil && bytes.Equal(k, low) {
				if val == nil {
					val = v
				} else {
					var err error
					if val, err = stateMerge(sp, low, val, v); err != nil {
						return stateRun{}, err
					}
				}
				s.at++
			}
		}
		if err := w.add(low, val); err != nil {
			return stateRun{}, err
		}
	}
	b, row := w.finish()
	row.Written = gen
	if err := c.putRun(ctx, b, row); err != nil {
		return stateRun{}, err
	}
	c.stats.RunsMerged += len(runs)
	return row, nil
}

// ---- reading ----

// StateQuery selects entries of one generation (0: the newest).
type StateQuery struct {
	Generation uint64
	Keys       []string
	From, To   *int64 // windows that start in [From, To)
	Deleted    bool   // latest: also keys whose winner deletes them
}

// StateEntry is a value of a state. Latest: Key, Value, Offset, Time, Deleted. Window: Window, Key and the aggregates.
type StateEntry struct {
	Key     string  `json:"key"`
	Window  *int64  `json:"window,omitempty"` // its start, microseconds
	Value   *string `json:"value,omitempty"`
	Offset  *int64  `json:"offset,omitempty"` // of the record in the stream
	Time    *int64  `json:"time,omitempty"`
	Deleted bool    `json:"deleted,omitempty"`
	Count   *int64  `json:"count,omitempty"`
	Values  int64   `json:"values,omitempty"`
	Sum     string  `json:"sum,omitempty"`
	Min     string  `json:"min,omitempty"`
	Max     string  `json:"max,omitempty"`
	Late    int64   `json:"late,omitempty"`
}

// query returns the selected entries of a generation, in key order, and the generation.
func (c *streamStateClient) query(ctx context.Context, q StateQuery) ([]StateEntry, *stateGen, *StreamStateSpec, error) {
	cat, err := c.catalog(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	g := cat.gen(q.Generation)
	if g == nil {
		return nil, nil, nil, fmt.Errorf("stream state: %s has no generation %d (kept: %s)", c.name, q.Generation, stateKept(cat))
	}
	sp := &cat.Spec
	merged := map[string][]byte{}
	take := func(k, v []byte) error {
		if old, ok := merged[string(k)]; ok {
			m, err := stateMerge(sp, k, old, v)
			if err != nil {
				return err
			}
			merged[string(k)] = m
		} else {
			merged[string(k)] = bytes.Clone(v)
		}
		return nil
	}
	// The oldest run first, so that merging sees values in the order of the runs.
	for i := len(g.Runs) - 1; i >= 0; i-- {
		ix, err := c.index(ctx, g.Runs[i])
		if err != nil {
			return nil, nil, nil, err
		}
		blocks := map[int][][]byte{} // block -> keys asked for in it (nil: all of it)
		switch {
		case len(q.Keys) > 0 && sp.Kind == "latest":
			for _, k := range q.Keys {
				kk := append([]byte{'k'}, k...)
				if b := ix.blockOf(kk); b >= 0 {
					blocks[b] = append(blocks[b], kk)
				}
			}
		default:
			lo, hi := []byte{'k'}, []byte{'l'}
			if sp.Kind == "window" {
				lo, hi = []byte{'w'}, []byte{'x'}
				if q.From != nil {
					lo = stateWindowKey(*q.From, nil)
				}
				if q.To != nil {
					hi = stateWindowKey(*q.To, nil)
				}
			}
			for b := range ix.blocks {
				last := []byte{0xff}
				if b+1 < len(ix.blocks) {
					last = ix.blocks[b+1].first
				}
				if bytes.Compare(last, lo) > 0 && bytes.Compare(ix.blocks[b].first, hi) < 0 {
					blocks[b] = nil
				}
			}
			_ = hi
		}
		order := make([]int, 0, len(blocks))
		for b := range blocks {
			order = append(order, b)
		}
		slices.Sort(order)
		for _, b := range order {
			data, err := c.block(ctx, ix, b)
			if err != nil {
				return nil, nil, nil, err
			}
			want := blocks[b]
			if err := stateBlockEntries(data, func(k, v []byte) error {
				if want != nil && !slices.ContainsFunc(want, func(w []byte) bool { return bytes.Equal(w, k) }) {
					return nil
				}
				if !stateSelected(sp, &q, k) {
					return nil
				}
				return take(k, v)
			}); err != nil {
				return nil, nil, nil, err
			}
		}
	}
	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	out := make([]StateEntry, 0, len(keys))
	for _, k := range keys {
		e, err := stateEntryOf(sp, []byte(k), merged[k])
		if err != nil {
			return nil, nil, nil, err
		}
		if e.Deleted && !q.Deleted {
			continue
		}
		out = append(out, e)
	}
	c.stats.Generation, c.stats.End = g.Gen, g.End
	return out, g, sp, nil
}

func stateSelected(sp *StreamStateSpec, q *StateQuery, k []byte) bool {
	switch k[0] {
	case 'k':
		return sp.Kind == "latest" && (len(q.Keys) == 0 || slices.Contains(q.Keys, string(k[1:])))
	case 'w':
		if sp.Kind != "window" || len(k) < 9 {
			return false
		}
		start := int64(binary.BigEndian.Uint64(k[1:9]) ^ 1<<63)
		return (q.From == nil || start >= *q.From) && (q.To == nil || start < *q.To) && (len(q.Keys) == 0 || slices.Contains(q.Keys, string(k[9:])))
	}
	return false
}

func stateEntryOf(sp *StreamStateSpec, k, v []byte) (StateEntry, error) {
	if k[0] == 'k' {
		l, err := decodeStateLatest(v)
		if err != nil {
			return StateEntry{}, err
		}
		e := StateEntry{Key: string(k[1:]), Offset: &l.off, Time: &l.time, Deleted: l.del}
		if !l.del {
			s := string(l.val)
			e.Value = &s
		}
		return e, nil
	}
	w, err := decodeStateWindow(v)
	if err != nil {
		return StateEntry{}, err
	}
	start := int64(binary.BigEndian.Uint64(k[1:9]) ^ 1<<63)
	e := StateEntry{Key: string(k[9:]), Window: &start, Count: &w.count, Values: w.values, Late: w.late}
	if w.values > 0 {
		e.Sum, e.Min, e.Max = w.sum.String(), w.min.String(), w.max.String()
	}
	return e, nil
}

func stateKept(cat *stateCatalog) string {
	var s []string
	for _, g := range cat.gens {
		s = append(s, strconv.FormatUint(g.Gen, 10))
	}
	return cmp.Or(strings.Join(s, ","), "none")
}

// ---- checks and retention ----

// StateVerification is what verify found.
type StateVerification struct {
	Generation uint64   `json:"generation"`
	Runs       int      `json:"runs"`
	Entries    int      `json:"entries"`
	Rebuilt    bool     `json:"rebuilt"` // from the stream, and every entry compared
	Problems   []string `json:"problems,omitempty"`
}

// verify reads every run of a generation whole and, while the stream holds its prefix, builds the state again from
// the stream in memory and compares every entry, the counts and the digest of the source.
func (c *streamStateClient) verify(ctx context.Context, gen uint64) (v StateVerification, err error) {
	cat, err := c.catalog(ctx)
	if err != nil {
		return v, err
	}
	g := cat.gen(gen)
	if g == nil {
		return v, fmt.Errorf("stream state: %s has no generation %d", c.name, gen)
	}
	v.Generation, v.Runs = g.Gen, len(g.Runs)
	for _, r := range g.Runs {
		if _, _, err := c.whole(ctx, r); err != nil {
			v.Problems = append(v.Problems, err.Error())
		}
	}
	if len(v.Problems) > 0 {
		return v, nil
	}
	got, _, sp, err := c.query(ctx, StateQuery{Generation: g.Gen, Deleted: true})
	if err != nil {
		return v, err
	}
	v.Entries = len(got)
	scat, err := c.s.catalog(ctx)
	if err != nil {
		return v, err
	}
	if g.Gap > 0 || scat.start > g.Start {
		v.Problems = append(v.Problems, fmt.Sprintf("not rebuilt: the stream no longer holds [%d, %d)", g.Start, min(scat.start, g.End)))
		return v, nil
	}
	a := &stateApplier{sp: sp, parser: scat.parser, fields: newStateFields(sp), delta: map[string][]byte{}, end: g.Start}
	a.hash = sha256.New().(interface {
		io.Writer
		encoding.BinaryMarshaler
		Sum([]byte) []byte
	})
	lim := &stateLimit{w: a, n: g.End - g.Start}
	if err := c.s.read(ctx, lim, StreamQuery{After: g.Start}); err != nil && !errors.Is(err, errStateLimit) {
		return v, err
	}
	if err := a.flush(); err != nil {
		return v, err
	}
	if a.end != g.End || hex.EncodeToString(a.hash.Sum(nil)) != g.Source {
		v.Problems = append(v.Problems, "the stream's bytes are not those the state read")
		return v, nil
	}
	if a.counts != g.Counts {
		v.Problems = append(v.Problems, fmt.Sprintf("counts: built %+v, stored %+v", a.counts, g.Counts))
	}
	q := StateQuery{Deleted: true}
	var want []StateEntry
	keys := make([]string, 0, len(a.delta))
	for k := range a.delta {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if !stateSelected(sp, &q, []byte(k)) {
			continue
		}
		e, err := stateEntryOf(sp, []byte(k), a.delta[k])
		if err != nil {
			return v, err
		}
		want = append(want, e)
	}
	if x, y := streamLine(want), streamLine(got); !bytes.Equal(x, y) {
		v.Problems = append(v.Problems, fmt.Sprintf("entries differ from a build of the whole prefix (%d stored, %d built)", len(got), len(want)))
	} else {
		v.Rebuilt = true
	}
	return v, nil
}

var errStateLimit = errors.New("stream state: enough")

// stateLimit passes on the first n bytes.
type stateLimit struct {
	w io.Writer
	n int64
}

func (l *stateLimit) Write(b []byte) (int, error) {
	if l.n <= 0 {
		return 0, errStateLimit
	}
	k := min(int64(len(b)), l.n)
	if _, err := l.w.Write(b[:k]); err != nil {
		return 0, err
	}
	if l.n -= k; l.n == 0 {
		return 0, errStateLimit
	}
	return len(b), nil
}

// StateRetention is what a retention step of a state did.
type StateRetention struct {
	Kept        []uint64 `json:"kept"`
	Dropped     []uint64 `json:"dropped,omitempty"`
	RunsDeleted int      `json:"runs_deleted"`
	Bytes       int64    `json:"bytes"`
}

// retain keeps the newest keep generations: the catalog forgets the others, then their runs that no kept one names go.
func (c *streamStateClient) retain(ctx context.Context, keep int) (res StateRetention, err error) {
	if keep < 1 {
		return res, errors.New("stream state: keep at least one generation")
	}
	cat, err := c.catalog(ctx)
	if err != nil {
		return res, err
	}
	n := max(len(cat.gens)-keep, 0)
	drop := cat.gens[:n]
	kept := map[string]bool{}
	for _, g := range cat.gens[n:] {
		res.Kept = append(res.Kept, g.Gen)
		for _, r := range g.Runs {
			kept[fmt.Sprintf("%020d-%s", r.Written, r.Sum)] = true
		}
	}
	for _, g := range drop {
		res.Dropped = append(res.Dropped, g.Gen)
	}
	if n > 0 {
		cat.gens = slices.Clone(cat.gens[n:])
		if _, err := c.put(ctx, c.prefix+"catalog", cat.bytes(), map[string]string{"If-Match": cat.etag}); err != nil {
			return res, err
		}
	}
	// Runs of dropped generations, and of builds that were never committed: any run written for a generation up to
	// the newest that no kept generation names.
	c.stats.Requests++
	objs, err := listSourceObjects(c.s.cfg, c.prefix+"run/")
	if err != nil {
		return res, fmt.Errorf("stream state: the runs: %w", err)
	}
	for _, o := range objs {
		name := strings.TrimPrefix(o.Key, c.prefix+"run/")
		wrote, sum, ok := strings.Cut(name, "-")
		gen, err := strconv.ParseUint(wrote, 10, 64)
		if !ok || err != nil || len(sum) != 64 || kept[name] || gen > cat.last {
			continue
		}
		c.stats.Requests++
		resp, b, err := c.s.cfg.signAndDo(ctx, http.MethodDelete, syncObjectPath(c.s.cfg.Bucket, o.Key), nil, nil)
		if err != nil {
			return res, err
		}
		if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
			return res, fmt.Errorf("stream state: DELETE run %.12s: %w", sum, nativeError(resp, b))
		}
		res.RunsDeleted++
		res.Bytes += o.Size
	}
	return res, nil
}

// status describes every kept generation, and how far the newest is behind the stream.
func (c *streamStateClient) status(ctx context.Context) ([]StateGeneration, error) {
	cat, err := c.catalog(ctx)
	if err != nil {
		return nil, err
	}
	scat, err := c.s.catalog(ctx)
	if err != nil {
		return nil, err
	}
	o, err := c.s.openLog(ctx, scat)
	end := scat.end
	if err == nil {
		end = o.base + o.size
	}
	var out []StateGeneration
	for i := range cat.gens {
		d := c.describe(&cat.gens[i])
		if cat.gens[i].Gen == cat.last {
			d.Behind = end - d.End
		}
		out = append(out, d)
	}
	return out, nil
}

// ---- command ----

const streamStateUsage = `usage: zeros3 stream state COMMAND [flags] NAME s3://BUCKET/STREAM
  build [-spec FILE | -kind latest|window -key F -value F -id F -op F -delete W -order stream|time -width D -lateness D
        | -match RE] [-skip-gap] [-compact]
                       make the state, or a new generation of it with what the stream has gained since
  get [-key K]... [-from T] [-to T] [-generation N] [-deleted]
                       print entries as JSON lines: values by key, or windows that start in [from, to)
  status               generations kept, and how far the newest is behind the stream
  verify [-generation N]
                       read every run, build the state again from the stream and compare every entry
  retain -keep N       keep the newest N generations
`

func runStreamState(args []string) {
	usage := func() {
		fmt.Fprint(os.Stderr, streamStateUsage)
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
	f := flag.NewFlagSet("stream state "+cmd, flag.ExitOnError)
	endpoint, accessKey, secretKey, region := snapshotClientFlags(f)
	var specFile, width, lateness, from, to string
	var sp StreamStateSpec
	var b StreamStateBuild
	var q StateQuery
	var keep int
	var stats bool
	switch cmd {
	case "build":
		f.StringVar(&specFile, "spec", "", "the spec as a JSON file")
		f.StringVar(&sp.Kind, "kind", "", "latest or window")
		f.StringVar(&sp.Key, "key", "", "JSON field of the key (a.b for nested ones)")
		f.StringVar(&sp.Value, "value", "", "JSON field of the value (latest: default the whole line; window: a number)")
		f.StringVar(&sp.ID, "id", "", "JSON field of a record's identity: a later record with the same one is a duplicate")
		f.StringVar(&sp.Op, "op", "", "latest: JSON field that deletes the key when it says -delete")
		f.StringVar(&sp.Delete, "delete", "", "the op that deletes (default delete)")
		f.StringVar(&sp.Match, "match", "", "a pattern with groups key, value, id, op in place of JSON fields")
		f.StringVar(&sp.Order, "order", "", "latest: stream (the last appended wins) or time (the latest event time wins)")
		f.StringVar(&width, "width", "", "window: its width, as 1m or 1h")
		f.StringVar(&lateness, "lateness", "", "window: count a record as late when it is this much older than the latest before it")
		f.BoolVar(&b.SkipGap, "skip-gap", false, "go on when the stream dropped bytes the state has not read, and count them")
		f.BoolVar(&b.Compact, "compact", false, "merge every run into one")
	case "get":
		f.Var((*streamList)(&q.Keys), "key", "key to read (repeatable)")
		f.StringVar(&from, "from", "", "window: the first start")
		f.StringVar(&to, "to", "", "window: the start to stop before")
		f.Uint64Var(&q.Generation, "generation", 0, "a kept generation (default the newest)")
		f.BoolVar(&q.Deleted, "deleted", false, "latest: also keys whose last record deleted them")
	case "verify":
		f.Uint64Var(&q.Generation, "generation", 0, "a kept generation (default the newest)")
	case "retain":
		f.IntVar(&keep, "keep", 0, "generations to keep")
	case "status":
	default:
		usage()
	}
	f.BoolVar(&stats, "stats", false, "print what was read and written to standard error")
	f.Parse(args[1:])
	applyCredentialEnvFallback(f, accessKey, secretKey, region)
	if f.NArg() != 2 {
		usage()
	}
	s, err := newStreamClient(syncClientConfig{Endpoint: *endpoint, Region: *region, Creds: Credentials{AccessKeyID: *accessKey, SecretAccessKey: *secretKey}}, f.Arg(1))
	fail(err)
	c, err := newStreamStateClient(s, f.Arg(0))
	fail(err)
	ctx := context.Background()
	dur := func(s string) *int64 {
		if s == "" {
			return nil
		}
		d, err := time.ParseDuration(s)
		fail(err)
		n := d.Microseconds()
		return &n
	}
	defer func() {
		if stats {
			fmt.Fprintf(os.Stderr, "%s", streamLine(c.stats))
		}
	}()
	switch cmd {
	case "build":
		if specFile != "" {
			data, err := os.ReadFile(specFile)
			fail(err)
			d := json.NewDecoder(bytes.NewReader(data))
			d.DisallowUnknownFields()
			fail(d.Decode(&sp))
		} else if w := dur(width); w != nil {
			sp.Width = *w
		}
		if l := dur(lateness); l != nil {
			sp.Lateness = l
		}
		if sp.Kind != "" {
			b.Spec = &sp
		}
		g, err := c.build(ctx, b)
		fail(err)
		volPrint(g)
	case "get":
		var format string
		if from+to != "" {
			cat, err := s.catalog(ctx)
			fail(err)
			format = cat.Rule.TimeFormat
		}
		q.From, err = streamWhen(from, format)
		fail(err)
		q.To, err = streamWhen(to, format)
		fail(err)
		es, _, _, err := c.query(ctx, q)
		fail(err)
		out := bufio.NewWriter(os.Stdout)
		for _, e := range es {
			out.Write(streamLine(e))
		}
		fail(out.Flush())
	case "status":
		g, err := c.status(ctx)
		fail(err)
		volPrint(g)
	case "verify":
		v, err := c.verify(ctx, q.Generation)
		fail(err)
		volPrint(v)
		if len(v.Problems) > 0 {
			os.Exit(1)
		}
	case "retain":
		r, err := c.retain(ctx, keep)
		fail(err)
		volPrint(r)
	}
}
