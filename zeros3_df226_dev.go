package main

// =============================================================================
// 16zh2. Consumers of streams: places that are proven, kept and taken up again elsewhere (`zeros3 stream consume`, DF226)
//
// A consumer's place in a stream is an offset, the start of a line, and what proves the bytes before it: the segment
// that holds the last of them, the link of that segment's index chain where whole frames end, and the SHA-256 of the
// bytes after those. The chain begins from the stream's header, its id among it. So a receipt (StreamCursor) is
// checked against any copy of the stream, on this server or on another one, restored from a capture, an archive or
// a replica, before a byte is read after it:
//
//	start      the place is the start of what the copy keeps: nothing before it is there to compare
//	row        the place ends a closed segment, and the copy's row for it has the same link
//	index      the copy's index has the link where the frames end, and the bytes after them have the sum
//	expired    retention has dropped bytes after the place: fail, go on from the start with the gap counted, or
//	           read them from another copy (a fallback) and go on here
//	ahead      the copy ends before the place: it lacks what the consumer has taken
//	diverged   the copy has other bytes there: a different history under the same id
//
// Progress is acknowledged where index frames end (and at the end of what was read), after the lines before it were
// written out: into a file, which is synced first and cut back on resumption to the length the receipt counts (each
// line exactly once in that file), or to a writer (at least once: what came after the last acknowledgement comes
// again). The receipt is kept in a file of the consumer's, replaced whole, and on the server as
// PREFIX/consumers/NAME, which only moves forward (If-Match), so a second consumer of the same name is stopped.
//
// Holds. A consumer may keep what it has not taken from retention, for a lease it renews as it goes: a pin with no
// bytes, named consumer/NAME/until/TIME, at the start of the segment it is in. An older program keeps it as any pin,
// for good; this one lets retention drop what an expired hold kept, and the hold with it, in the same commit. Leases
// are at most streamMaxHold; nothing else of a consumer can keep a byte.
// =============================================================================

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	streamCursorVersion = 1
	streamHoldPrefix    = "consumer/"
	streamHoldUntil     = "/until/"
	streamHoldTime      = "20060102T150405Z"
	streamMaxHold       = 30 * 24 * time.Hour
	streamMaxHolds      = 64
	streamCursorEvery   = 4 << 20
	streamCursorMax     = 64 << 10 // bytes of a receipt
)

var (
	errStreamExpired  = errors.New("stream: retention has dropped what comes after this place")
	errStreamAhead    = errors.New("stream: this copy ends before this place")
	errStreamOther    = errors.New("stream: the receipt is of another stream")
	errStreamDiverged = errors.New("stream: this copy has other bytes before this place")
	errStreamNoLine   = errors.New("stream: no line begins at this offset")

	streamEmptySum  = hex.EncodeToString(func() []byte { s := sha256.Sum256(nil); return s[:] }())
	streamNameRule  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	errStreamCursor = errors.New("stream: not a receipt")
)

// StreamProof names the bytes before a place: in segment Base, the frames that cover Covered bytes and end with Link,
// and the SHA-256 of the bytes from there to the place.
type StreamProof struct {
	Base    int64  `json:"base"`
	Covered int64  `json:"covered"`
	Link    string `json:"link"`
	Rest    string `json:"rest"`
}

// StreamPoint is a place in a stream and its proof.
type StreamPoint struct {
	Offset  int64       `json:"offset"`
	Proof   StreamProof `json:"proof"`
	written int64       // what the read had written out when it got there
}

// StreamSelect is what a consumer reads by; its receipt holds it, and goes on only with the same.
type StreamSelect struct {
	From   *int64   `json:"from,omitempty"`
	To     *int64   `json:"to,omitempty"`
	Series []string `json:"series,omitempty"`
}

