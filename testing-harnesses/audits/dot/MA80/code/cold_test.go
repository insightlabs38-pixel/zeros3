package main

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"io"
	"strings"
	"testing"
)

func ma80ColdBase() ([]byte, error) {
	raw, e := base64.StdEncoding.DecodeString(hcBrotliDictFlate)
	if e != nil {
		return nil, e
	}
	r := flate.NewReader(bytes.NewReader(raw))
	defer r.Close()
	return io.ReadAll(r)
}
func ma80ColdFixed() ([]byte, error) {
	raw, e := base64.StdEncoding.DecodeString(hcBrotliDictFlate)
	if e != nil {
		return nil, e
	}
	r := flate.NewReader(bytes.NewReader(raw))
	defer r.Close()
	return ma80ColdReadExact(r)
}
func ma80ColdStream() ([]byte, error) {
	r := flate.NewReader(base64.NewDecoder(base64.StdEncoding, strings.NewReader(hcBrotliDictFlate)))
	defer r.Close()
	return ma80ColdReadExact(r)
}
func ma80ColdReadExact(r io.Reader) ([]byte, error) {
	d := make([]byte, 122784)
	if _, e := io.ReadFull(r, d); e != nil {
		return nil, e
	}
	var end [1]byte
	n, e := io.ReadFull(r, end[:])
	if n != 0 || e != io.EOF {
		return nil, hcBrotliz3ErrDictionary
	}
	return d, nil
}
func TestMA80ColdExact(t *testing.T) {
	ref := ma80File(t, "MA80_CORPUS", "reference.dictionary")
	for _, f := range []func() ([]byte, error){ma80ColdBase, ma80ColdFixed, ma80ColdStream} {
		d, e := f()
		if e != nil || !bytes.Equal(d, ref) {
			t.Fatal(e)
		}
	}
}
func BenchmarkMA80ColdDictionary(b *testing.B) {
	for _, x := range []struct {
		name string
		f    func() ([]byte, error)
	}{{"alloc-baseline", ma80ColdBase}, {"bounded", ma80ColdFixed}, {"stream", ma80ColdStream}} {
		b.Run(x.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				d, e := x.f()
				if e != nil || len(d) != 122784 {
					b.Fatal(e)
				}
			}
		})
	}
}
