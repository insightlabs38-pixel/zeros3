package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type vb374Edit struct {
	kind   byte
	off, n int64
	data   []byte
}

func vb374Frame(edits []vb374Edit) []byte {
	b := binary.LittleEndian.AppendUint32([]byte("ZVE1"), uint32(len(edits)))
	for _, x := range edits {
		b = append(b, x.kind)
		b = binary.LittleEndian.AppendUint64(b, uint64(x.off))
		b = binary.LittleEndian.AppendUint64(b, uint64(x.n))
		if x.kind == 1 {
			b = append(b, x.data...)
		}
	}
	return b
}
func vb374Single(l *df149Lab, h string, x vb374Edit) map[string]any {
	q := fmt.Sprintf("handle=%s&offset=%d", h, x.off)
	if x.kind == 1 {
		return l.must("PUT", "write", q, x.data)
	}
	op := "zero"
	if x.kind == 3 {
		op = "discard"
	}
	return l.must("POST", op, fmt.Sprintf("%s&length=%d", q, x.n), nil)
}
func TestBacklogVolumeEditVector374(t *testing.T) {
	source, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	l := newDF149Lab(t, s)
	for _, count := range []int{64, 256, 1024} {
		edits := make([]vb374Edit, count)
		want := make([]byte, 4<<20)
		for i := range edits {
			n := int64(4096)
			if i%7 == 0 {
				n = 512
			}
			off := int64(i*7919) % int64(len(want)-int(n))
			x := vb374Edit{kind: 1, off: off, n: n, data: source[1<<20+i*4096 : 1<<20+i*4096+int(n)]}
			if i%11 == 3 {
				x.kind, x.data = 2, nil
			} else if i%13 == 5 {
				x.kind, x.data = 3, nil
			}
			if x.kind == 1 {
				copy(want[off:off+n], x.data)
			} else {
				clear(want[off : off+n])
			}
			edits[i] = x
		}
		for _, width := range []int{1, 16, 64, 256} {
			if width > count {
				continue
			}
			vol := l.must("POST", "create", "", map[string]any{"size": len(want)})["volume"].(string)
			h := l.must("POST", "open", "", map[string]any{"volume": vol, "mode": "write"})["handle"].(string)
			at := time.Now()
			var req, wire int
			for i := 0; i < count; {
				end := min(i+width, count)
				var res map[string]any
				if width == 1 {
					res = vb374Single(l, h, edits[i])
					wire += len(edits[i].data)
				} else {
					b := vb374Frame(edits[i:end])
					wire += len(b)
					res = l.must("PUT", "editv", "handle="+h, b)
					if res["applied"] != float64(end-i) {
						t.Fatal("applied count", res)
					}
				}
				req++
				if res["sequence"] != float64(end) {
					t.Fatal("sequence", res, end)
				}
				i = end
			}
			if r := l.must("POST", "flush", "handle="+h, nil); r["durable_sequence"] != float64(count) {
				t.Fatal("durable", r)
			}
			wall := time.Since(at)
			p := l.must("POST", "publish", "handle="+h, nil)
			if p["sequence"] != float64(count) {
				t.Fatal(p)
			}
			_, _, got := l.call("GET", "read", "volume="+vol+"&offset=0&length=4194304", nil)
			if !bytes.Equal(got, want) {
				t.Fatal("exact signed native whole read", count, width)
			}
			l.must("POST", "close", "handle="+h, nil)
			t.Logf("edits=%d group=%d signed_edit_requests=%d framed_payload=%d edit_and_flush_wall=%s exact=true", count, width, req, wire, wall)
		}
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal(e, vr.Issues)
	}
}
func TestBacklogVolumeEditVector374Validation(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	l := newDF149Lab(t, s)
	vol := l.must("POST", "create", "", map[string]any{"size": 1 << 20})["volume"].(string)
	h := l.must("POST", "open", "", map[string]any{"volume": vol, "mode": "write"})["handle"].(string)
	q := "handle=" + h
	first := vb374Edit{kind: 1, off: 123, n: 4, data: []byte("kept")}
	good := vb374Frame([]vb374Edit{first, {kind: 2, off: 200, n: 5}})
	for _, bad := range [][]byte{nil, good[:len(good)-1], append(bytes.Clone(good), 0), vb374Frame([]vb374Edit{{kind: 1, off: 0, n: 4, data: []byte("x")}}), vb374Frame([]vb374Edit{{kind: 2, off: 0, n: 0}})} {
		l.refused("InvalidArgument", "PUT", "editv", q, bad)
	}
	l.refused("InvalidRange", "PUT", "editv", q, vb374Frame([]vb374Edit{first, {kind: 2, off: 1 << 20, n: 1}}))
	l.refused("InvalidArgument", "PUT", "editv", q+"&flush=yes", good)
	if o := l.must("GET", "status", q, nil); o["sequence"] != 0.0 {
		t.Fatal("validation changed session", o)
	}
	if _, _, b := l.call("GET", "read", q+"&offset=0&length=4096", nil); !bytes.Equal(b, make([]byte, 4096)) {
		t.Fatal("validation not atomic")
	}
	r := l.must("PUT", "editv", q+"&flush=1", good)
	if r["applied"] != 2.0 || r["sequence"] != 2.0 || r["durable_sequence"] != 2.0 {
		t.Fatal(r)
	}
	rh := l.must("POST", "open", "", map[string]any{"volume": vol, "mode": "read"})["handle"].(string)
	l.refused("ReadOnlyHandle", "PUT", "editv", "handle="+rh, good)
	l.must("POST", "close", "handle="+rh, nil)
	l.must("POST", "close", q, nil)
}
func TestBacklogVolumeEditVector374FlushFailure(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	l := newDF149Lab(t, s)
	vol := l.must("POST", "create", "", map[string]any{"size": 1 << 20})["volume"].(string)
	h := l.must("POST", "open", "", map[string]any{"volume": vol, "mode": "write"})["handle"].(string)
	q := "handle=" + h
	l.must("PUT", "write", q+"&offset=100&flush=1", []byte("kept"))
	handle, release, e := s.volHandles.use(h)
	if e != nil {
		t.Fatal(e)
	}
	// Owned native flush failure injection follows the unchanged owner test.
	handle.sess.flushMu.Lock()
	if handle.sess.log == nil {
		t.Fatal("no log")
	}
	e = handle.sess.log.f.Close()
	handle.sess.flushMu.Unlock()
	release()
	if e != nil {
		t.Fatal(e)
	}
	st, code, body := l.call("PUT", "editv", q+"&flush=1", vb374Frame([]vb374Edit{{kind: 1, off: 5000, n: 4, data: []byte("lost")}, {kind: 1, off: 9000, n: 4, data: []byte("gone")}}))
	var res volVectorReply
	if e = json.Unmarshal(body, &res); e != nil || st != 409 || code != "PartialBatch" || res.Applied != 2 || res.Sequence != 3 || res.Durable != 1 || strings.TrimSpace(res.Message) == "" {
		t.Fatal(st, code, res, e)
	}
	l.refused("SessionFailed", "PUT", "write", q+"&offset=1", []byte("x"))
	l.ts.Close()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	d, e := s.VolumeOpenSession(vol, 0, [16]byte{2})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	if _, seq := d.Recovered(); seq != 1 {
		t.Fatal("durability receipt lied", seq)
	}
	b := make([]byte, 4)
	if _, e = d.ReadAt(b, 100); e != nil || string(b) != "kept" {
		t.Fatal("last durable bytes", b, e)
	}
	for _, off := range []int64{5000, 9000} {
		if _, e = d.ReadAt(b, off); e != nil || !bytes.Equal(b, make([]byte, 4)) {
			t.Fatal("unacknowledged content", b, e)
		}
	}
}
