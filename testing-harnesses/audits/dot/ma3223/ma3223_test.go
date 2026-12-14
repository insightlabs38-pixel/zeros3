package main

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
	"unsafe"
)

type ma3223ID struct {
	key, id   string
	initiated time.Time
}

func ma3223project(r *multipartUpload) ma3223ID { return ma3223ID{r.key, r.uploadID, r.createdAt} }
func ma3223Heap() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}
func TestMA3223DetachedHeaderExact(t *testing.T) {
	now := time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC)
	keys := []string{"same", "same", "time/猫<&", "time/猫<&/"}
	var projected []ma3223ID
	var stock, detached []uploadXML
	for i, k := range keys {
		h := &multipartUpload{bucket: "b", key: k, uploadID: fmt.Sprintf("%08d", i), createdAt: now.Add(time.Duration(i) * time.Second), parts: map[int]*multipartPart{3: {partNumber: 3, size: 41}}}
		stock = append(stock, uploadXML{Key: h.key, UploadId: h.uploadID, Initiated: iso8601(h.createdAt)})
		projected = append(projected, ma3223project(h))
	}
	for _, h := range projected {
		detached = append(detached, uploadXML{Key: h.key, UploadId: h.id, Initiated: iso8601(h.initiated)})
	}
	if !slices.Equal(stock, detached) {
		t.Fatal("projection changed visible metadata")
	}
	t.Logf("MA3223 exact displayed rows=%d header_row_bytes=%d pointer_row_bytes=%d", len(stock), unsafe.Sizeof(ma3223ID{}), unsafe.Sizeof((*multipartUpload)(nil)))
}

func ma3223Held(t *testing.T, mode string, n, per int) (uint64, uint64, uint64, int) {
	t.Helper()
	start := ma3223Heap()
	// Distinct part and chunk-reference storage per slot models the owner heap,
	// not persisted pack or multipart journal bytes.
	s := &Store{uploads: make(map[string]*multipartUpload, n)}
	expected := make([]ma3223ID, 0, n)
	var pointers []*multipartUpload
	var headers []ma3223ID
	if mode == "pointer" {
		pointers = make([]*multipartUpload, 0, n)
	}
	if mode == "header" {
		headers = make([]ma3223ID, 0, n)
	}
	var now = time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC)
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("u-%05d", i)
		u := &multipartUpload{bucket: "b", key: fmt.Sprintf("same/%d", i/2), uploadID: id, createdAt: now, parts: make(map[int]*multipartPart, per)}
		for j := 0; j < per; j++ {
			u.parts[j] = &multipartPart{partNumber: j, size: 128, etag: fmt.Sprintf("etag-%05d-%05d", i, j), chunks: []chunkRef{{SHA256: fmt.Sprintf("%064x", j), Length: 128}}}
		}
		s.uploads[id] = u
		z := ma3223project(u)
		expected = append(expected, z)
		if mode == "pointer" {
			pointers = append(pointers, u)
		}
		if mode == "header" {
			headers = append(headers, z)
		}
	}
	before := ma3223Heap()
	for _, r := range expected {
		delete(s.uploads, r.id)
	}
	after := ma3223Heap()
	actual := 0
	for _, p := range pointers {
		actual += len(p.parts)
	}
	if mode == "pointer" {
		if actual != n*per {
			t.Fatal("pointer cache reachability changed")
		}
		for i, p := range pointers {
			if ma3223project(p) != expected[i] {
				t.Fatal("metadata projection differs")
			}
		}
	} else if mode == "header" && !slices.Equal(headers, expected) {
		t.Fatal("header data lost")
	}
	if len(s.uploads) != 0 {
		t.Fatal("fixture retirement incomplete")
	}
	runtime.KeepAlive(s)
	runtime.KeepAlive(expected)
	runtime.KeepAlive(headers)
	runtime.KeepAlive(pointers)
	return start, before, after, actual
}
func TestMA3223RetainedMultipartParts(t *testing.T) {
	for j, order := range [][]string{{"none", "pointer", "header"}, {"header", "none", "pointer"}, {"pointer", "header", "none"}} {
		for _, mode := range order {
			start, before, after, slots := ma3223Held(t, mode, 16, 4096)
			t.Logf("MA3223_RESULT rep=%d mode=%s initial=%d staged=%d retired=%d retained_part_slots=%d", j, mode, start, before, after, slots)
		}
	}
}