// StreamCursor is a consumer's receipt: where it is in which stream, and how what it has taken was delivered.
type StreamCursor struct {
	Version  int           `json:"zeros3_stream_cursor"`
	Stream   string        `json:"stream"`
	Consumer string        `json:"consumer,omitempty"`
	StreamPoint
	Select   *StreamSelect `json:"select,omitempty"`
	Seq      int64         `json:"seq"`                 // acknowledgements so far
	Output   int64         `json:"output_bytes"`        // written to the consumer's output in all
	Gap      int64         `json:"gap_bytes,omitempty"` // of the stream passed over by resynchronization, in all
	Delivery string        `json:"delivery"`            // "exactly-once-file" or "at-least-once"
	Time     string        `json:"time"`
}

func parseStreamCursor(b []byte) (*StreamCursor, error) {
	var c StreamCursor
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil {
		return nil, fmt.Errorf("%w: %v", errStreamCursor, err)
	}
	if c.Version != streamCursorVersion {
		return nil, fmt.Errorf("%w: version %d; this program reads %d", errStreamCursor, c.Version, streamCursorVersion)
	}
	p := c.Proof
	if c.Stream == "" || c.Offset < 0 || p.Base < 0 || p.Covered < 0 || p.Base+p.Covered > c.Offset || c.Offset > 0 && (len(p.Link) != 64 || len(p.Rest) != 64) ||
		c.Seq < 0 || c.Output < 0 || c.Gap < 0 || c.Consumer != "" && !streamNameRule.MatchString(c.Consumer) {
		return nil, fmt.Errorf("%w: a field is out of range", errStreamCursor)
	}
	return &c, nil
}

// streamMarkAt is the mark after the lines of b, which begin with m.
func streamMarkAt(p *streamParser, b []byte, m streamMark) streamMark {
	for len(b) > 0 {
		n := bytes.IndexByte(b, '\n') + 1
		if n == 0 {
			n = len(b)
		}
		if now, ok := p.line(bytes.TrimSuffix(b[:n], []byte("\n"))); ok {
			now.series = bytes.Clone(now.series)
			m = now
		}
		b = b[n:]
	}
	return m
}

// rowPoint is the place at the end of a closed segment, proven by its row.
func (c *streamCatalog) rowPoint(at int64) (StreamPoint, bool) {
	for _, s := range c.segs {
		if s.Base+s.Size == at {
			return StreamPoint{Offset: at, Proof: StreamProof{s.Base, s.Size, s.Index, streamEmptySum}}, true
		}
	}
	return StreamPoint{}, false
}

// startPoint is the place at the start of what the catalog keeps.
func (c *streamCatalog) startPoint() StreamPoint {
	if c.start == 0 {
		return StreamPoint{}
	}
	if pt, ok := c.rowPoint(c.start); ok {
		return pt
	}
	link := c.chain(c.start)
	return StreamPoint{Offset: c.start, Proof: StreamProof{c.start, 0, hex.EncodeToString(link[:]), streamEmptySum}}
}

// place checks where a read begins and ends, before anything is read, and sets the reach of a read that ends in
// closed segments.
func (q *StreamQuery) place(cat *streamCatalog) error {
	if q.After == nil && q.Until == 0 {
		return nil
	}
	if q.Pin != "" {
		return errors.New("stream: a read from a place is not a read of a pin")
	}
	after := cat.start
	if q.After != nil {
		if after = *q.After; after < cat.start {
			return fmt.Errorf("%w: it is at %d, the stream now begins at %d", errStreamExpired, after, cat.start)
		}
	}
	if q.Until > 0 && q.Until <= cat.end {
		pt, ok := cat.rowPoint(q.Until)
		if !ok || q.Until < after || q.Until < cat.start {
			return fmt.Errorf("stream: %d is no end of a closed segment after %d", q.Until, after)
		}
		q.reach = pt
	}
	return nil
}

// ---- proofs ----

