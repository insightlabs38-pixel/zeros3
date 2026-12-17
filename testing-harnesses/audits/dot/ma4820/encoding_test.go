package inventory

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

// Emit the same typed JSON application bytes without a whole output
// buffer. This is only safe for this specific summary+primitive-row
// type; summary errors must be detected before the first body byte.
func encodeRows(w io.Writer, sh show) error {
	header, e := json.Marshal(show{summary: sh.summary})
	if e != nil {
		return e
	}
	if len(sh.Entries) == 0 {
		_, e = w.Write(header)
		return e
	}
	bw := bufio.NewWriterSize(w, 32<<10)
	if _, e = bw.Write(header[:len(header)-1]); e != nil {
		return e
	}
	if _, e = bw.WriteString(",\"entries\":["); e != nil {
		return e
	}
	var scratch bytes.Buffer
	enc := json.NewEncoder(&scratch)
	for i := range sh.Entries {
		if i > 0 {
			if e = bw.WriteByte(','); e != nil {
				return e
			}
		}
		scratch.Reset()
		if e = enc.Encode(&sh.Entries[i]); e != nil {
			return e
		}
		b := scratch.Bytes()
		if len(b) == 0 || b[len(b)-1] != '\n' {
			return errors.New("unexpected row encoding terminator")
		}
		if _, e = bw.Write(b[:len(b)-1]); e != nil {
			return e
		}
	}
	if _, e = bw.WriteString("]}"); e != nil {
		return e
	}
	return bw.Flush()
}

type closed struct{}

func (closed) Write(_ []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestMA4820ExactEncoding(t *testing.T) {
	for _, n := range []int{0, 1, 73} {
		p, _ := makeFixture(t, n)
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		sh, e := full(f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		a, e := json.Marshal(sh)
		if e != nil {
			t.Fatal(e)
		}
		var b bytes.Buffer
		if e = encodeRows(&b, sh); e != nil || !bytes.Equal(a, b.Bytes()) {
			t.Fatal("encoded bytes changed", n, e)
		}
		if !errors.Is(encodeRows(closed{}, sh), io.ErrClosedPipe) {
			t.Fatal("lost writer failure", n)
		}
		sh.CreatedAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
		if _, e = json.Marshal(sh); e == nil {
			t.Fatal("expected old summary rejection")
		}
		b.Reset()
		if e = encodeRows(&b, sh); e == nil || b.Len() != 0 {
			t.Fatal("invalid summary reached output", n, e)
		}
	}
}

type counter struct {
	w io.Writer
	n int
}

func (c *counter) Write(b []byte) (int, error) { n, e := c.w.Write(b); c.n += n; return n, e }
func TestMA4820EncodingSetup(t *testing.T) {
	for _, n := range []int{40000, 150000} {
		p, _ := makeFixture(t, n)
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		sh, e := full(f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		var want []byte
		var wire int
		for r := range 4 {
			for k := range 3 {
				arm := (r + k) % 3
				h := sha256.New()
				c := &counter{w: h}
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				tm := time.Now()
				if arm == 1 {
					e = encodeRows(c, sh)
				} else {
					var raw []byte
					raw, e = json.Marshal(sh)
					if e == nil {
						_, e = c.Write(raw)
					}
				}
				ns := time.Since(tm).Nanoseconds()
				runtime.ReadMemStats(&b)
				if e != nil {
					t.Fatal(e)
				}
				actual := h.Sum(nil)
				if want == nil {
					want = actual
					wire = c.n
				}
				if !bytes.Equal(want, actual) || wire != c.n {
					t.Fatal("different wire", n, r, arm)
				}
				t.Logf("MA4820 n=%d round=%d arm=%d wire=%d encode_ns=%d allocated=%d digest=%x", n, r, arm, c.n,
					ns, b.TotalAlloc-a.TotalAlloc, want)
			}
		}
	}
}
