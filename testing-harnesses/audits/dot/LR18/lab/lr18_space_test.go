package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type lr18Counter int64

func (c *lr18Counter) Write(p []byte) (int, error) { *c += lr18Counter(len(p)); return len(p), nil }
func lr18MetaSizes(t testing.TB, rows []lr18Manifest) (int64, int64, int64) {
	t.Helper()
	var raw, each, all int64
	var c lr18Counter
	w, e := gzip.NewWriterLevel(&c, gzip.BestSpeed)
	if e != nil {
		t.Fatal(e)
	}
	for _, r := range rows {
		raw += int64(len(r.raw))
		c = 0
		w.Reset(&c)
		if _, e = w.Write(r.raw); e != nil {
			t.Fatal(e)
		}
		if e = w.Close(); e != nil {
			t.Fatal(e)
		}
		each += int64(c)
	}
	c = 0
	w.Reset(&c)
	var lengths [4]byte
	for _, r := range rows {
		binary.BigEndian.PutUint32(lengths[:], uint32(len(r.raw)))
		if _, e = w.Write(lengths[:]); e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(r.raw); e != nil {
			t.Fatal(e)
		}
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	all = int64(c)
	return raw, each, all
}
func TestLR18StorageTradeoff(t *testing.T) {
	for _, shape := range []string{"catalog", "shared", "wide"} {
		for _, rep := range []string{"json", "binary"} {
			r, p, s := lr18MetaSizes(t, lr18Rows(t, shape, rep))
			fmt.Printf("LR18META %s %s %d %d %d\n", shape, rep, r, p, s)
		}
	}
	root := os.Getenv("LR18_NATIVE_WIRES")
	if root == "" {
		return
	}
	var want [32]byte
	for i, rep := range []string{"writer-json", "writer-binary"} {
		f, e := os.Open(filepath.Join(root, rep+"-wire"))
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		s, e := readBundle(f, bundleSink{chunk: func(sum [32]byte, data []byte) error {
			var sz [4]byte
			binary.BigEndian.PutUint32(sz[:], uint32(len(data)))
			h.Write(sum[:])
			h.Write(sz[:])
			return nil
		}})
		c := f.Close()
		if e != nil || c != nil {
			t.Fatal(e, c)
		}
		var out [32]byte
		h.Sum(out[:0])
		if i > 0 && out != want {
			t.Fatal("representation-generation changed canonical payload set")
		}
		want = out
		fmt.Printf("LR18PAYLOAD %s %x %d %d\n", rep, out, s.UniqueChunks, s.UniqueLogicalBytes)
	}
}
func TestLR18DispatchParity(t *testing.T) {
	for _, rep := range []string{"json", "binary", "mixed"} {
		rows := lr18Rows(t, "wide", rep)
		want, _, e := lr18Inventory(rows, "stock")
		if e != nil {
			t.Fatal(e)
		}
		var out []bundleChunkDesc
		var hit bool
		count := 0
		for _, r := range rows {
			out, hit, e = lr18Dispatch(out, r)
			if e != nil {
				t.Fatal(e)
			}
			if hit {
				count++
			}
		}
		if lr18Finger(want) != lr18Finger(out) || len(want) != len(out) || count != len(rows) {
			t.Fatal(rep, count)
		}
	}
}

var _ io.Writer = (*lr18Counter)(nil)

func TestLR18DispatchPrettyFallback(t *testing.T) {
	rows := lr18Rows(t, "wide", "json")
	for _, v := range rows[:3] {
		var b bytes.Buffer
		if e := json.Indent(&b, v.raw, "", "  "); e != nil {
			t.Fatal(e)
		}
		v.raw = b.Bytes()
		v.want = sha256.Sum256(v.raw)
		want, e := lr18Stock(nil, v)
		if e != nil {
			t.Fatal(e)
		}
		got, hit, e := lr18Dispatch(nil, v)
		if e != nil || hit || lr18Finger(got) != lr18Finger(want) {
			t.Fatal("ordinary pretty JSON did not use an exact fallback", e)
		}
	}
}