// prove checks a receipt against this copy of the stream, and says how (see the section's head).
func (c *streamClient) prove(ctx context.Context, cat *streamCatalog, cur *StreamCursor) (string, error) {
	at, pr := cur.Offset, cur.Proof
	switch {
	case cur.Stream != cat.ID:
		return "", fmt.Errorf("%w: it is of %s, this is %s", errStreamOther, cur.Stream, cat.ID)
	case at < cat.start:
		return "", fmt.Errorf("%w: the receipt is at %d, this copy begins at %d", errStreamExpired, at, cat.start)
	case at == cat.start:
		return "start", nil
	}
	if i := slices.IndexFunc(cat.segs, func(s streamSegment) bool { return s.Base == pr.Base }); i >= 0 {
		s := cat.segs[i]
		switch {
		case at > s.Base+s.Size:
			return "", fmt.Errorf("%w: segment %d was closed at %d bytes, the receipt counts %d", errStreamDiverged, s.Base, s.Size, at-s.Base)
		case at == s.Base+s.Size && pr.Covered == s.Size:
			if pr.Link != s.Index || pr.Rest != streamEmptySum {
				return "", fmt.Errorf("%w: segment %d", errStreamDiverged, s.Base)
			}
			return "row", nil
		}
		return c.proveBytes(ctx, cat, cur, false)
	}
	switch {
	case pr.Base == cat.end:
		return c.proveBytes(ctx, cat, cur, true)
	case pr.Base > cat.end:
		return "", fmt.Errorf("%w: it has closed segments up to %d, the receipt is in segment %d", errStreamAhead, cat.end, pr.Base)
	}
	return "", fmt.Errorf("%w: no segment begins at %d", errStreamDiverged, pr.Base)
}

// proveBytes compares the receipt with the segment's index, or with its bytes where the index does not reach, and with
// the bytes after the frames.
func (c *streamClient) proveBytes(ctx context.Context, cat *streamCatalog, cur *StreamCursor, open bool) (how string, err error) {
	pr := cur.Proof
	short := func(what string) (string, error) {
		if open {
			return "", fmt.Errorf("%w: segment %d has fewer bytes than the receipt (%s)", errStreamAhead, pr.Base, what)
		}
		return "", fmt.Errorf("%w: segment %d, %s", errStreamDiverged, pr.Base, what)
	}
	link, how := cat.chain(pr.Base), "index"
	if pr.Covered > 0 {
		idx, _, _, _, err := c.get(ctx, c.key("idx", pr.Base), 0, -1, &c.stats.IndexBytes)
		if err != nil {
			return "", err
		}
		_, _, done, l, _, ferr := streamFrames(idx, link, pr.Covered)
		if ferr != nil || done < pr.Covered { // short, lost or damaged: the bytes are indexed again
			b, err := c.bytes(ctx, pr.Base, 0, pr.Covered)
			if err != nil {
				return "", err
			}
			if int64(len(b)) < pr.Covered {
				return short("indexed")
			}
			x := cat.indexer(cat.parser, pr.Base, cat.before(pr.Base))
			x.add(b)
			done, l, how = x.done, x.chain, "bytes"
		}
		if done != pr.Covered || hex.EncodeToString(l[:]) != pr.Link {
			return "", fmt.Errorf("%w: segment %d, frames up to %d", errStreamDiverged, pr.Base, pr.Covered)
		}
	} else if pr.Link != hex.EncodeToString(link[:]) {
		return "", fmt.Errorf("%w: segment %d belongs to another stream or rule", errStreamDiverged, pr.Base)
	}
	n := cur.Offset - pr.Base - pr.Covered
	b, err := c.bytes(ctx, pr.Base, pr.Covered, n)
	if err != nil {
		return "", err
	}
	if int64(len(b)) < n {
		return short("after the frames")
	}
	if s := sha256.Sum256(b); hex.EncodeToString(s[:]) != pr.Rest {
		return "", fmt.Errorf("%w: segment %d, bytes %d to %d", errStreamDiverged, pr.Base, pr.Covered, cur.Offset-pr.Base)
	}
	return how, nil
}

// bytes reads n bytes of segment base from off, fewer where it ends.
func (c *streamClient) bytes(ctx context.Context, base, off, n int64) ([]byte, error) {
	var out []byte
	for int64(len(out)) < n {
		b, size, _, ok, err := c.get(ctx, c.key("log", base), off+int64(len(out)), min(n-int64(len(out)), 4<<20), &c.stats.ProofBytes)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		out = append(out, b...)
		if off+int64(len(out)) >= size {
			break
		}
	}
	return out, nil
}

// ---- receipts kept by the server ----

