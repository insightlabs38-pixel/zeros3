package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

type lr48Slot struct {
	start, end, offset, size, back, payload, wireN int
	tag                                            uint32
	checksum                                       uint32
	raw                                            bool
	rec                                            hcLz4z3Recipe
}

func lr48Slots(t *testing.T, wire, plain []byte) ([]lr48Slot, int, int, int) {
	lim := hcLz4z3Limits{}
	f, e := hcLz4z3_parseDescriptor(wire)
	if e != nil {
		t.Fatal(e)
	}
	pos, off := f.hl, 0
	var slots []lr48Slot
	explicitBytes := 0
	for {
		tag := binary.LittleEndian.Uint32(wire[pos:])
		if tag == 0 {
			break
		}
		wireN := int(tag & 0x7fffffff)
		payload := pos + 4
		next := payload + wireN
		q := lr48Slot{start: pos, offset: off, tag: tag, raw: tag>>31 == 1, payload: payload, wireN: wireN}
		if f.bcks {
			q.checksum = binary.LittleEndian.Uint32(wire[next:])
			next += 4
		}
		q.end = next
		data := wire[payload : payload+wireN]
		q.size = wireN
		if !q.raw {
			history := 0
			if !f.indep {
				history = min(off, hcLz4z3_maxOff)
			}
			body, seq, e := hcLz4z3DecodeH(data, plain[off-history:off], -1, lim)
			if e != nil {
				t.Fatal(e)
			}
			q.size = len(body)
			if !bytes.Equal(body, plain[off:off+q.size]) {
				t.Fatal("block decode differs")
			}
			if f.indep {
				q.rec = lr48TrialLZ(body, seq, true)
			} else {
				q.rec = hcLz4z3Recipe{Kind: hcLz4z3KindExplicit, Seqs: seq}
				n := 0
				for _, s := range seq {
					n += s.Lit
					if s.Match > 0 {
						q.back = max(q.back, s.Off-n)
					}
					n += s.Match
				}
			}
			explicitBytes += len(q.rec.Marshal())
		}
		slots = append(slots, q)
		pos, off = next, off+q.size
	}
	if off != len(plain) {
		t.Fatal("frame end differs")
	}
	return slots, f.hl, pos, explicitBytes
}

func lr48Pick(t *testing.T, lo, hi int, head, foot []byte, slots []lr48Slot, plain []byte, checksum bool) ([]byte, int, int) {
	var out []byte
	emit := func(off int, b []byte) {
		l, h := max(0, lo-off), min(len(b), hi-off)
		if l < h {
			out = append(out, b[l:h]...)
		}
	}
	emit(0, head)
	touched, visits := 0, 0
	for _, q := range slots {
		if q.end <= lo || q.start >= hi {
			continue
		}
		visits++
		data := plain[q.offset : q.offset+q.size]
		touched += len(data) + q.back
		if !q.raw {
			var e error
			data, e = q.rec.Replay(plain[q.offset-q.back:q.offset], data, hcLz4z3Limits{})
			if e != nil || len(data) != q.wireN {
				t.Fatalf("slot replay %v", e)
			}
		}
		ob := binary.LittleEndian.AppendUint32(nil, q.tag)
		ob = append(ob, data...)
		if checksum {
			ob = binary.LittleEndian.AppendUint32(ob, q.checksum)
		}
		emit(q.start, ob)
	}
	footPos := len(head)
	if len(slots) != 0 {
		footPos = slots[len(slots)-1].end
	}
	emit(footPos, foot)
	return out, touched, visits
}

type lr48ReadCount struct {
	r *bytes.Reader
	n int
}

func (r *lr48ReadCount) Read(p []byte) (int, error) { n, e := r.r.Read(p); r.n += n; return n, e }

var lr48Stop = errors.New("end of validated range")

type lr48RangeSink struct {
	lo, hi, pos int
	b           []byte
}

func (w *lr48RangeSink) Write(p []byte) (int, error) {
	a, b := max(0, w.lo-w.pos), min(len(p), w.hi-w.pos)
	if a < b {
		w.b = append(w.b, p[a:b]...)
	}
	w.pos += len(p)
	if w.pos >= w.hi {
		return len(p), lr48Stop
	}
	return len(p), nil
}

var _ io.Writer = (*lr48RangeSink)(nil)

func TestLR48FrameCompressedRanging(t *testing.T) {
	fmt.Println("object\tcompressed\tlogical\tblocks\tstock_recipe\tindexed_recipe_payload\tflat_index_20B_each\tread_samples\tlogical_read_pooled\tlogical_streaming_prefix\tlogical_full_baseline\tvisited_blocks\tmax_history")
	for _, line := range strings.Split(strings.TrimSpace(string(lr48File(t, "manifest.tsv"))), "\n") {
		f := strings.Split(line, "\t")
		if f[0] != "frame" {
			continue
		}
		wire, plain := lr48File(t, f[2]), lr48File(t, f[1])
		slots, head, foot, encoded := lr48Slots(t, wire, plain)
		_, old, _, e := hcLz4z3AnalyzeFrames(wire, hcLz4z3Limits{})
		if e != nil {
			t.Fatal(e)
		}
		cells := 0
		work := 0
		blocks := 0
		edge := 0
		streamed := 0
		check := func(lo, n int) {
			lo = min(lo, len(wire))
			hi := min(lo+n, len(wire))
			actual, touched, visited := lr48Pick(t, lo, hi, wire[:head], wire[foot:], slots, plain, wire[4]&16 != 0)
			if !bytes.Equal(actual, wire[lo:hi]) {
				t.Fatalf("%s %d..%d wrong bytes", f[2], lo, hi)
			}
			sink := &lr48RangeSink{lo: lo, hi: hi}
			r := &lr48ReadCount{r: bytes.NewReader(plain)}
			se := hcLz4z3ReplayFrames(sink, old, r, hcLz4z3Limits{})
			if (se != lr48Stop && se != nil) || !bytes.Equal(sink.b, actual) {
				t.Fatalf("%s streaming baseline %d..%d err=%v", f[2], lo, hi, se)
			}
			streamed += r.n
			cells++
			work += touched
			blocks += visited
		}
		check(0, 1)
		check(len(wire)-1, 1)
		for i := 0; i < 24; i++ {
			check((len(wire)-1)*i/24, 4096)
		}
		for _, b := range slots {
			edge = max(edge, b.back)
			check(b.start-1, 3)
			check(b.end-3, 11)
		}
		fmt.Printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", f[2], len(wire), len(plain), len(slots), len(old), encoded, 20*len(slots), cells, work, streamed, len(plain)*cells, blocks, edge)
	}
}
