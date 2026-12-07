package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"sync/atomic"
	"testing"
	"time"
)

type ma413Meter struct {
	r             io.ReaderAt
	calls, amount atomic.Int64
	deny          bool
}

func (m *ma413Meter) ReadAt(b []byte, off int64) (int, error) {
	m.calls.Add(1)
	m.amount.Add(int64(len(b)))
	if m.deny {
		return 0, io.ErrUnexpectedEOF
	}
	return m.r.ReadAt(b, off)
}
func TestMA413StoredExact(t *testing.T) {
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	payload := b7Rand(413, 22<<20)
	f, e := zw.CreateHeader(&zip.FileHeader{Name: "stored.bin", Method: zip.Store})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write(payload); e != nil {
		t.Fatal(e)
	}
	d, e := zw.Create("encoded.txt")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.Write(b5Text(413, 300<<10)); e != nil {
		t.Fatal(e)
	}
	if e = zw.Close(); e != nil {
		t.Fatal(e)
	}
	l := newAuthLab(t)
	l.put("probe.zip", archive.Bytes())
	root, c, e := l.s.repConstructCanon(l.man("probe.zip"), nil, 0, nil, false)
	if e != nil {
		t.Fatal(e)
	}
	defer c.close()
	body := &ma413Meter{r: c.File}
	env := &repEnv{Src: l.s.newRepSource(root.Descs, nil), Limits: repProdLimits, Body: func(s [32]byte, n int64) (io.ReaderAt, error) {
		if s != c.SHA || n != c.Size {
			return nil, errRepMissing
		}
		return body, nil
	}}
	call, e := env.open(root.Rep)
	if e != nil {
		t.Fatal(e)
	}
	seg, e := zipParse(call)
	if e != nil {
		t.Fatal(e)
	}
	var stored zipSeg
	for _, s := range seg {
		if s.kind == zipSegStored && s.outLen > stored.outLen {
			stored = s
		}
	}
	if stored.outLen < int64(len(payload)) {
		t.Fatal("target was not a stored span", stored.outLen)
	}
	for _, rq := range []struct {
		name   string
		off, n int64
	}{{"head", stored.out + 4096, 4096}, {"middle", stored.out + 9<<20, 4096}, {"tail", stored.out + stored.outLen - 128<<10, 64 << 10}, {"cross", stored.out + stored.outLen - 2048, 4096}} {
		for _, modern := range []bool{false, true, true, false, false, true} {
			run := ma413Original
			if modern {
				run = zipReadRange
			}
			st, bd := body.calls.Load(), body.amount.Load()
			var dst bytes.Buffer
			start := time.Now()
			e := run(call, rq.off, rq.n, &dst)
			elapsed := time.Since(start)
			if e != nil || !bytes.Equal(dst.Bytes(), archive.Bytes()[rq.off:rq.off+rq.n]) {
				t.Fatal(rq, e)
			}
			n := body.amount.Load() - bd
			if modern && rq.name != "cross" && n != rq.n {
				t.Fatal("extra body IO", rq, n)
			}
			t.Logf("MA413 %s exact_direct %t requested_B %d body_B %d body_calls %d elapsed_us %d", rq.name, modern, rq.n, n, body.calls.Load()-st, elapsed.Microseconds())
		}
	}
	sum := sha256.Sum256(archive.Bytes())
	n, got, e := env.reconstruct(root.Rep, io.Discard)
	if e != nil || n != int64(archive.Len()) || sum != got {
		t.Fatal("whole proof differs", n, e)
	}
	body.deny = true
	for _, fn := range []func(*repCall, int64, int64, io.Writer) error{ma413Original, zipReadRange} {
		if e := fn(call, stored.out+8, 16, io.Discard); !errors.Is(e, errRepShort) {
			t.Fatal(fmt.Sprintf("requested read failure did not propagate: %v", e))
		}
	}
}