func (c *streamClient) cursorKey(name string) string { return c.prefix + "consumers/" + name }

// cursorGet reads the server's receipt of a consumer; nil when there is none.
func (c *streamClient) cursorGet(ctx context.Context, name string) (*StreamCursor, string, error) {
	var n int64
	b, _, etag, ok, err := c.get(ctx, c.cursorKey(name), 0, -1, &n)
	if err != nil || !ok {
		return nil, "", err
	}
	cur, err := parseStreamCursor(b)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", c.cursorKey(name), err)
	}
	return cur, etag, nil
}

// cursorPut moves the server's receipt forward to cur. etag is the one it was read with ("": unknown, it is read).
func (c *streamClient) cursorPut(ctx context.Context, cur *StreamCursor, etag string, known bool) (string, error) {
	body := streamLine(cur)
	for try := 0; ; try++ {
		if !known {
			have, tag, err := c.cursorGet(ctx, cur.Consumer)
			if err != nil {
				return "", err
			}
			if have != nil {
				switch {
				case have.Stream != cur.Stream:
					return "", fmt.Errorf("%w: the server's receipt of %q is of stream %s", errStreamOther, cur.Consumer, have.Stream)
				case have.Offset > cur.Offset || have.Offset == cur.Offset && have.Seq > cur.Seq:
					return "", fmt.Errorf("%w: consumer %q is at %d on the server, ahead of %d: another one of that name goes on", errStreamConflict, cur.Consumer, have.Offset, cur.Offset)
				}
			}
			etag, known = tag, true
		}
		h := map[string]string{"Content-Type": "application/json", "If-None-Match": "*"}
		if etag != "" {
			delete(h, "If-None-Match")
			h["If-Match"] = etag
		}
		resp, data, err := c.cfg.signAndDo(ctx, http.MethodPut, syncObjectPath(c.cfg.Bucket, c.cursorKey(cur.Consumer)), body, h)
		if err != nil {
			return "", err
		}
		if resp.StatusCode == http.StatusOK {
			return resp.Header.Get("Etag"), nil
		}
		if resp.StatusCode != http.StatusPreconditionFailed && resp.StatusCode != http.StatusConflict || try >= 4 {
			return "", fmt.Errorf("stream: %s: %w", c.cursorKey(cur.Consumer), nativeError(resp, data))
		}
		known = false
	}
}

// ---- holds ----

func streamHoldName(name string, until time.Time) string {
	return streamHoldPrefix + name + streamHoldUntil + until.UTC().Format(streamHoldTime)
}

// streamHold reads a hold's name: whose it is and until when. ok is false for any other pin.
func streamHold(pin string) (name string, until time.Time, ok bool) {
	rest, ok := strings.CutPrefix(pin, streamHoldPrefix)
	if !ok {
		return "", until, false
	}
	name, at, ok := strings.Cut(rest, streamHoldUntil)
	if !ok || !streamNameRule.MatchString(name) {
		return "", until, false
	}
	until, err := time.Parse(streamHoldTime, at)
	return name, until, err == nil
}

func (c *streamClient) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

// expired is whether pin is a hold whose lease has ended.
func (c *streamClient) expired(p streamPin) bool {
	_, until, ok := streamHold(p.Name)
	return ok && !c.clock().Before(until)
}

// commitRows is commit with several rows, appended together.
func (c *streamClient) commitRows(ctx context.Context, change func(*streamCatalog) ([]streamRow, error)) (*streamCatalog, error) {
	for try := 0; ; try++ {
		cat, err := c.catalog(ctx)
		if err != nil {
			return nil, err
		}
		rows, err := change(cat)
		if err != nil || len(rows) == 0 {
			return cat, err
		}
		var lines []byte
		for _, r := range rows {
			if err := cat.apply(r); err != nil {
				return nil, fmt.Errorf("stream: this would not make a catalog: %w", err)
			}
			lines = append(lines, streamLine(r)...)
		}
		etag, err := c.extend(ctx, c.prefix+"catalog", cat.size, cat.etag, lines)
		if err == nil {
			cat.size, cat.etag = cat.size+int64(len(lines)), etag
			return cat, nil
		}
		if !errors.Is(err, errStreamConflict) || try >= 10 {
			return nil, err
		}
	}
}

