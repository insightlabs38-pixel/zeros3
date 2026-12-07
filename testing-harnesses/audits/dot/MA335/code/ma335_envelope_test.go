package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

func ma335Envelope(n, width int) nativeBatchEnvelope[nativeBatchItem] {
	items := make([]nativeBatchItem, n)
	for i := range items {
		var w nativeBatchWriter
		writeSyncJSON(&w, 200+i%29, struct {
			Key    string
			Status int
			Text   string
		}{
			Key: fmt.Sprintf("%d-ɸ-<>&-\u2028-\u2029", i), Status: i, Text: strings.Repeat("unicode€\t\"<>", width),
		})
		w.item.IdentityOnly = i%3 == 0
		items[i] = w.item
	}
	return nativeBatchEnvelope[nativeBatchItem]{Version: nativeBatchVersion, Items: items}
}

func TestMA335EnvelopeDifferential(t *testing.T) {
	for _, n := range []int{0, 1, 2, 17, 255, 1000} {
		for _, width := range []int{0, 2, 30, 2800} {
			if n > 17 && width > 30 {
				continue
			}
			req := ma335Envelope(n, width)
			want, e := json.Marshal(req)
			if e != nil {
				t.Fatal(e)
			}
			got, used := marshalNativeCaptured335(req)
			if used && !bytes.Equal(got, want) {
				t.Fatal(n, width, len(want), len(got))
			}
			w := httptest.NewRecorder()
			writeNativeCaptured335(w, req)
			if w.Code != 200 || w.Header().Get("Content-Type") != "application/json" || !bytes.Equal(w.Body.Bytes(), want) {
				t.Fatal(n, width, w.Code, w.Body.Len(), len(want))
			}
		}
	}
	// A borrowed writer call is deliberately unowned and may emit JSON
	// needing whitespace compaction; the normal encoder must handle it.
	input := ma335Envelope(10, 1800)
	extra := nativeBatchWriter{}
	_, _ = extra.Write([]byte(" { \"k\" : \"<\" } "))
	input.Items[0] = extra.item
	if _, is := marshalNativeCaptured335(input); is {
		t.Fatal("borrowed fallback was bypassed")
	}
	want, e := json.Marshal(input)
	w := httptest.NewRecorder()
	writeNativeCaptured335(w, input)
	if e != nil || w.Code != 200 || !bytes.Equal(w.Body.Bytes(), want) {
		t.Fatal(e, w.Code)
	}
	extra = nativeBatchWriter{}
	_, _ = extra.Write([]byte("{"))
	input.Items[0] = extra.item
	w = httptest.NewRecorder()
	writeNativeCaptured335(w, input)
	if w.Code != 500 || w.Body.Len() != 0 {
		t.Fatal(w.Code, w.Body.Len())
	}
}

var ma335Sink []byte

func BenchmarkMA335Envelope(b *testing.B) {
	for _, g := range [][2]int{{8, 512}, {16, 4096}, {32, 8192}, {64, 8192}} {
		reply := ma335Envelope(g[0], g[1])
		want, e := json.Marshal(reply)
		if e != nil {
			b.Fatal(e)
		}
		d, ok := marshalNativeCaptured335(reply)
		if !ok || !bytes.Equal(d, want) {
			b.Fatal(g, ok, len(d), len(want))
		}
		for _, arm := range []string{"stock", "single-copy", "stock-repeat"} {
			b.Run(fmt.Sprintf("%d/items=%d/%s", len(want), g[0], arm), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(want)))
				for range b.N {
					if arm == "single-copy" {
						ma335Sink, _ = marshalNativeCaptured335(reply)
					} else {
						ma335Sink, _ = json.Marshal(reply)
					}
				}
			})
		}
	}
}
