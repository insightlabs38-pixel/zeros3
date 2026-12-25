package main

import (
	"bufio"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type cp1065 struct {
	Off  int64  `json:"off"`
	Bit  int64  `json:"bit"`
	Dict []byte `json:"dict"`
}
type index1065 struct {
	Origin string   `json:"origin"`
	DiffID string   `json:"diffid"`
	Span   int64    `json:"span"`
	Rows   []cp1065 `json:"rows"`
}
type build1065 struct {
	w     *repDFWindow
	lists []index1065
	last  int64
	h     hash.Hash
	limit int64
}

func (h *build1065) flush() error {
	n := h.w.Len()
	if n > h.limit {
		return fmt.Errorf("decoded resource bound")
	}
	if n > h.last {
		h.h.Write(h.w.Read(h.last, n))
		h.last = n
	}
	return nil
}
func (h *build1065) step() error {
	if h.w.Len()-h.last >= 16<<10 {
		return h.flush()
	}
	return nil
}
func (h *build1065) BeginBlock(b *repDFBlock) error {
	off := h.w.Len()
	for i := range h.lists {
		l := &h.lists[i]
		if len(l.Rows) == 0 || off-l.Rows[len(l.Rows)-1].Off >= l.Span {
			raw := h.w.Read(max(0, off-(32<<10)), off)
			var buf bytes.Buffer
			z, e := flate.NewWriter(&buf, 1)
			if e != nil {
				return e
			}
			if _, e = z.Write(raw); e != nil {
				return e
			}
			if e = z.Close(); e != nil {
				return e
			}
			l.Rows = append(l.Rows, cp1065{off, b.StartBit, buf.Bytes()})
		}
	}
	return nil
}
func (h *build1065) Token(repDFToken) error          { return h.step() }
func (h *build1065) StoredData([]byte) error         { return h.step() }
func (h *build1065) EndBlock(*repDFBlock, int) error { return h.step() }

var enough1065 = errors.New("target range complete")

type range1065 struct {
	w          *repDFWindow
	lo, hi, at int64
	value      []byte
}

func (h *range1065) step() error {
	n := h.w.Len()
	start := max(h.lo, h.at)
	end := min(h.hi, n)
	if end > start {
		h.value = append(h.value, h.w.Read(start, end)...)
	}
	h.at = n
	if len(h.value) == int(h.hi-h.lo) {
		return enough1065
	}
	return nil
}
func (h *range1065) BeginBlock(*repDFBlock) error    { return h.step() }
func (h *range1065) Token(repDFToken) error          { return h.step() }
func (h *range1065) StoredData([]byte) error         { return h.step() }
func (h *range1065) EndBlock(*repDFBlock, int) error { return h.step() }

type readCount1065 struct {
	r io.Reader
	n int64
}

func (c *readCount1065) Read(p []byte) (int, error) {
	n, e := c.r.Read(p)
	c.n += int64(n)
	return n, e
}
func TestBacklogGzipSeek1065(t *testing.T) {
	path := "/tmp/zs-oci1057-corpus/a77ffc89b04d40ee726adf82bcd567d10582fca827895f83b20bda61043c4ae7.gz"
	const orig = "a77ffc89b04d40ee726adf82bcd567d10582fca827895f83b20bda61043c4ae7"
	const diff = "56d999ca053fe00efedf6a3d6f09fc87eb3897b0883adc7c35cdf6d007b17aa6"
	const size = int64(280243712)
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || st.Size() != 102611776 {
		t.Fatal("descriptor", e)
	}
	hh := sha256.New()
	if _, e = io.Copy(hh, f); e != nil || fmt.Sprintf("%x", hh.Sum(nil)) != orig {
		t.Fatal("original exact", e)
	}
	if _, e = f.Seek(0, 0); e != nil {
		t.Fatal(e)
	}
	head, e := repDFGzipHeader(f)
	if e != nil {
		t.Fatal(e)
	}
	rawLen := st.Size() - int64(len(head)) - 8
	offs := []int64{1000, size / 8, size / 2, size - 65536}
	// Whole independent gzip proof and frozen exact selected ranges without storing plaintext.
	gz, e := gzip.NewReader(bufio.NewReaderSize(io.NewSectionReader(f, 0, st.Size()), 64<<10))
	if e != nil {
		t.Fatal(e)
	}
	oracle := make([][]byte, len(offs))
	h0 := sha256.New()
	buf := make([]byte, 64<<10)
	at := int64(0)
	for {
		n, e := gz.Read(buf)
		if n > 0 {
			h0.Write(buf[:n])
			for j, o := range offs {
				a, b := max(o, at), min(o+4096, at+int64(n))
				if a < b {
					oracle[j] = append(oracle[j], buf[a-at:b-at]...)
				}
			}
			at += int64(n)
			if at > 512<<20 {
				t.Fatal("bounded plain")
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
	}
	gz.Close()
	if at != size || fmt.Sprintf("%x", h0.Sum(nil)) != diff {
		t.Fatal("independent whole gzip DiffID")
	}
	w := repDFNewWindow(64 << 10)
	br := &build1065{w: w, h: sha256.New(), limit: 512 << 20, lists: []index1065{{Origin: orig, DiffID: diff, Span: 1 << 20}, {Origin: orig, DiffID: diff, Span: 4 << 20}}}
	start := time.Now()
	rr, e := repDFStreamParse(io.NewSectionReader(f, int64(len(head)), rawLen), w, br, repDFOptions{MaxBlocks: 1 << 18})
	if e != nil {
		t.Fatal(e)
	}
	if e = br.flush(); e != nil {
		t.Fatal(e)
	}
	if rr.Consumed != rawLen || rr.Plain != size || fmt.Sprintf("%x", br.h.Sum(nil)) != diff {
		t.Fatal("native initial complete parse")
	}
	t.Logf("gzipseek1065 build blocks=%d plain=%d ns=%d", rr.Blocks, rr.Plain, time.Since(start))
	// Persist only local study sidecars. Reopen, verify the exact emitted file digest
	// and actual compressed source hash before use; no claim of independent range proof.
	for _, idx := range br.lists {
		wire, e := json.Marshal(idx)
		if e != nil {
			t.Fatal(e)
		}
		sum := sha256.Sum256(wire)
		p := filepath.Join(t.TempDir(), fmt.Sprintf("idx-%d.json", idx.Span))
		if e = os.WriteFile(p, wire, 0600); e != nil {
			t.Fatal(e)
		}
		reopened, e := os.ReadFile(p)
		if e != nil || sha256.Sum256(reopened) != sum {
			t.Fatal("index identity", e)
		}
		var r index1065
		if e = json.Unmarshal(reopened, &r); e != nil || r.Origin != orig || r.DiffID != diff {
			t.Fatal("index binding", e)
		}
		n := 0
		for _, x := range r.Rows {
			n += len(x.Dict)
		}
		t.Logf("gzipseek1065 index span=%d rows=%d bytes=%d dict_bytes=%d sha=%x", r.Span, len(r.Rows), len(reopened), n, sum)
		for j, o := range offs {
			i, _ := slices.BinarySearchFunc(r.Rows, o, func(c cp1065, o int64) int {
				if c.Off < o {
					return -1
				}
				if c.Off > o {
					return 1
				}
				return 0
			})
			if i >= len(r.Rows) || r.Rows[i].Off > o {
				i--
			}
			if i < 0 {
				t.Fatal("no origin checkpoint")
			}
			for _, mode := range []string{"origin", "checkpoint"} {
				cp := r.Rows[i]
				if mode == "origin" {
					cp = r.Rows[0]
				}
				z := flate.NewReader(bytes.NewReader(cp.Dict))
				dict, e := io.ReadAll(io.LimitReader(z, (32<<10)+1))
				z.Close()
				if e != nil || len(dict) != int(min(cp.Off, 32<<10)) {
					t.Fatal("dictionary", e)
				}
				ww := repDFNewWindow(64 << 10)
				ww.n = cp.Off - int64(len(dict))
				ww.Write(dict)
				h := &range1065{w: ww, lo: o, hi: o + 4096, at: cp.Off}
				byteOff := cp.Bit / 8
				counter := &readCount1065{r: io.NewSectionReader(f, int64(len(head))+byteOff, rawLen-byteOff)}
				start := time.Now()
				_, e = repDFStreamParseAt1065(counter, ww, h, repDFOptions{MaxBlocks: 1 << 18}, uint(cp.Bit%8))
				dt := time.Since(start)
				if !errors.Is(e, enough1065) || !bytes.Equal(h.value, oracle[j]) {
					t.Fatalf("selected exact decoded range span=%d mode=%s off=%d cp=%+v err=%v length=%d", r.Span, mode, o, cp.Off, e, len(h.value))
				}
				t.Logf("gzipseek1065 range span=%d mode=%s off=%d cp=%d bitmod=%d decoded_lead=%d compressed_read=%d ns=%d", r.Span, mode, o, cp.Off, cp.Bit%8, ww.Len()-cp.Off, counter.n, dt)
			}
		}
	}
}