// hold keeps the stream from base on for consumer name until the given time, in place of what it kept before. Nothing is
// written when a hold of that start lasts at least until renew.
func (c *streamClient) hold(ctx context.Context, name string, base int64, until, renew time.Time) (*streamPin, error) {
	var kept *streamPin
	_, err := c.commitRows(ctx, func(cat *streamCatalog) ([]streamRow, error) {
		var rows []streamRow
		start, holds := max(base, cat.start), 0
		for _, p := range cat.pins {
			n, at, ok := streamHold(p.Name)
			if !ok {
				continue
			}
			if holds++; n != name {
				continue
			}
			if p.Start == start && !at.Before(renew) {
				kept = &p
				return nil, nil
			}
			rows, holds = append(rows, streamRow{Unpin: p.Name}), holds-1
		}
		if holds >= streamMaxHolds {
			return nil, fmt.Errorf("stream: it has %d holds, the most it takes", holds)
		}
		p := streamPin{Name: streamHoldName(name, until), Start: start, End: start}
		if cat.pin(p.Name) != nil {
			p.Name = streamHoldName(name, until.Add(time.Second))
		}
		p.Digest = cat.digest(p)
		kept = &p
		return append(rows, streamRow{Pin: &p}), nil
	})
	return kept, err
}

// release ends what a consumer has on the server: its holds, and its receipt there.
func (c *streamClient) release(ctx context.Context, name string) (holds int, err error) {
	if err := c.writes(); err != nil {
		return 0, err
	}
	if _, err = c.commitRows(ctx, func(cat *streamCatalog) (rows []streamRow, _ error) {
		for _, p := range cat.pins {
			if n, _, ok := streamHold(p.Name); ok && n == name {
				rows = append(rows, streamRow{Unpin: p.Name})
			}
		}
		holds = len(rows)
		return rows, nil
	}); err != nil {
		return 0, err
	}
	resp, b, err := c.cfg.signAndDo(ctx, http.MethodDelete, syncObjectPath(c.cfg.Bucket, c.cursorKey(name)), nil, nil)
	if err != nil {
		return holds, err
	}
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		return holds, fmt.Errorf("stream: DELETE %s: %w", c.cursorKey(name), nativeError(resp, b))
	}
	return holds, nil
}

// StreamConsumer is what the server knows of one consumer.
type StreamConsumer struct {
	Name    string        `json:"name"`
	Cursor  *StreamCursor `json:"receipt,omitempty"`
	Lag     int64         `json:"lag_bytes"` // from its place to the end of the stream
	Hold    int64         `json:"hold,omitempty"`
	Until   string        `json:"until,omitempty"`
	Expired bool          `json:"expired,omitempty"`
	Behind  bool          `json:"behind_start,omitempty"` // retention dropped what it had not taken
}

// consumers lists the receipts and holds kept in the stream.
func (c *streamClient) consumers(ctx context.Context) ([]StreamConsumer, error) {
	st, err := c.status(ctx)
	if err != nil {
		return nil, err
	}
	cfg := c.cfg
	keys, err := listSourceObjects(cfg, c.prefix+"consumers/")
	if err != nil {
		return nil, err
	}
	byName := map[string]*StreamConsumer{}
	get := func(name string) *StreamConsumer {
		if byName[name] == nil {
			byName[name] = &StreamConsumer{Name: name}
		}
		return byName[name]
	}
	for _, k := range keys {
		name := strings.TrimPrefix(k.Key, c.prefix+"consumers/")
		if !streamNameRule.MatchString(name) {
			continue
		}
		cur, _, err := c.cursorGet(ctx, name)
		if err != nil {
			return nil, err
		}
		if cur != nil {
			e := get(name)
			e.Cursor, e.Lag, e.Behind = cur, max(st.End-cur.Offset, 0), cur.Offset < st.Start
		}
	}
	for _, p := range st.Pins {
		if n, until, ok := streamHold(p.Name); ok {
			e := get(n)
			e.Hold, e.Until, e.Expired = p.Start, until.Format(time.RFC3339), c.expired(p)
		}
	}
	var out []StreamConsumer
	for _, e := range byName {
		out = append(out, *e)
	}
	slices.SortFunc(out, func(a, b StreamConsumer) int { return cmp.Compare(a.Name, b.Name) })
	return out, nil
}

