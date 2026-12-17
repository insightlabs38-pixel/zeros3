package main

import (
	"bytes"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func lr1182Whole(r io.Reader, declared int64, d *syncObjectDescriptor) error {
	b, e := readPeerBody(&http.Response{ContentLength: declared, Body: io.NopCloser(r)}, maxPeerResponseBytes)
	if e != nil {
		return e
	}
	return json.Unmarshal(b, d)
}
func lr1182Stream(r io.Reader, declared int64, d *syncObjectDescriptor) error {
	if declared > maxPeerResponseBytes {
		return fmt.Errorf("too large")
	}
	bounded := &io.LimitedReader{R: r, N: maxPeerResponseBytes + 1}
	e := jsonv2.UnmarshalRead(bounded, d, json.DefaultOptionsV1())
	if bounded.N == 0 {
		return fmt.Errorf("too large")
	}
	return e
}

func lr1182WithoutPrevalidate(r io.Reader, declared int64, d *syncObjectDescriptor) error {
	if declared > maxPeerResponseBytes {
		return fmt.Errorf("too large")
	}
	bounded := &io.LimitedReader{R: r, N: maxPeerResponseBytes + 1}
	e := jsonv2.UnmarshalRead(bounded, d, json.DefaultOptionsV1(), json.ReportErrorsWithLegacySemantics(false))
	if bounded.N == 0 {
		return fmt.Errorf("too large")
	}
	return e
}

func lr1182JSON(n int) []byte {
	d := syncObjectDescriptor{Protocol: 1, Key: "é<&-", Metadata: map[string]string{"name": "<\t>", "a": "b"}, Chunks: make([]syncChunkDescriptor, n)}
	for i := range d.Chunks {
		d.Chunks[i] = syncChunkDescriptor{SHA256: fmt.Sprintf("%064x", i%541), Length: int64(63777 + i%4000)}
	}
	b, e := json.Marshal(d)
	if e != nil {
		panic(e)
	}
	return b
}

func TestLR1182ParsedValues(t *testing.T) {
	for _, b := range [][]byte{
		lr1182JSON(0), lr1182JSON(128), lr1182JSON(8193),
		[]byte(`{"key":"first","KEY":"second","metadata":{"a":"1"},"metadata":{"b":"2"}}`),
		[]byte(`{"key":"\ud800","other":[{},8],"chunks":null}`),
		[]byte("{\"key\":\"\xff\"}"), []byte(`{"key":"bad"}{}`),
		[]byte(`{"size":123.4}`), []byte(`{"chunks":[{"length":9223372036854775808}]}`),
		[]byte(`{"metadata":{"key":"y","key":"z"},"chunks":[{},null,{"length":0,"LENGTH":49}]}`),
		[]byte(`{"chunks":[{"sha256":"a"}`),
		[]byte(`{"protocol":1,"chunks":[{"length":"wrong"}],"metadata":{]}`),
		append(lr1182JSON(128), []byte(" \t\n\r")...),
	} {
		var a, c syncObjectDescriptor
		e := lr1182Whole(bytes.NewReader(b), int64(len(b)), &a)
		f := lr1182Stream(bytes.NewReader(b), int64(len(b)), &c)
		if (e == nil) != (f == nil) || e == nil && !reflect.DeepEqual(a, c) {
			t.Fatalf("mismatch (len=%d) %v / %v, typed parity %t", len(b), e, f, reflect.DeepEqual(a, c))
		}
		var d syncObjectDescriptor
		g := lr1182WithoutPrevalidate(bytes.NewReader(b), int64(len(b)), &d)
		if (e == nil) != (g == nil) || e == nil && !reflect.DeepEqual(a, d) {
			t.Fatalf("without prevalidation mismatch len=%d: %v / %v", len(b), e, g)
		}
		if e != nil {
			t.Logf("rejection len=%d control=%T streaming=%T", len(b), e, g)
		}

	}
}

type lr1182Feed struct {
	r     *bytes.Reader
	burst int
}

func (r lr1182Feed) Read(b []byte) (int, error) { return r.r.Read(b[:min(len(b), r.burst)]) }

var lr1182Saved syncObjectDescriptor

func BenchmarkLR1182(b *testing.B) {
	for _, n := range []int{128, 3073, 8193, 32768} {
		base := lr1182JSON(n)
		for _, page := range []int{1024, 16384} {
			for _, arm := range []struct {
				name string
				f    func(io.Reader, int64, *syncObjectDescriptor) error
			}{{"buffered", lr1182Whole}, {"stream", lr1182Stream}, {"stream-no-legacy-errors", lr1182WithoutPrevalidate}, {"buffered-repeat", lr1182Whole}} {
				b.Run(fmt.Sprintf("%d/%d/%s", n, page, arm.name), func(b *testing.B) {
					b.ReportAllocs()
					b.SetBytes(int64(len(base)))
					for b.Loop() {
						var d syncObjectDescriptor
						if err := arm.f(lr1182Feed{bytes.NewReader(base), page}, int64(len(base)), &d); err != nil {
							b.Fatal(err)
						}
						if len(d.Chunks) != n || !strings.Contains(d.Key, "é") {
							b.Fatal("wrong decoded result")
						}
						lr1182Saved = d
					}
				})
			}
		}
	}
}
