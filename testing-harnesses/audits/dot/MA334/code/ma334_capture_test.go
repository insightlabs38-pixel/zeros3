package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestMA334CaptureOwnership(t *testing.T) {
	var capture nativeBatchWriter
	borrowed := []byte("borrowed")
	_, _ = capture.Write(borrowed)
	borrowed[0] = 'X'
	if string(capture.item.Body) != "borrowed" {
		t.Fatal("standard Writer retained borrowed bytes")
	}
	capture.writeOwnedJSON334(418, []byte(" after"))
	if capture.item.Status != 200 || string(capture.item.Body) != "borrowed after" {
		t.Fatal(capture.item.Status, string(capture.item.Body))
	}
	capture = nativeBatchWriter{}
	d := bytes.Repeat([]byte{'"'}, maxNativeBatchBytes)
	capture.writeOwnedJSON334(202, d)
	if capture.item.Status != 202 || len(capture.item.Body) != len(d) {
		t.Fatal(capture.item.Status, len(capture.item.Body))
	}
	if _, e := capture.Write([]byte("!")); e == nil || capture.item.Status != 413 {
		t.Fatal(capture.item.Status, e)
	}
	capture = nativeBatchWriter{}
	data := struct{ A string }{A: "JSON non-ASCII € < > &"}
	writeSyncJSON(&capture, 200, data)
	want, e := json.Marshal(data)
	if e != nil || !bytes.Equal(capture.item.Body, want) || capture.Header().Get("Content-Type") != "application/json" {
		t.Fatal(e)
	}
}

var ma334Sink []byte

func BenchmarkMA334Capture(b *testing.B) {
	for _, n := range []int{256, 65536, 1474923} {
		input := struct{ A string }{strings.Repeat("x", n)}
		for _, arm := range []string{"copy", "owned", "copy-repeat"} {
			b.Run(fmt.Sprintf("%d/%s", n, arm), func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					data, e := json.Marshal(input)
					if e != nil {
						b.Fatal(e)
					}
					var w nativeBatchWriter
					if arm == "owned" {
						w.writeOwnedJSON334(200, data)
					} else {
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(200)
						_, _ = w.Write(data)
					}
					ma334Sink = w.item.Body
				}
			})
		}
	}
}