// ---- consuming ----

// StreamConsume is one run of `zeros3 stream consume`.
type StreamConsume struct {
	Consumer string        // name; with it the receipt is also kept by the server, unless NoCommit
	Receipt  string        // the consumer's own file of its receipt ("": none)
	Out      io.Writer     // where lines go, at least once
	File     *os.File      // or a file of them, exactly once: it is cut back to the receipt's length
	Select   StreamSelect  // what it reads
	Resync   string        // when retention dropped what comes next: "" fails, "earliest" goes on from the start
	Fallback *streamClient // a copy that may still have it
	Hold     time.Duration // keep the stream from the consumer's place on, so long, renewed as it goes
	Every    int64         // acknowledge about so many bytes of the stream apart (default 4 MiB)
	NoCommit bool          // keep nothing on the server
}

// StreamConsumed is what one run did.
type StreamConsumed struct {
	Cursor   StreamCursor `json:"receipt"`
	From     int64        `json:"from"`
	Proven   string       `json:"proven"` // how the place it began at was proven
	Gap      int64        `json:"gap_bytes,omitempty"`
	Fallback int64        `json:"fallback_bytes,omitempty"` // of the stream read from the fallback
	Written  int64        `json:"written_bytes"`
	Acks     int          `json:"acks"`
	Hold     string       `json:"hold,omitempty"`
	First    float64      `json:"first_line_seconds,omitempty"` // until the first line was written
	Stats    StreamStats  `json:"stats"`
	Back     *StreamStats `json:"fallback_stats,omitempty"`
}

type streamCounter struct {
	w     io.Writer
	n     int64
	first func()
}

func (w *streamCounter) Write(b []byte) (int, error) {
	if w.first != nil && len(b) > 0 {
		w.first()
		w.first = nil
	}
	n, err := w.w.Write(b)
	w.n += int64(n)
	return n, err
}

// writeStreamReceipt replaces the receipt file whole, durably.
func writeStreamReceipt(path string, cur *StreamCursor) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(streamLine(cur)); err != nil {
		tmp.Close()
		return err
	}
	if err := cmp.Or(tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	return syncDir(filepath.Dir(path))
}

func readStreamReceipt(path string) (*StreamCursor, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(b) > streamCursorMax {
		return nil, fmt.Errorf("%s: %w: too long", path, errStreamCursor)
	}
	cur, err := parseStreamCursor(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return cur, nil
}

func (s *StreamSelect) query() StreamQuery { return StreamQuery{From: s.From, To: s.To, Series: s.Series} }

func (s *StreamSelect) same(o *StreamSelect) bool {
	if o == nil {
		o = &StreamSelect{}
	}
	eq := func(a, b *int64) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }
	return eq(s.From, o.From) && eq(s.To, o.To) && slices.Equal(s.Series, o.Series)
}

