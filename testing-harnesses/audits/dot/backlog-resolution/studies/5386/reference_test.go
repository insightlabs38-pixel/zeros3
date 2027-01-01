package main

import (
	"bufio"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"slices"
	"testing"
	"time"
)

type spillEvent5386 struct {
	Project  string `json:"project"`
	Key      string `json:"key"`
	Filename string `json:"filename"`
	SHA      string `json:"sha256"`
	ID       string `json:"id"`
	T        uint64 `json:"t"`
	V        uint64 `json:"v"`
}

func frameSpill5386(p []byte, w *flate.Writer, b *bytes.Buffer) ([]byte, error) {
	b.Reset()
	w.Reset(b)
	if _, e := w.Write(p); e != nil {
		return nil, e
	}
	if e := w.Close(); e != nil {
		return nil, e
	}
	payload := b.Bytes()
	tag := byte(1)
	if len(payload)+9 >= len(p) {
		tag = 0
		payload = p
	}
	f := make([]byte, 9, 9+len(payload))
	f[0] = tag
	binary.BigEndian.PutUint32(f[1:], uint32(len(p)))
	binary.BigEndian.PutUint32(f[5:], crc32.Checksum(p, castagnoliTable))
	return append(f, payload...), nil
}
func unframeSpill5386(src []byte, max int) ([]byte, error) {
	if len(src) < 9 {
		return nil, fmt.Errorf("short frame")
	}
	n := int(binary.BigEndian.Uint32(src[1:]))
	if n > max {
		return nil, fmt.Errorf("budget")
	}
	var p []byte
	switch src[0] {
	case 0:
		p = src[9:]
	case 1:
		r := flate.NewReader(bytes.NewReader(src[9:]))
		var e error
		p, e = io.ReadAll(io.LimitReader(r, int64(n)+1))
		ce := r.Close()
		if e != nil {
			return nil, e
		}
		if ce != nil {
			return nil, ce
		}
	default:
		return nil, fmt.Errorf("frame type")
	}
	if len(p) != n || crc32.Checksum(p, castagnoliTable) != binary.BigEndian.Uint32(src[5:]) {
		return nil, fmt.Errorf("length or CRC")
	}
	return p, nil
}
func TestNativeRelationalSpillPages5386(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5386"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	var rows []spillEvent5386
	sc := bufio.NewScanner(g)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var row spillEvent5386
		if e = json.Unmarshal(sc.Bytes(), &row); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, row)
	}
	if e = sc.Err(); e != nil || len(rows) != 21559 {
		t.Fatal(len(rows), e)
	}
	fs := []tqField{{Name: "project", Type: TypedType{Kind: TypedText}}, {Name: "key", Type: TypedType{Kind: TypedText}}, {Name: "filename", Type: TypedType{Kind: TypedText}}, {Name: "sha256", Type: TypedType{Kind: TypedText}}, {Name: "t", Type: TypedType{Kind: TypedInt64}}, {Name: "v", Type: TypedType{Kind: TypedInt64}}, {Name: "id", Type: TypedType{Kind: TypedText}}}
	cs := make([]tqCol, len(fs))
	for i := range fs {
		fs[i].seal()
		cs[i].reset(fs[i].class, len(rows))
		for j := range rows {
			cs[i].state[j] = TypedPresent
		}
	}
	for i, row := range rows {
		for c, s := range []string{row.Project, row.Key, row.Filename, row.SHA} {
			cs[c].b[i] = []byte(s)
		}
		cs[4].n[i] = typedI128{lo: row.T}
		cs[5].n[i] = typedI128{lo: row.V}
		cs[6].b[i] = []byte(row.ID)
	}
	for _, key := range []int{-1, 0, 2, 4, 5, 6} {
		x := bagSort{fs: fs}
		if key >= 0 {
			x.by = append(x.by, bagOrder{field: key})
		}
		for i := range fs {
			if i != key {
				x.by = append(x.by, bagOrder{field: i})
			}
		}
		actual := make([][]byte, len(rows))
		for i := range rows {
			actual[i] = bytes.Clone(x.encode(cs, i))
			if len(actual[i]) != bagLen(actual[i]) {
				t.Fatal("native extent")
			}
		}
		if key >= 0 {
			slices.SortFunc(actual, func(a, b []byte) int { return bytes.Compare(a[bagHead:], b[bagHead:]) })
		}
		for _, size := range []int{4096, 16384, 65536} {
			var pages [][]byte
			var p []byte
			for _, r := range actual {
				if len(p) > 0 && len(p)+len(r) > size {
					pages = append(pages, p)
					p = nil
				}
				p = append(p, r...)
			}
			if len(p) > 0 {
				pages = append(pages, p)
			}
			for _, level := range []int{flate.BestSpeed, 3} {
				var b bytes.Buffer
				w, e := flate.NewWriter(&b, level)
				if e != nil {
					t.Fatal(e)
				}
				var raw, stored, rawRounded, storedRounded, decline int64
				var enc, dec time.Duration
				for _, p := range pages {
					start := time.Now()
					frame, e := frameSpill5386(p, w, &b)
					enc += time.Since(start)
					if e != nil {
						t.Fatal(e)
					}
					start = time.Now()
					got, e := unframeSpill5386(frame, size)
					dec += time.Since(start)
					if e != nil || !bytes.Equal(got, p) {
						t.Fatal("page roundtrip", e)
					}
					raw += int64(len(p))
					stored += int64(len(frame))
					rawRounded += int64((len(p) + bagBlock - 1) / bagBlock * bagBlock)
					storedRounded += int64((len(frame) + bagBlock - 1) / bagBlock * bagBlock)
					if frame[0] == 0 {
						decline++
					}
				}
				t.Logf("order=%d page=%d level=%d pages=%d raw=%d framed=%d rawExtent=%d framedExtent=%d declined=%d compress=%s decode=%s", key, size, level, len(pages), raw, stored, rawRounded, storedRounded, decline, enc, dec)
			}
		}
	}
	var b bytes.Buffer
	w, _ := flate.NewWriter(&b, 1)
	p := bytes.Repeat([]byte("actual control"), 100)
	frame, e := frameSpill5386(p, w, &b)
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range [][]byte{frame[:8], append([]byte{99}, frame[1:]...), append(append([]byte{}, frame[:5]...), append([]byte{frame[5] ^ 1}, frame[6:]...)...)} {
		if _, e := unframeSpill5386(f, 65536); e == nil {
			t.Fatal("corruption control")
		}
	}
	if _, e := unframeSpill5386(frame, 3); e == nil {
		t.Fatal("budget control")
	}
}