// consume reads a stream from the consumer's place to its present end, writes the lines it selects and acknowledges as
// it goes.
func (c *streamClient) consume(ctx context.Context, cfg StreamConsume) (res StreamConsumed, err error) {
	if cfg.Consumer != "" && !streamNameRule.MatchString(cfg.Consumer) {
		return res, fmt.Errorf("stream: %q is no consumer name (letters, digits, '.', '_', '-'; 64 at most)", cfg.Consumer)
	}
	if cfg.Hold < 0 || cfg.Hold > streamMaxHold || cfg.Hold > 0 && (cfg.Consumer == "" || cfg.NoCommit) {
		return res, fmt.Errorf("stream: a hold lasts up to %v and belongs to a named consumer that the server knows", streamMaxHold)
	}
	if (cfg.Out == nil) == (cfg.File == nil) || cfg.Resync != "" && cfg.Resync != "earliest" {
		return res, errors.New("stream: consume writes to a writer or to a file, and resynchronizes to \"earliest\" or not at all")
	}
	commit := cfg.Consumer != "" && !cfg.NoCommit
	if commit {
		if err := c.writes(); err != nil {
			return res, err
		}
	}
	started := time.Now()
	cat, err := c.catalog(ctx)
	if err != nil {
		return res, err
	}
	// Where it is: its own receipt, else the server's, else the start.
	var cur *StreamCursor
	if cfg.Receipt != "" {
		if cur, err = readStreamReceipt(cfg.Receipt); err != nil {
			return res, err
		}
	}
	local := cur != nil
	etag, known := "", false
	if cur == nil && cfg.Consumer != "" {
		if cur, etag, err = c.cursorGet(ctx, cfg.Consumer); err != nil {
			return res, err
		}
		known = commit
		if cur != nil {
			cur.Output = 0 // it counts what this consumer's output holds
		}
	}
	moved := cur == nil // an acknowledgement is due even where nothing follows
	if cur == nil {
		cur = &StreamCursor{Version: streamCursorVersion, Stream: cat.ID, Consumer: cfg.Consumer, StreamPoint: cat.startPoint()}
		if len(cfg.Select.Series) > 0 || cfg.Select.From != nil || cfg.Select.To != nil {
			sel := cfg.Select
			cur.Select = &sel
		}
	}
	switch {
	case cfg.Consumer != "" && cur.Consumer != "" && cur.Consumer != cfg.Consumer:
		return res, fmt.Errorf("stream: the receipt is of consumer %q", cur.Consumer)
	case !cfg.Select.same(cur.Select):
		return res, errors.New("stream: the receipt reads by another selection; a new consumer reads by this one")
	}
	cur.Consumer = cmp.Or(cur.Consumer, cfg.Consumer)
	cur.Delivery = "at-least-once"
	var out io.Writer = cfg.Out
	if cfg.File != nil {
		if cfg.Receipt != "" {
			cur.Delivery = "exactly-once-file"
		}
		fi, err := cfg.File.Stat()
		if err != nil {
			return res, err
		}
		if fi.Size() < cur.Output || !local && fi.Size() > 0 {
			return res, fmt.Errorf("stream: the output has %d bytes, the consumer's own receipt counts %d: it is not this consumer's", fi.Size(), cur.Output)
		}
		if err := cfg.File.Truncate(cur.Output); err != nil {
			return res, err
		}
		if _, err := cfg.File.Seek(cur.Output, io.SeekStart); err != nil {
			return res, err
		}
		out = cfg.File
	}
	w := &streamCounter{w: out, first: func() { res.First = time.Since(started).Seconds() }}
	res.From = cur.Offset
	base := cur.Output
	holdStart, holdUntil := int64(-1), time.Time{}
	synced := false // the server has cur
	var put func() error
	ack := func(pt StreamPoint) error {
		if pt.Offset < cur.Offset {
			return nil
		}
		if pt.Offset == cur.Offset && !moved {
			if commit && !synced { // a run before was stopped between its receipt and the server's
				return put()
			}
			return nil
		}
		if cfg.File != nil {
			if err := cfg.File.Sync(); err != nil {
				return err
			}
		}
		next := *cur
		next.StreamPoint, next.Seq, next.Output = pt, cur.Seq+1, base+pt.written
		next.Time = time.Now().UTC().Format(time.RFC3339Nano)
		if cfg.Receipt != "" {
			if err := writeStreamReceipt(cfg.Receipt, &next); err != nil {
				return err
			}
		}
		*cur = next
		res.Acks++
		synced, moved = false, false
		if !commit {
			return nil
		}
		return put()
	}
	put = func() error {
		tag, err := c.cursorPut(ctx, cur, etag, known)
		if err != nil {
			return err
		}
		etag, known, synced = tag, true, true
		if pt := cur.StreamPoint; cfg.Hold > 0 {
			now := c.clock()
			if from := pt.Proof.Base; from > holdStart || holdUntil.Sub(now) < cfg.Hold/2 {
				p, err := c.hold(ctx, cfg.Consumer, from, now.Add(cfg.Hold).Truncate(time.Second), now.Add(cfg.Hold/2))
				if err != nil {
					return err
				}
				_, holdUntil, _ = streamHold(p.Name)
				holdStart, res.Hold = from, p.Name
			}
		}
		return nil
	}
	how, err := c.prove(ctx, cat, cur)
	if errors.Is(err, errStreamExpired) && cfg.Fallback != nil {
		var back StreamStats
		how, back, err = c.fallback(ctx, cat, cur, cfg, w, ack)
		res.Back, res.Fallback = &back, cat.start-res.From
	}
	if errors.Is(err, errStreamExpired) && cfg.Resync == "earliest" {
		gap := cat.start - cur.Offset
		cur.Gap, res.Gap, how, err = cur.Gap+gap, gap, "resync", nil
		cur.StreamPoint, moved = cat.startPoint(), true
	}
	if err != nil {
		return res, err
	}
	res.Proven = how
	q := cfg.Select.query()
	after := cur.Offset
	q.After, q.Every, q.Progress = &after, cmp.Or(cfg.Every, streamCursorEvery), ack
	base, c.stats.Bytes = cur.Output, 0
	if err := c.readFrom(ctx, w, &q, cat); err != nil {
		return res, err
	}
	reach := q.reach
	reach.written = c.stats.Bytes
	if pt, ok := cat.rowPoint(reach.Offset); ok && reach.Offset == reach.Proof.Base && reach.Offset > 0 {
		reach = pt
	}
	if reach.Offset == 0 {
		reach = StreamPoint{}
	}
	if err := ack(reach); err != nil {
		return res, err
	}
	res.Cursor, res.Written, res.Stats = *cur, w.n, c.stats
	return res, nil
}

// fallback reads what retention dropped here from another copy, up to where this copy begins, and checks that they meet.
func (c *streamClient) fallback(ctx context.Context, cat *streamCatalog, cur *StreamCursor, cfg StreamConsume, w io.Writer, ack func(StreamPoint) error) (string, StreamStats, error) {
	fb := cfg.Fallback
	fcat, err := fb.catalog(ctx)
	if err != nil {
		return "", fb.stats, err
	}
	how, err := fb.prove(ctx, fcat, cur)
	if err != nil {
		return "", fb.stats, fmt.Errorf("the fallback: %w", err)
	}
	seam := cat.start
	// The copies meet where this one begins: the fallback's segment that ends there goes on with the mark this
	// copy's first line goes on with, and a segment that both have from there has the same index.
	i := slices.IndexFunc(fcat.segs, func(s streamSegment) bool { return s.Base+s.Size == seam })
	if i < 0 {
		return "", fb.stats, fmt.Errorf("%w: the fallback closed no segment at %d, where this copy begins", errStreamExpired, seam)
	}
	if m := fcat.segs[i].Last.mark(); m.set != cat.begin.set || m.time != cat.begin.time || !bytes.Equal(m.series, cat.begin.series) {
		return "", fb.stats, fmt.Errorf("%w: the fallback and this copy do not meet at %d", errStreamDiverged, seam)
	}
	for _, s := range fcat.segs {
		if j := slices.IndexFunc(cat.segs, func(t streamSegment) bool { return t.Base == s.Base && t.Base >= seam }); j >= 0 && (cat.segs[j].Index != s.Index || cat.segs[j].Size != s.Size) {
			return "", fb.stats, fmt.Errorf("%w: segment %d differs in the fallback", errStreamDiverged, s.Base)
		}
	}
	q := cfg.Select.query()
	after := cur.Offset
	q.After, q.Until, q.Every, q.Progress = &after, seam, cmp.Or(cfg.Every, streamCursorEvery), ack
	fb.stats.Bytes = 0
	if err := fb.readFrom(ctx, w, &q, fcat); err != nil {
		return "", fb.stats, fmt.Errorf("the fallback: %w", err)
	}
	q.reach.written = fb.stats.Bytes
	if err := ack(q.reach); err != nil {
		return "", fb.stats, err
	}
	return "fallback-" + how, fb.stats, nil
}
